// One loopback connection for the browser's documents, including frozen tabs.
// The browser terminates the worker when the final owning document disappears.
let clients=0, controller, reconnect;
async function hold(token){
 if(controller||!clients)return;
 const current=new AbortController();controller=current;
 try{
  const response=await fetch('/api/window/tab',{method:'POST',headers:{'X-Atlas-Token':token},signal:current.signal,cache:'no-store'});
  if(response.ok)await response.text();
 }catch(error){if(!current.signal.aborted)console.debug('Se interrumpió la conexión local de pestañas');}
 finally{
  if(controller===current){
   controller=null;
   if(clients)reconnect=setTimeout(()=>hold(token),500);
  }
 }
}
onconnect=event=>{
 const port=event.ports[0];
 let joined=false;
 port.onmessage=({data})=>{
  if(data?.type==='join'&&!joined){
   joined=true;clients++;clearTimeout(reconnect);void hold(data.token);
  }else if(data?.type==='leave'&&joined){
   joined=false;clients--;port.close();
   if(!clients){clearTimeout(reconnect);controller?.abort();controller=null;}
  }
 };
};
