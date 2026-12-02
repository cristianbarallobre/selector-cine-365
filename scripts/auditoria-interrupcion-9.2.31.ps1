param([Parameter(Mandatory)][string]$Executable)
$ErrorActionPreference='Stop'
$root=Join-Path ([IO.Path]::GetTempPath()) ('cine-interrupcion-'+[guid]::NewGuid())
$loader=Join-Path $env:APPDATA 'AtlasDelCine/webview2/WebView2Loader.dll'
$env:APPDATA=Join-Path $root 'config'
$env:LOCALAPPDATA=Join-Path $root 'cache'
New-Item -ItemType Directory -Force "$env:APPDATA/AtlasDelCine/webview2",$env:LOCALAPPDATA | Out-Null
if(Test-Path $loader){Copy-Item -LiteralPath $loader -Destination "$env:APPDATA/AtlasDelCine/webview2"}
$client=[Net.Http.HttpClient]::new()
$client.Timeout=[TimeSpan]::FromSeconds(15)
$expected=$null
for($cycle=0;$cycle -lt 4;$cycle++){
 $app=Start-Process -FilePath $Executable -PassThru
 try{
  for($j=0;$j -lt 80;$j++){
   $listener=Get-NetTCPConnection -OwningProcess $app.Id -State Listen -ErrorAction SilentlyContinue | Where-Object LocalAddress -eq '127.0.0.1' | Select-Object -First 1
   if($listener){break}
   Start-Sleep -Milliseconds 100
  }
  if(!$listener){throw 'Sin servidor local'}
  $url="http://127.0.0.1:$($listener.LocalPort)"
  $page=$client.GetStringAsync("$url/").GetAwaiter().GetResult()
  if($page -notmatch "const token='([0-9a-f]{32})'"){throw 'No se pudo identificar la sesión de prueba'}
  $client.DefaultRequestHeaders.Remove('X-Atlas-Token') | Out-Null
  $client.DefaultRequestHeaders.Add('X-Atlas-Token',$Matches[1])
  $initial=$client.GetAsync("$url/api/library").GetAwaiter().GetResult()
  $client.DefaultRequestHeaders.Remove("If-Match") | Out-Null
  $client.DefaultRequestHeaders.Add("If-Match",$initial.Headers.ETag.ToString())
  $state=$initial.Content.ReadAsStringAsync().GetAwaiter().GetResult() | ConvertFrom-Json
  $initial.Dispose()
  if($cycle -gt 0 -and $state.lists[0].name -notin @($expected,"En curso $($cycle-1)")){throw 'Falta el último guardado confirmado'}
  if($cycle -eq 3){Write-Output 'Tres interrupciones, reapertura inmediata y biblioteca íntegra';break}
  $state.lists[0].name="Confirmado $cycle"
  $expected=$state.lists[0].name
  $body=[Net.Http.StringContent]::new(($state|ConvertTo-Json -Depth 40 -Compress),[Text.Encoding]::UTF8,'application/json')
  $response=$client.PostAsync("$url/api/library",$body).GetAwaiter().GetResult()
  $response.EnsureSuccessStatusCode() | Out-Null
  $client.DefaultRequestHeaders.Remove("If-Match") | Out-Null
  $client.DefaultRequestHeaders.Add("If-Match",$response.Headers.ETag.ToString())
  $response.Dispose(); $body.Dispose()
  $state.lists[0].name="En curso $cycle"
  $body=[Net.Http.StringContent]::new(($state|ConvertTo-Json -Depth 40 -Compress),[Text.Encoding]::UTF8,'application/json')
  $pending=$client.PostAsync("$url/api/library",$body)
  Start-Sleep -Milliseconds (1+$cycle*2)
 }finally{
  if(!$app.HasExited){$app.Kill($true);$app.WaitForExit()}
  $app.Dispose()
 }
}
$client.Dispose()
