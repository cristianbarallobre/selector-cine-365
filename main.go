package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

//go:embed plantilla.html lista_inicial.txt icon.png credit.jpg browser-tabs.js
var resources embed.FS

func countFilms(data string) int {
	n := 0
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || (strings.HasPrefix(strings.ToUpper(line), "ATLAS DEL CINE") || strings.HasPrefix(strings.ToUpper(line), "SELECTOR CINE 365")) ||
			strings.HasPrefix(line, "#") || line == "---" {
			continue
		}
		n++
	}
	return n
}

func getSavePath() string {
	config, err := os.UserConfigDir()
	if err != nil {
		config = os.TempDir()
	}
	return filepath.Join(config, appDataDirectoryName, "mis_365_peliculas.txt")
}

// Las cachés desechables de Windows LAB se guardan en LocalAppData;
// los TXT, las listas, la nube y las identificaciones permanecen en Roaming.
func appCacheRoot(dataDir string) string {
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		if root, err := os.UserCacheDir(); err == nil && root != "" {
			return filepath.Join(root, appDataDirectoryName)
		}
		return dataDir
	}
	if runtime.GOOS != "windows" {
		return dataDir
	}
	root, err := os.UserCacheDir()
	if err != nil || root == "" {
		return dataDir
	} // no bloquear la aplicación por un error de entorno
	if appIsLab{return filepath.Join(root, appDataDirectoryName, "cache_lab")}
	return filepath.Join(root, appDataDirectoryName, "cache")
}

const desktopFeatures = runtime.GOOS == "windows" || runtime.GOOS == "darwin" || runtime.GOOS == "linux"
const protectedLibraryEnabled = appIsLab || desktopFeatures

// Keep an existing WebView profile separate from disposable TMDB data.
func appWindowProfile(dataDir string)string{
 if runtime.GOOS=="windows"&&!appIsLab{
  legacy:=filepath.Join(dataDir,"perfil_webview2_v7_3")
  if info,e:=os.Stat(legacy);e==nil&&info.IsDir(){return legacy}
 }
 return filepath.Join(appCacheRoot(dataDir),"perfil_webview2_v7_3")
}
func getInitialState(savePath string) (string, error) {
	defaultList, err := resources.ReadFile("lista_inicial.txt")
	if err != nil {
		return "", err
	}
	saved, err := os.ReadFile(savePath)
	if errors.Is(err, os.ErrNotExist) { return string(defaultList), nil }
	if err != nil { return "", fmt.Errorf("No se pudo leer la lista local: %w", err) }
	if !utf8.Valid(saved) || countFilms(string(saved)) == 0 { return "", errors.New("La lista local está vacía o dañada; se conserva el archivo original") }
	return strings.TrimPrefix(string(saved), "\ufeff"), nil
}

func makeHTML(initial, token string) (string, error) {
	template, err := resources.ReadFile("plantilla.html")
	if err != nil {
		return "", err
	}
	out := string(template)
	out = strings.ReplaceAll(out, "__ATLAS_TOKEN__", token)
	out = strings.ReplaceAll(out, "__APP_AUTHOR__", html.EscapeString(appAuthor))
	out = strings.ReplaceAll(out, "__APP_COPYRIGHT__", html.EscapeString(appCopyright))
	if appIsLab {
		out = strings.Replace(out, "<title>Selector Cine 365", "<title>Selector Cine 365 LAB", 1)
		out = strings.Replace(out, `<div class="eyebrow">Selector Cine 365</div>`, `<div class="eyebrow">Selector Cine 365 · LAB</div>`, 1)
		out = strings.Replace(out, "🎞️ SELECTOR CINE 365 ·", "🧪 SELECTOR CINE 365 LAB ·", 1)
	}
	out = injectLabDiscovery(out)
	out = injectLabSmartSort(out)
	out = injectLabNetwork(out)
	out = injectLabLibraryFilters(out)
	out = injectLabReactions(out)
	out = injectLabSearchPerformance(out)
	out = injectLabMaintenance(out)
	if desktopFeatures && !appIsLab {
		out = strings.NewReplacer(
			"<title>Selector Cine 365 · Beta 14 Preview</title>", "<title>Selector Cine 365 · "+appVersion+"</title>",
			"🎞️ SELECTOR CINE 365 · v9 Beta 14 Preview", "🎞️ SELECTOR CINE 365 · "+appVersion,
			` <span class="lab-nav-tag">LAB</span>`, "",
			`<span class="lab-smart-caption">LAB</span>`, "",
			"SELECTOR CINE 365 · LAB WINDOWS", "SELECTOR CINE 365",
			"SELECTOR CINE 365 · LAB</p>", "SELECTOR CINE 365</p>",
			"Mantenimiento de Windows LAB", "Mantenimiento",
		).Replace(out)
	}
	if runtime.GOOS == "darwin" {
		out = strings.NewReplacer(
			"WebView2 administra su propia caché y no se elimina mientras la aplicación está abierta.", "WebKit gestiona los datos temporales de esta ventana.",
			"En Windows la autorización se guarda cifrada para este usuario", "En el Mac la autorización se guarda en tu llavero",
			"actualizar el EXE", "actualizar la aplicación",
			"desde Windows", "desde el llavero del Mac",
			"guardada cifrada en Windows", "guardada en el llavero del Mac",
			"En Windows se recordará", "En el Mac se recordará",
			"instalada en Windows", "instalada en el Mac",
			"dos versiones de Windows", "dos versiones de la aplicación",
			"este PC", "este Mac",
		).Replace(out)
	}
	out,err=localOnlyHTML(out)
	if err!=nil{return "",err}
	return strings.ReplaceAll(out, "__ATLAS_LISTA_INICIAL__", html.EscapeString(initial)), nil
}

