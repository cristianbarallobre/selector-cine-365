# Selector Cine 365

Aplicación de uso personal para organizar colecciones de cine. Puedes marcar películas como vistas, buscarlas en tus listas y sortear qué ver. TMDB añade fichas, carteles y disponibilidad en España. En escritorio el guardado principal es local y puedes elegir una carpeta para conservar una copia adicional.

## Descargas

La versión de escritorio para Windows, macOS y Linux es la 9.2.36.

| Equipo | Versión estable | Requisitos |
| --- | --- | --- |
| Linux x86-64 | [9.2.36 para Linux](https://github.com/cristianbarallobre/selector-cine-365/releases/download/v9.2.36-desktop/Selector_Cine_365_Linux_x86_64_9.2.36.tar.gz) | Sesión gráfica y Chromium o Google Chrome |
| Windows | [9.2.36 para Windows](https://github.com/cristianbarallobre/selector-cine-365/releases/download/v9.2.36-desktop/Selector_Cine_365_Windows_9.2.36.exe) | Windows 10 u 11 de 64 bits y Microsoft Edge WebView2 Runtime |
| Mac con chip de Apple | [9.2.36 para Apple Silicon](https://github.com/cristianbarallobre/selector-cine-365/releases/download/v9.2.36-desktop/Selector_Cine_365_Mac_Apple_Silicon_9.2.36.zip) | macOS 12 o posterior |
| Mac con procesador Intel | [9.2.36 para Intel](https://github.com/cristianbarallobre/selector-cine-365/releases/download/v9.2.36-desktop/Selector_Cine_365_Mac_Intel_9.2.36.zip) | macOS 12 o posterior |

Windows, macOS y Linux comparten la interfaz de escritorio.

[Publicación y suma SHA-256 de Windows 9.2.36](https://github.com/cristianbarallobre/selector-cine-365/releases/tag/v9.2.36-desktop)

## Instalar o actualizar

- **Windows.** Cierra la app anterior y abre el nuevo EXE portátil. Si falta WebView2, instala el runtime de Microsoft. SmartScreen puede mostrar un aviso al abrir la descarga.
- **Mac.** Descomprime el ZIP de tu procesador y mueve la aplicación a **Aplicaciones**. Los paquetes tienen firma ad hoc y Apple no los ha notarizado. Verifica su origen antes de autorizar la apertura en **Privacidad y seguridad**.

- **Linux x86-64.** Extrae el archivo `.tar.gz` y ejecuta `./Selector_Cine_365` desde una sesión gráfica con Chromium o Google Chrome instalado.

[Última versión de escritorio](https://github.com/cristianbarallobre/selector-cine-365/releases/latest) · [Sumas SHA-256](https://github.com/cristianbarallobre/selector-cine-365/releases/download/v9.2.36-desktop/SHA256SUMS.txt) · [Todas las publicaciones](https://github.com/cristianbarallobre/selector-cine-365/releases)

## Guardado y copia adicional

En Windows, macOS y Linux los datos se guardan automáticamente en el equipo. En **Mis listas → Guardado y copia adicional** puedes elegir otra carpeta. La copia contiene la biblioteca personal y el historial de actividad, no las claves ni la caché. Se conserva la copia anterior y hasta 14 copias diarias, sujetas al presupuesto de espacio. Si la carpeta pertenece a un servicio de almacenamiento, ese servicio gestiona sus propias copias. La aplicación no conecta cuentas ni combina bibliotecas. Para trasladar los datos a otro equipo, exporta e importa el JSON manualmente.

El historial de actividad conserva hasta 10.000 movimientos confirmados de la biblioteca, con búsqueda, filtros y paginación. Su almacenamiento está separado de la biblioteca; el guardado confirma ambos mediante una referencia verificada. Exporta una copia completa desde la aplicación para trasladar datos o volver a una versión anterior.

Si borras una lista, puedes recuperar la biblioteca desde una copia anterior al borrado. [Cómo recuperar una lista](docs/GUIA_SINCRONIZACION_SEGURA.md#recuperar-una-lista-borrada)

## Manuales

- [Manual completo](docs/MANUAL_COMPLETO_SELECTOR_CINE_365.md) · [PDF](docs/MANUAL_COMPLETO_SELECTOR_CINE_365.pdf) · [Word](docs/MANUAL_COMPLETO_SELECTOR_CINE_365.docx)
- [Guía de Mac](MACOS.md)
- [Guardado y recuperación](docs/GUIA_SINCRONIZACION_SEGURA.md) · [PDF](docs/GUIA_SINCRONIZACION_SEGURA.pdf) · [Word](docs/GUIA_SINCRONIZACION_SEGURA.docx)
- [Rutas de datos](docs/UBICACIONES_DATOS_SELECTOR_CINE_365.md) · [Índice de documentación](docs/README.md) · [Historial](CHANGELOG.md)

## Código y versiones anteriores

El tag de escritorio identifica el código que se compiló para Windows, macOS y Linux 9.2.36. La rama principal integra el código de escritorio y la documentación; las descargas estables se identifican mediante su tag. Consulta las releases para saber qué versión está publicada. [Fuente 9.2.36](https://github.com/cristianbarallobre/selector-cine-365/tree/v9.2.36-desktop)

La 9.2.32 se conserva como [descarga de respaldo](https://github.com/cristianbarallobre/selector-cine-365/releases/tag/v9.2.32-desktop).

La versión 9.2.34 mantiene la sesión al cerrar una pestaña si otra sigue congelada en el navegador predeterminado de Windows.

Autor: Cristian Barallobre Rúa.

## Licencia de la edición pública

Cristian Barallobre Rúa concede el uso, la copia, la modificación y la distribución del software propio de la edición pública de Selector Cine 365 bajo la **GNU General Public License, versión 3 exclusivamente** (`GPL-3.0-only`). Esta licencia se aplica expresamente al código y a los binarios de la versión **9.2.36 de escritorio**, etiqueta `v9.2.36-desktop` (commit `787ee927796b3d8f324dafb2a5eeda2a9ff237cd`). El programa se distribuye sin garantía, en los términos de la [licencia completa](LICENSE). Los datos, imágenes, marcas y demás materiales de terceros conservan sus propias condiciones.
