param([Parameter(Mandatory)][string]$Executable)
$ErrorActionPreference = 'Stop'
$root = Join-Path ([IO.Path]::GetTempPath()) ('cine-window-' + [guid]::NewGuid())
$loader = Join-Path $env:APPDATA 'AtlasDelCine/webview2/WebView2Loader.dll'
$env:APPDATA = Join-Path $root 'roaming'
$env:LOCALAPPDATA = Join-Path $root 'local'
New-Item -ItemType Directory -Force "$env:APPDATA/AtlasDelCine/webview2", $env:LOCALAPPDATA | Out-Null
if (Test-Path -LiteralPath $loader) { Copy-Item -LiteralPath $loader -Destination "$env:APPDATA/AtlasDelCine/webview2" }
$log = Join-Path $env:APPDATA 'Selector_Cine_365/logs/diagnostico-motor.log'
for ($i=0; $i -lt 3; $i++) {
    $app = Start-Process -FilePath $Executable -PassThru
    try {
        $ready = $false
        for ($j=0; $j -lt 150 -and !$app.HasExited; $j++) {
            if ((Test-Path $log) -and (Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO motor primer heartbeat")) { $ready=$true; break }
            Start-Sleep -Milliseconds 400
        }
        if (!$ready) { throw 'Falta el heartbeat de la ventana nativa' }
        $hostProcess = Get-CimInstance Win32_Process -Filter "ParentProcessId=$($app.Id)" | Where-Object { $_.CommandLine -match '--webview2-host' } | Select-Object -First 1
        if (!$hostProcess) { throw 'No se encontró el host nativo del perfil de prueba' }
        $view = Get-Process -Id $hostProcess.ProcessId
        if (!$view.CloseMainWindow()) { throw 'La ventana no aceptó WM_CLOSE' }
        if (!$app.WaitForExit(20000) -or !$view.HasExited) { throw 'Persisten procesos del perfil de prueba' }
        if (!(Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO perfil bloqueo liberado")) { throw 'Falta la liberación del perfil' }
    } finally {
        if (!$app.HasExited) { $app.Kill($true); $app.WaitForExit() }
        $app.Dispose()
    }
}
Write-Output 'Tres cierres nativos y liberaciones del perfil verificados.'