type runningApp struct {
	tabs browserTabs
	watch detailWatch
	mu                  sync.Mutex
	savePath            string
	libraryPath         string
	library             libraryState
	libraryRecovered    bool
	platforms           *availabilityServer
	discoveryImages     discoveryImageCache
	extraBackup *extraBackup
	syncStore           *desktopSyncStore
	libraryDigest string // last committed on-disk fingerprint, protected by mu
	libraryRevision     uint64     // protected by mu
	html                []byte
	token               string
	lastActivity        atomic.Int64
	pageHeartbeat       atomic.Bool
	stopCh              chan struct{}
	stopOnce            sync.Once
}

// A native Windows host owns the server lifetime, even while WebView2 is suspended.
var nativeDesktopWindowActive atomic.Bool

func (a *runningApp) touch() { a.lastActivity.Store(time.Now().Unix()) }
func (a *runningApp) stop()  { a.stopOnce.Do(func() { close(a.stopCh) }) }
func (a *runningApp) auth(r *http.Request) bool {
	return a.token!=""&&(r.Header.Get("X-Atlas-Token")==a.token||(r.Method==http.MethodGet&&r.URL.Query().Get("token")==a.token))
}
func (a *runningApp) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.touch()
	if r.URL.Path=="/"&&(r.URL.Query().Has("code")||r.URL.Query().Has("error")){http.NotFound(w,r);return}
	if r.URL.Path == "/" || r.URL.Path == "/api/ping" {
		traceHTTP(r.URL.Path, r.UserAgent())
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Metadata integrada en el ejecutable para identificar el origen del programa.
	w.Header().Set("X-Selector-Creator", appAuthor)
	w.Header().Set("X-Selector-Source", appSourceURL)
	switch r.URL.Path {
	case "/browser-tabs.js":
		w.Header().Set("Content-Type","text/javascript; charset=utf-8")
		http.ServeFileFS(w,r,resources,"browser-tabs.js")
	case "/":
		if r.Method != http.MethodGet {
			http.Error(w, "Método no permitido", 405)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		externalTab := a.tabs.page()
		a.mu.Lock()
		page := append([]byte(nil), a.html...)
		a.mu.Unlock()
		if externalTab { page = []byte(strings.Replace(string(page), "<html ", "<html data-cine-browser-tab ", 1)) }
		w.Write(page)
	case "/icon.png":
		if r.Method != http.MethodGet {
			http.Error(w, "Método no permitido", 405)
			return
		}
		data, err := resources.ReadFile("icon.png")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(data)
	case "/api/credit-image":
		if !desktopFeatures || !a.auth(r) || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		data, err := resources.ReadFile("credit.jpg")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(data)
	case "/api/library":
		a.serveLibraryHTTP(w, r)
	case "/api/extra-backup/export","/api/extra-backup/restore":
        a.serveCompleteBackup(w,r)
    case "/api/extra-backup/status","/api/extra-backup/config","/api/extra-backup/browse","/api/extra-backup/now":
		a.serveExtraBackup(w,r)
	case "/api/library/draft":
		a.serveUIDraft(w,r)
	case "/api/sync/history", "/api/sync/revisions", "/api/sync/recovery/list", "/api/sync/recovery/pending", "/api/sync/recovery/preview", "/api/sync/recovery/restore":
		a.serveSyncSupport(w, r)
	case "/api/diagnostics":
		a.serveDiagnostics(w, r)
	case "/api/lab/maintenance":
		a.serveLabMaintenance(w, r)
	case "/api/lab/network-log":
		a.serveLabNetworkLog(w, r)
	case "/api/discover/smart-cache":
		a.serveLabSmartCache(w, r)
	case "/api/discover/list", "/api/discover/search", "/api/discover/detail", "/api/discover/person", "/api/discover/resolve", "/api/discover/library-cache", "/api/discover/poster", "/api/discover/prefetch", "/api/discover/prefetch/pause":
		a.serveLabDiscovery(w, r)
	case "/api/poster":
		a.servePosterHTTP(w, r)
	case "/api/identities", "/api/identities/resolve":
		a.serveIdentitiesHTTP(w, r)
	case "/api/platforms/status", "/api/platforms/cache", "/api/platforms/config", "/api/platforms/lookup", "/api/platforms/match", "/api/platforms/overrides", "/api/platforms/overrides/import":
		a.servePlatformHTTP(w, r)
	case "/api/window/tab":
		a.serveBrowserTab(w,r)
	case "/api/ping":
		if id:=r.Header.Get("X-Cine-Session"); diagnosticEnabled.Load() && a.auth(r) && uiDraftSession.MatchString(id) {
			expected:=time.Now().Add(45*time.Second).Round(0)
			a.watch.update(id,r.Header.Get("X-Cine-Detail")=="1",45*time.Second,func(){
				if delay:=time.Since(expected);delay>=10*time.Second{
					diagnosticEvent("INFO","motor",fmt.Sprintf("comprobación de ficha retrasada %d s; posible reposo o pausa del motor",int64(delay/time.Second)))
					return
				}
				traceDetailStall("ficha visible sin señal de interfaz durante 45 s")
			})
		}
		a.pageHeartbeat.Store(true)
		w.WriteHeader(204)
	case "/api/save", "/api/beacon-save":
		if r.Method != http.MethodPost || !a.auth(r) {
			http.Error(w, "No autorizado", 403)
			return
		}
		contents, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024*1024))
		if err != nil {
			http.Error(w, "Lista demasiado grande", 413)
			return
		}
		data := strings.TrimPrefix(string(contents), "\ufeff")
		if !utf8.ValidString(data) || countFilms(data) == 0 {
			http.Error(w, "No se han encontrado películas", 400)
			return
		}
		if err := a.save(data); err != nil {
			http.Error(w, "Error al guardar: "+err.Error(), 500)
			return
		}
		w.WriteHeader(204)
	case "/api/quit":
		if r.Method != http.MethodPost || !a.auth(r) {
			http.Error(w, "No autorizado", 403)
			return
		}
		w.WriteHeader(204)
		// Allow a pending save request time to finish before stopping the server.
		time.AfterFunc(2*time.Second, a.stop)
	default:
		http.NotFound(w, r)
	}
}
func (a *runningApp) save(data string) error {
	page, err := makeHTML(data, a.token)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(a.savePath), 0755); err != nil {
		return err
	}
	if err := replaceLibraryFile(a.savePath, []byte(data)); err != nil {
		return err
	}
	a.html = []byte(page)
	return nil
}

