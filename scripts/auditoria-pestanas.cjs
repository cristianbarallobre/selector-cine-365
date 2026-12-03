'use strict';
const fs=require('node:fs/promises');
const path=require('node:path');
const wait=ms=>new Promise(r=>setTimeout(r,ms));
async function main(){
  const [profile,url]=process.argv.slice(2);
  let port;
  for(let i=0;i<200&&!port;i++){
    try{port=Number((await fs.readFile(path.join(profile,'DevToolsActivePort'),'utf8')).split('\n')[0]);}catch{}
    if(!port)await wait(100);
  }
  if(!port)throw Error('Edge no abrió su puerto de prueba');
  const base='http://127.0.0.1:'+port;
  const open=async()=>{const r=await fetch(base+'/json/new?'+encodeURIComponent(url),{method:'PUT'});return r.json();};
  const close=tab=>fetch(base+'/json/close/'+tab.id);
  const connect=async tab=>{
    const ws=new WebSocket(tab.webSocketDebuggerUrl);
    await new Promise((ok,fail)=>{ws.onopen=ok;ws.onerror=fail;});
    let next=0;const pending=new Map();
    ws.onmessage=e=>{const m=JSON.parse(e.data);if(m.id){const p=pending.get(m.id);pending.delete(m.id);if(m.error)p.fail(Error(m.error.message));else p.ok(m.result);}};
    return {ws,send:(method,params={})=>new Promise((ok,fail)=>{const id=++next;pending.set(id,{ok,fail});ws.send(JSON.stringify({id,method,params}));})};
  };
  const first=await open(),a=await connect(first);
  const ev=async(c,expression)=>(await c.send('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true})).result.value;
  const ready=async c=>{
    for(let i=0;i<100;i++){if(await ev(c,"document.readyState==='complete' && document.documentElement.hasAttribute('data-cine-browser-tab')"))return;await wait(100);}
    throw Error('La pestaña no terminó de cargar');
  };
  await ready(a);
  for(let i=0;i<100&&(await fetch(url+'/test-connected')).status!==204;i++)await wait(100);
  if((await fetch(url+'/test-connected')).status!==204)throw Error('El navegador no estableció la conexión');
  const second=await open(),b=await connect(second);
  await ready(b);
  await b.send('Page.setWebLifecycleState',{state:'frozen'});
  await close(first);
  await wait(Number(process.env.CINE_SESSION_HOLD_MS)||95000);
  if((await fetch(url+'/api/ping')).status!==204)throw Error('El motor se cerró con otra pestaña congelada');
  await b.send('Page.setWebLifecycleState',{state:'active'});
  if(await ev(b,"fetch('/api/ping').then(r=>r.status)")!==204)throw Error('Se perdió la sesión al reanudar');
  await close(second);a.ws.close();b.ws.close();
}
main().catch(e=>{console.error(e);process.exit(1);});
