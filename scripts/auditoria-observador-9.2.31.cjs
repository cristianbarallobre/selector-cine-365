'use strict';
const fs = require('node:fs');
const filename = process.argv[2];
const html = fs.readFileSync(filename, 'utf8');
if (html.split('</head>').length !== 2) throw Error('Se esperaba una única cabecera HTML');

async function prueba(token) {
  const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
  const until = async predicate => {
    for (let i=0; i<200; i++) {
      if (predicate()) return;
      await wait(25);
    }
    throw Error('estado no alcanzado');
  };
  let errores = 0;
  window.addEventListener('error', () => { errores++; });
  window.addEventListener('unhandledrejection', () => { errores++; });
  let resultado = 'FALLO';
  try {
    await until(() => document.querySelector('#libraryApp')?.hidden === false && document.querySelector('.lab-film-detail-button'));
    for (let i=0; i<150; i++) {
      document.querySelector('.lab-film-detail-button').click();
      await until(() => !document.querySelector('#labDetailOverlay').hidden && document.querySelector('#labDetailTitle').textContent === 'Auditoria');
      if (i !== 149) document.querySelector('#labDetailClose').click();
      if (i % 10 === 0) {
        document.querySelector('[data-view="statistics"]').click();
        document.querySelector('[data-view="library"]').click();
      }
    }
    if (!errores && !document.querySelector('#labDetailOverlay').hidden) resultado = '150-OK';
  } finally {
    await fetch('/api/save', {method:'POST', headers:{'X-Atlas-Token':token}, body:'AUDITORIA-FICHAS-'+resultado});
  }
}
fs.writeFileSync(filename, html.replace('</head>', '<script>(' + prueba.toString() + ')("__ATLAS_TOKEN__");</script>\n</head>'));
