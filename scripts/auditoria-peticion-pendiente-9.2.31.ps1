param([Parameter(Mandatory)][string]$Executable)
$ErrorActionPreference='Stop'
$root=Join-Path ([IO.Path]::GetTempPath()) ('cine-http-pendiente-'+[guid]::NewGuid())
$loader=Join-Path $env:APPDATA 'AtlasDelCine/webview2/WebView2Loader.dll'
$env:APPDATA=Join-Path $root 'config'
$env:LOCALAPPDATA=Join-Path $root 'cache'
$data=Join-Path $env:APPDATA 'Selector_Cine_365'
New-Item -ItemType Directory -Force "$env:APPDATA/AtlasDelCine/webview2",$data,$env:LOCALAPPDATA | Out-Null
if(Test-Path $loader){Copy-Item -LiteralPath $loader -Destination "$env:APPDATA/AtlasDelCine/webview2"}
$fixture='{"version":1,"active_id":"atlas","lists":[{"id":"atlas","name":"Prueba","text":"☐ Ejemplo (2001)"}]}'
[IO.File]::WriteAllText("$data/colecciones.json",$fixture)
$log=Join-Path $data 'logs/diagnostico-motor.log'
$app=Start-Process -FilePath $Executable -PassThru
try{
 for($i=0;$i -lt 100;$i++){
  if((Test-Path $log) -and (Select-String -Quiet -Path $log -Pattern "pid=$($app.Id) INFO motor primer heartbeat")){break}
  Start-Sleep -Milliseconds 200
 }
 $port=(Get-NetTCPConnection -OwningProcess $app.Id -State Listen | Where-Object LocalAddress -eq '127.0.0.1' | Select-Object -First 1).LocalPort
 $page=(Invoke-WebRequest -UseBasicParsing "http://127.0.0.1:$port/").Content
 if($page -notmatch "const token='([0-9a-f]{32})'"){throw 'Falta sesión de prueba'}
 $key=$Matches[1]
 $sock=[Net.Sockets.TcpClient]::new('127.0.0.1',[int]$port)
 $stream=$sock.GetStream()
 $old=(Get-Content $log | Select-String 'POST /api/library$' | Measure-Object).Count
 $head="POST /api/library HTTP/1.1`r`nHost: 127.0.0.1:$port`r`nX-Atlas-Token: $key`r`nContent-Type: application/json`r`nContent-Length: 8192`r`n`r`n{"
 $bytes=[Text.Encoding]::ASCII.GetBytes($head);$stream.Write($bytes,0,$bytes.Length)
 for($i=0;$i -lt 50;$i++){if((Get-Content $log | Select-String 'POST /api/library$' | Measure-Object).Count -gt $old){break};Start-Sleep -Milliseconds 50}
 if((Get-Content $log | Select-String 'POST /api/library$' | Measure-Object).Count -le $old){throw 'La petición no alcanzó el servidor'}
 $child=Get-CimInstance Win32_Process -Filter "ParentProcessId=$($app.Id)" | Where-Object CommandLine -Match 'webview2-host' | Select-Object -First 1
 $view=Get-Process -Id $child.ProcessId
 $clock=[Diagnostics.Stopwatch]::StartNew()
 if(!$view.CloseMainWindow() -or !$app.WaitForExit(12000) -or !$view.HasExited){throw 'Cierre bloqueado por cliente HTTP'}
 if(!(Select-String -Quiet -Path $log -Pattern 'operación pendiente excedió el tiempo')){throw 'Faltó confirmación del plazo de cierre HTTP'}
 $saved=Get-Content -Raw -LiteralPath "$data/colecciones.json"|ConvertFrom-Json
 if($saved.lists[0].text -ne '☐ Ejemplo (2001)'){throw 'Se alteró el guardado válido'}
 Write-Output "Cierre con escritura HTTP incompleta: $($clock.ElapsedMilliseconds) ms, biblioteca válida"
}finally{if($sock){$sock.Dispose()};if(!$app.HasExited){$app.Kill($true);$app.WaitForExit()};$app.Dispose()}
