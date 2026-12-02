const {setTimeout:delay}=require('node:timers/promises');
(async()=>{
 const port=Number(process.argv[2]);const duration=Math.max(0,Number(process.argv[3]||0));
 const http=require('node:http');
 const expected='http://127.0.0.1:'+Number(process.argv[4])+'/';
 let target,last='sin respuesta';
 async function targets(){
  return new Promise((resolve,reject)=>{
   const req=http.get({hostname:'127.0.0.1',port,path:'/json/list',timeout:1500},res=>{
    let body='';res.setEncoding('utf8');res.on('data',chunk=>{body+=chunk});
    res.on('end',()=>{try{resolve(JSON.parse(body))}catch(e){reject(e)}});
   });
   req.on('timeout',()=>req.destroy(Error('timeout')));req.on('error',reject);
  });
 }
 for(let i=0;i<200&&!target;i++){
  try {const pages=await targets();last=pages.map(p=>p.type).join(',');target=pages.find(p=>p.webSocketDebuggerUrl && p.url===expected);}
  catch(e){last=e.code||e.message;}
  if(!target)await delay(200);
 }
 if(!target)throw Error('No se encontró la ventana del perfil temporal en CDP: '+last);
 const ws=new WebSocket(target.webSocketDebuggerUrl);
 await new Promise((ok,fail)=>{ws.onopen=ok;ws.onerror=fail});
 const pending=new Map();let seq=0,errors=0;
 ws.onmessage=e=>{const m=JSON.parse(e.data);if(m.method==='Runtime.exceptionThrown') errors++;const cb=pending.get(m.id);if(cb){pending.delete(m.id);cb(m)}};
 const cdp=(method,params={})=>new Promise((resolve,reject)=>{let id=++seq;const t=setTimeout(()=>reject(Error(method+' timeout')),110000);pending.set(id,m=>{clearTimeout(t);m.error?reject(Error(m.error.message)):resolve(m.result)});ws.send(JSON.stringify({id,method,params}))});
 await cdp('Runtime.enable');
 let ready=false;
 for(let i=0;i<100&&!ready;i++){try{const result=await cdp('Runtime.evaluate',{returnByValue:true,expression:"document.readyState==='complete' && document.querySelector('#libraryApp')?.hidden===false && !!document.querySelector('.lab-film-detail-button')"});ready=result.result.value===true;}catch(e){if(!/context/i.test(e.message))throw e;}if(!ready)await delay(200);}
 if(!ready)throw Error('La ventana de prueba no terminó de cargar');
 const snapshots=[];const sample=async()=>{await cdp('HeapProfiler.collectGarbage');const dom=await cdp('Memory.getDOMCounters');const heap=await cdp('Runtime.getHeapUsage');snapshots.push({at:new Date().toISOString(),nodes:dom.nodes,listeners:dom.jsEventListeners,heapBytes:heap.usedSize});};let sampledAt=0;let cycles=0;const start=Date.now();
 do {
 const result=await cdp('Runtime.evaluate',{awaitPromise:true,returnByValue:true,expression:'('+ (async function(){
  const wait=ms=>new Promise(ok=>setTimeout(ok,ms));
  const until=async fn=>{for(let j=0;j<125;j++){if(fn())return;await wait(20)}throw Error("La ficha no respondió: "+document.getElementById("labDiscoverStatus")?.textContent)};
  await until(()=>document.querySelector('.lab-film-detail-button')&&!document.querySelector('#libraryApp').hidden);
  for(let i=0;i<150;i++){
   document.querySelector('.lab-film-detail-button').click();
   await until(()=>!document.querySelector('#labDetailOverlay').hidden && document.querySelector('#labDetailTitle').textContent==='Auditoria');
   if(i!==149)document.querySelector('#labDetailClose').click();
   if(i%10===0){document.querySelector('[data-view="statistics"]')?.click();document.querySelector('[data-view="library"]')?.click()}
  }
  return {ciclos:150,fichaAbierta:!document.querySelector('#labDetailOverlay').hidden};
 }).toString()+')()'});
 if(result.exceptionDetails)throw Error(result.exceptionDetails.exception?.description||'Fallo de interfaz');
 cycles+=result.result.value.ciclos;if(cycles===150||Date.now()-sampledAt>60000){await sample();sampledAt=Date.now();}
 if(Date.now()-start < duration){await cdp('Runtime.evaluate',{expression:"document.querySelector('#labDetailClose').click()"});await delay(400);}
 }while(Date.now()-start<duration);
 await sample();console.log(JSON.stringify({ciclos:cycles,duracionMs:Date.now()-start,excepciones:errors,snapshots}));ws.close();
 if(errors)process.exitCode=1;
})().catch(err=>{console.error(err.message);process.exit(1)});
