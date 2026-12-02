param([Parameter(Mandatory)][string]$Executable)
$ErrorActionPreference='Stop'
$root=Join-Path ([IO.Path]::GetTempPath()) ('cine-fallo-host-'+[guid]::NewGuid())
$loader=Join-Path $env:APPDATA 'AtlasDelCine/webview2/WebView2Loader.dll'
$env:APPDATA=Join-Path $root 'config'
$env:LOCALAPPDATA=Join-Path $root 'cache'
New-Item -ItemType Directory -Force "$env:APPDATA/AtlasDelCine/webview2",$env:LOCALAPPDATA | Out-Null
if(Test-Path $loader){Copy-Item -LiteralPath $loader -Destination "$env:APPDATA/AtlasDelCine/webview2"}
$log=Join-Path $env:APPDATA 'Selector_Cine_365/logs/diagnostico-motor.log'
foreach($mode in 'host-activo','fallo-inicial'){
 if($mode -eq 'fallo-inicial'){
  $env:WEBVIEW2_BROWSER_EXECUTABLE_FOLDER=Join-Path $root 'runtime-vacio'
  New-Item -ItemType Directory -Path $env:WEBVIEW2_BROWSER_EXECUTABLE_FOLDER | Out-Null
 }
 $app=Start-Process -FilePath $Executable -PassThru
 try{
  for($i=0;$i -lt 180;$i++){
   if($app.HasExited){throw "Salida antes de cargar: $mode"}
   if((Test-Path $log) -and (Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO motor primer heartbeat")){break}
   Start-Sleep -Milliseconds 250
  }
  if(!(Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO motor primer heartbeat")){throw 'Falta heartbeat'}
  $children=Get-CimInstance Win32_Process -Filter "ParentProcessId=$($app.Id)"
  if($mode -eq 'host-activo'){
   $child=$children | Where-Object CommandLine -Match '\s--webview2-host\s' | Select-Object -First 1
   if(!$child){throw 'No se encontró el host nativo'}
   $view=Get-Process -Id $child.ProcessId
   $view.Kill(); $view.WaitForExit()
  } else {
   if(!(Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO nativo Modo compatible abierto con navegador dedicado")){throw 'No se activó el modo compatible'}
   $child=$children | Where-Object CommandLine -Match 'perfil_compatible_v7_3' | Select-Object -First 1
   if(!$child){throw 'No se encontró el navegador de prueba'}
   $view=Get-Process -Id $child.ProcessId
   if(!$view.CloseMainWindow()){throw 'No se pudo cerrar el navegador dedicado'}
  }
  if(!$app.WaitForExit(20000) -or !$view.HasExited){throw "Quedó un proceso activo: $mode"}
  if(!(Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO perfil bloqueo liberado")){throw 'El perfil no se liberó'}
  Write-Output "$mode completado: ventana, motor y bloqueo liberados"
 }finally{if(!$app.HasExited){$app.Kill($true);$app.WaitForExit()};$app.Dispose()}
}
