# Estado de Selector Cine 365

Windows, macOS y Linux 9.2.36 comparten el código Go y la interfaz web de escritorio. Las ventanas nativas usan WebView2 y WKWebView respectivamente. Linux abre una ventana dedicada de Chromium o Google Chrome.

- **Escritorio vigente.** Biblioteca, búsqueda global, favoritos con orden manual, filtros, Descubrir, selección múltiple de plataformas, estadísticas y guardado local, copia adicional opcional e historial de actividad. [Publicación 9.2.36](https://github.com/cristianbarallobre/selector-cine-365/releases/tag/v9.2.36-desktop)

GitHub Actions compila Windows x64, Linux x86-64 y macOS Intel y Apple Silicon. El guardado local y la copia adicional se prueban con carpetas temporales. El historial es independiente de la biblioteca; no existe conexión a cuentas externas. Se validan también las credenciales TMDB, caducidad de caché, rendimiento e interfaz.

[Manuales y archivo](README.md) · [Pruebas en GitHub Actions](https://github.com/cristianbarallobre/selector-cine-365/actions/workflows/desktop-release.yml)