func randomToken() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

func serve() error {
	token, err := randomToken()
	if err != nil {
		return err
	}
	if _,e:=os.UserConfigDir();e!=nil{return fmt.Errorf("No se puede localizar la carpeta de datos del usuario; no se usará una biblioteca temporal: %w",e)}
	savePath := getSavePath()
	unlock, err := lockProfile(filepath.Dir(savePath))
	if err != nil {
		return err
	}
	diagnosticEvent("INFO", "perfil", "bloqueo adquirido")
	defer func() { unlock(); diagnosticEvent("INFO", "perfil", "bloqueo liberado") }()
	state, err := getInitialState(savePath)
	if err != nil {
		return err
	}
	page, err := makeHTML(state, token)
	if err != nil {
		return err
	}
	libPath := filepath.Join(filepath.Dir(savePath), "colecciones.json")
	var lib libraryState
	recovered := false
	if protectedLibraryEnabled {
		var recoveryErr error
		lib, recovered, recoveryErr = labLoadLibraryProtected(libPath, state)
		if recoveryErr != nil {
			return recoveryErr
		}
		if recovered {
			logDiagnostic("Biblioteca recuperada de copia local válida; original dañado conservado en cuarentena")
		}
	} else {
		lib = loadLibrary(libPath, state)
	}
	digest, digestErr:=libraryFingerprint(libPath)
	if digestErr!=nil{return digestErr}
	var recoveredState []libraryState
	if recovered{recoveredState=append(recoveredState,lib)}
	syncStore, syncErr := recoverSyncCheckpoint(filepath.Dir(savePath),readLibraryCheckpoint(libPath),recoveredState...)
	if syncErr != nil {
		// Do not commit an incomplete checkpoint or mirror it into a complete backup.
		return fmt.Errorf("No se pudo recuperar el historial local: %w", syncErr)
	}
	app := &runningApp{libraryDigest:digest,libraryRecovered: recovered, html: []byte(page), savePath: savePath, libraryPath: libPath, library: lib, platforms: newAvailabilityServer(filepath.Dir(savePath), appCacheRoot(filepath.Dir(savePath))), extraBackup: newExtraBackup(filepath.Dir(savePath)), syncStore: syncStore, token: token, stopCh: make(chan struct{})}
	if desktopFeatures {app.resolvePendingCopies(lib,true)}
	defer func() {
		app.watch.finish()
		app.tabs.finish()
		app.stop()
		diagnosticEvent("INFO", "cierre", fmt.Sprintf("copia adicional; goroutines=%d", runtime.NumGoroutine()))
		app.extraBackup.finish(app,2*time.Second)
		diagnosticEvent("INFO", "cierre", "guardando caché de fichas")
		app.flushLabCatalog()
		diagnosticEvent("INFO", "cierre", "guardando caché de disponibilidad")
		app.platforms.flushProviderCache()
	}()
	app.touch()
	go app.extraBackup.run(app)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("no se ha podido iniciar la aplicación local: %w", err)
	}

	server := &http.Server{Handler: diagnosticHTTP(localHTTPGuard(listener.Addr().String(),http.HandlerFunc(app.serveHTTP))), ReadHeaderTimeout: 6 * time.Second, ReadTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			diagnosticError("motor", "servidor detenido inesperadamente", err)
		}
	}()
	url := "http://" + listener.Addr().String() + "/"
	diagnosticEvent("INFO", "motor", "servidor local activo")
	if err := launchVisualWindow(url, appWindowProfile(filepath.Dir(savePath)), app.stop, func() bool { return app.pageHeartbeat.Load() },func(){app.tabs.start(app.stop,time.Minute,5*time.Second)}); err != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		server.Shutdown(ctx)
		return fmt.Errorf("no se pudo abrir la ventana visual: %w", err)
	}
	// A forced browser shutdown does not always fire pagehide. Reclaim the helper
	// after a prolonged absence of heartbeat traffic (including when the app is closed).
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-app.stopCh:
			diagnosticEvent("INFO", "motor", "cierre solicitado")
			return closeLocalServer(server)
		case <-ticker.C:
			if !nativeDesktopWindowActive.Load() && time.Since(time.Unix(app.lastActivity.Load(), 0)) > 12*time.Minute {
				diagnosticEvent("WARN", "motor", "cierre por inactividad de modo compatible")
				return closeLocalServer(server)
			}
		}
	}
}

// Closing the UI can race with a slow OneDrive HTTP request. A shutdown
// deadline is not an application error and must not open a native Windows
// 'context deadline exceeded' dialog after the library was already saved.
func closeLocalServer(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := server.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		logDiagnostic("Cierre del servidor local: operación pendiente excedió el tiempo; se cierra la conexión sin mostrar error de aplicación")
		_ = server.Close()
		return nil
	}
	return err
}

func main() {
	diagnosticStart()
	defer diagnosticPanic()
	defer diagnosticEvent("INFO", "sesion", "fin")
	if maybeNativeChild() {
		return
	}
	if err := serve(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		diagnosticError("motor", "fallo fatal", err)
		notifyError("Selector Cine 365", err.Error())
	}
}
