param([Parameter(Mandatory)][string]$Executable,[int]$DuracionMs=0,[switch]$ObservadorInterno)
$ErrorActionPreference='Stop'
$root=Join-Path ([IO.Path]::GetTempPath()) ('cine-fichas-'+[guid]::NewGuid())
$loader=Join-Path $env:APPDATA 'AtlasDelCine/webview2/WebView2Loader.dll'
$env:APPDATA=Join-Path $root 'config'
$env:LOCALAPPDATA=Join-Path $root 'cache'
$data=Join-Path $env:APPDATA 'Selector_Cine_365'
$cache=Join-Path $env:LOCALAPPDATA 'Selector_Cine_365/cache'
New-Item -ItemType Directory -Force "$env:APPDATA/AtlasDelCine/webview2",$data,$cache | Out-Null
if(Test-Path $loader){Copy-Item -LiteralPath $loader -Destination "$env:APPDATA/AtlasDelCine/webview2"}
[IO.File]::WriteAllText("$data/mis_365_peliculas.txt","☐ 001. Auditoria (2001)")
[IO.File]::WriteAllText("$data/identificaciones_tmdb.json",'{"auditoria|2001":123}')
$now=[DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$record=@{data=@{id=123;title='Auditoria';release_date='2001-01-01';cast=@();genres=@()};meta_at=$now;extra_at=$now;providers_at=$now}
$disk=@{version=1;items=@{'123'=$record};resolved=@{'auditoria|2001'=123}}
[IO.File]::WriteAllText("$cache/tmdb_fichas_lab.json",($disk|ConvertTo-Json -Compress -Depth 10))
$socket=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,0)
$socket.Start();$port=$socket.LocalEndpoint.Port;$socket.Stop()
$env:WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS="--remote-debugging-port=$port --remote-debugging-address=127.0.0.1"
$app=Start-Process -FilePath $Executable -PassThru
try{
 $log=Join-Path $data 'logs/diagnostico-motor.log'
 $ready=$false
 for($i=0;$i -lt 180 -and !$app.HasExited;$i++){
  if((Test-Path $log) -and (Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO motor primer heartbeat")){$ready=$true;break}
  Start-Sleep -Milliseconds 250
 }
 if(!$ready){throw 'El perfil temporal no terminó el arranque'}
 $listener=Get-NetTCPConnection -OwningProcess $app.Id -State Listen | Where-Object LocalAddress -eq '127.0.0.1' | Select-Object -First 1
 if ($ObservadorInterno) {
  $marca=Join-Path $data 'mis_365_peliculas.txt'
  $resultado=''
  for($i=0;$i -lt 900 -and !$app.HasExited;$i++){
   # El editor sustituye el TXT de forma atómica mientras esta sonda lo consulta.
   try {
    $stream=[IO.File]::Open($marca,[IO.FileMode]::Open,[IO.FileAccess]::Read,([IO.FileShare]::ReadWrite -bor [IO.FileShare]::Delete))
    try {
     $reader=[IO.StreamReader]::new($stream)
     try {$resultado=$reader.ReadToEnd()} finally {$reader.Dispose()}
    } finally {$stream.Dispose()}
   } catch [IO.IOException] {
    $win32=$_.Exception.GetBaseException().HResult -band 0xffff
    if($win32 -notin @(32,33)){throw}
   }
   if($resultado.StartsWith('AUDITORIA-FICHAS-')){break}
   Start-Sleep -Milliseconds 100
  }
  if($resultado -ne 'AUDITORIA-FICHAS-150-OK'){throw 'La ventana no confirmó 150 fichas abiertas, la última visible y cero excepciones'}
  Write-Output '150 ciclos confirmados por la ventana nativa'
 } else {
  node (Join-Path $PSScriptRoot 'auditoria-fichas-9.2.31.cjs') $port $DuracionMs $listener.LocalPort
  if($LASTEXITCODE){throw 'Falló la prueba de fichas'}
 }
 $child=Get-CimInstance Win32_Process -Filter "ParentProcessId=$($app.Id)" | Where-Object CommandLine -Match 'webview2-host' | Select-Object -First 1
 $hostApp=Get-Process -Id $child.ProcessId
 if(!$hostApp.CloseMainWindow() -or !$app.WaitForExit(20000) -or !$hostApp.HasExited){throw 'Persisten procesos de prueba'}
 Write-Output 'Cierre con ficha abierta verificado'
}finally{if(!$app.HasExited){$app.Kill($true);$app.WaitForExit()};$app.Dispose()}
