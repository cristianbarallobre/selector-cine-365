'use strict';
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const discover = fs.readFileSync('lab_discover_windows.html','utf8');
const page = fs.readFileSync('plantilla.html','utf8');
const section = (s,a,b) => s.slice(s.indexOf(a),s.indexOf(b,s.indexOf(a)));
const tick = () => new Promise(resolve=>setImmediate(resolve));
async function main(){
  const calls = [];
  const state = {hidden:true};
  const overlay = {hidden:false};
  const ctx = vm.createContext({AbortController,setTimeout,clearTimeout,document:{hidden:false,getElementById:()=>overlay},
    $:()=>state,token:'test',cineDraftSession:'test',saveNeeded:false,
    fetch:(_,opts)=>new Promise(resolve=>calls.push({visible:opts.headers['X-Cine-Detail'],resolve}))});
  vm.runInContext(section(page,'let localPingBusy','void checkLocalConnection();\nsetInterval'),ctx);
  const started=ctx.checkLocalConnection();
  assert.equal(calls[0].visible,'1');
  overlay.hidden=true;
  ctx.checkLocalConnection();
  ctx.checkLocalConnection();
  calls[0].resolve({status:204});
  await started;await tick();
  assert.equal(calls.length,2,'Debe enviar el último estado de visibilidad');
  assert.equal(calls[1].visible,'0');
  calls[1].resolve({status:204});
  await tick();
  const pending=[];
  const observed=[];
  const pre=vm.createContext({labGet:()=>new Promise(resolve=>pending.push(resolve)),labPrefetchLabel:value=>observed.push(value)});
  vm.runInContext(section(discover,'let labPrefetchStatusBusy','async function labSendPrefetch'),pre);
  const active=pre.labPrefetchStatus();
  pre.labPrefetchStatus();
  assert.equal(pending.length,1,'Solo se permite una consulta de progreso simultánea');
  pending[0](1);await active;
  assert.deepEqual(observed,[1]);
}
main().catch(e=>{console.error(e);process.exitCode=1;});
