// Run in a disposable WebKit or Chromium page. Only the catalogue is simulated.
async function exerciseCatalogue() {
  const movie = {id:123,title:'Película de prueba',cast:[{id:45,name:'Intérprete de prueba',character:'Personaje'}]};
  const person = {id:45,name:'Intérprete de prueba',movies:[]};
  const original = window.fetch;
  let stall=false, aborted=0;
  window.fetch = (input,opts) => {
    const path = new URL(input, location.href).pathname;
    if(path==='/api/discover/list')return Promise.resolve(new Response(JSON.stringify({results:[movie],total_pages:1,total_results:1})));
    if(path==='/api/discover/detail')return Promise.resolve(new Response(JSON.stringify(movie)));
    if(path==='/api/discover/person'){
      if(stall)return new Promise((resolve,reject)=>opts.signal.addEventListener('abort',()=>{aborted++;reject(new DOMException('Cancelada','AbortError'));},{once:true}));
      return Promise.resolve(new Response(JSON.stringify(person)));
    }
    return original(input,opts);
  };
  const id=name=>document.getElementById(name);
  async function until(f){
    for(let i=0;i<200;i++){if(f())return;await new Promise(r=>setTimeout(r,10));}
    throw Error('Estado de ficha no alcanzado: '+f.toString());
  }
  try{
    id('labDiscoverNav').click();
    await until(()=>document.querySelector('.lab-card-details'));
    for(let i=0;i<60;i++){
      document.querySelector('.lab-card-details').click();
      await until(()=>id('labDetailTitle').textContent===movie.title);
      stall=(i%2===0);
      id('labDetailCast').querySelector('button').click();
      if(!stall)await until(()=>id('labPersonName').textContent===person.name);
      id('labPersonClose').click();
      if(!id('labDetailOverlay').hidden||!id('labPersonOverlay').hidden)throw Error('La ficha sigue visible');
    }
    if(aborted!==30)throw Error('Consultas lentas canceladas: '+aborted);
    document.querySelector('[data-view="library"]').click();

    id('addFilmBtn').click();
    id('newFilmTitle').value='Auditoria cierre 9233';
    id('applyFilm').click();
    if(!await window.cinePrepareClose())throw Error('Guardado pendiente al cerrar');
    return true;
  }finally{window.fetch=original;}
}
