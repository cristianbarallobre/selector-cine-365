'use strict';
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const source = fs.readFileSync(path.join(__dirname, '../lab_discover_windows.html'), 'utf8');
const read = (start,end) => source.slice(source.indexOf(start),source.indexOf(end,source.indexOf(start)));
async function main(){
  const pending = [], opened = [];
  const ctx = vm.createContext({AbortController, knownTMDB: f=>f.id, labShowDetail: id=>opened.push(id),
    labGet: (url,signal)=>new Promise(resolve=>pending.push({resolve,signal}))});
  vm.runInContext('let labResolveFetch;'+read('async function labOpenFilmDetails(', '// Arrastre de escritorio'),ctx);
  const old = ctx.labOpenFilmDetails({title:'Primera'});
  await ctx.labOpenFilmDetails({title:'Segunda',id:2});
  assert.equal(pending[0].signal.aborted,true);
  pending[0].resolve({id:1});
  await old;
  assert.deepEqual(opened,[2]);
  let deadline;
  const timed = vm.createContext({AbortController,token:'test',setTimeout:(fn,ms)=>{assert.equal(ms,30000);deadline=fn;},clearTimeout:()=>{},
    fetch:async (_,options)=>({ok:true,text:()=>new Promise((_,reject)=>options.signal.addEventListener('abort',()=>reject(Error('aborted')),{once:true}))})});
  vm.runInContext(read('async function labGet(', 'function labStatus('),timed);
  const stalled = timed.labGet('/test');
  await new Promise(resolve=>setImmediate(resolve));
  deadline();
  await assert.rejects(stalled,/tardó demasiado/);
}
const guard = setTimeout(()=>{throw Error('Prueba bloqueada')},5000);
main().then(()=>clearTimeout(guard)).catch(e=>{clearTimeout(guard);console.error(e);process.exitCode=1;});
