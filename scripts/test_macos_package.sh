#!/bin/bash
set -euo pipefail
work=$(mktemp -d)
unzip -q "$1" -d "$work/package"
bundle="$work/package/Selector Cine 365.app"
codesign --verify --deep --strict "$bundle"
swiftc scripts/test_macos_webkit.swift -o "$work/probar-webkit"
# Start the packaged binary with an isolated profile and verify its own WKWebView heartbeat.
mkdir "$work/home"
HOME="$work/home" "$bundle/Contents/MacOS/SelectorCine365" >"$work/app.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true' EXIT
log="$work/home/Library/Application Support/Selector_Cine_365/logs/diagnostico-motor.log"
for i in {1..90}; do
  if grep -q 'WKWebView: interfaz iniciada' "$log" 2>/dev/null; then break; fi
  kill -0 "$pid" || { cat "$work/app.log"; exit 1; }
  sleep 1
done
grep -q 'WKWebView: interfaz iniciada' "$log" || { cat "$work/app.log" "$log"; exit 1; }
# The diagnostics intentionally omit URLs. Discover the packaged process's loopback listener.
port=$(lsof -nP -a -p "$pid" -iTCP -sTCP:LISTEN -Fn | sed -n 's/^n127\.0\.0\.1:\([0-9][0-9]*\)$/\1/p' | head -n 1)
test -n "$port"
url="http://127.0.0.1:$port/"
test -n "$url"
expected=$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' version.go)
 test -n "$expected"
 test "$(/usr/libexec/PlistBuddy -c 'Print CFBundleShortVersionString' "$bundle/Contents/Info.plist")" = "$expected"
 sed "s/__CINE_EXPECTED_VERSION__/$expected/g" scripts/test_desktop_picker.js > "$work/test_desktop_picker.js"
 { echo 'return ('; cat "$work/test_desktop_picker.js"; echo ')'; } > "$work/picker-return.js"
 for size in "960 680" "1200 820" "1600 1000"; do
   read -r width height <<< "$size"
   echo "Validando interfaz WebKit: ${width}x${height}"
   "$work/probar-webkit" "$url" "$work/picker-return.js" "$width" "$height"
 done

cat scripts/test_catalogue_session.js > "$work/catalogue.js"
echo 'return await exerciseCatalogue();' >> "$work/catalogue.js"
"$work/probar-webkit" "$url" "$work/catalogue.js"

# Request a normal application quit and verify the backend completed cleanup.
swift -e 'import AppKit; guard let app = NSRunningApplication(processIdentifier: Int32(CommandLine.arguments[1])!), app.terminate() else { exit(1) }' "$pid"
for i in {1..100}; do kill -0 "$pid" 2>/dev/null || break; sleep .25; done
if kill -0 "$pid" 2>/dev/null; then echo "El proceso continúa después del cierre"; tail -40 "$log"; cat "$work/app.log"; exit 1; fi
wait "$pid"
trap - EXIT
grep -q "pid=$pid .*perfil bloqueo liberado" "$log"

grep -q "Auditoria cierre 9233" "$work/home/Library/Application Support/Selector_Cine_365/colecciones.json"
