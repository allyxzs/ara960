package main

// Bancada de protético: painel perfurado com ferramentas penduradas,
// mão mecânica articulada sobre o tampo de madeira (os dedos dobram
// conforme o gesto classificado), potenciômetros dos canais fictícios
// e manômetro de conforto. Tudo local, sem CDN nem fonte externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 960 — Bancada de Protético</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;color:#f3e2c2;font-family:Georgia,'Times New Roman',serif;
    background:#1d130b;background-image:radial-gradient(circle at 50% -10%,#3a2716 0,transparent 60%)}
  .bancada{max-width:1020px;margin:24px auto 0;border:8px solid #4a2f18;border-bottom:none;border-radius:12px 12px 0 0;
    background-color:#33200f;background-image:radial-gradient(circle,#170e06 2.2px,transparent 2.6px);
    background-size:26px 26px;box-shadow:0 20px 55px rgba(0,0,0,.6);padding:22px 28px 8px}
  .tampo{max-width:1020px;margin:0 auto 28px;height:54px;border:8px solid #4a2f18;border-top:4px solid #6b4423;
    border-radius:0 0 12px 12px;background:repeating-linear-gradient(90deg,#7a5228 0 118px,#6e4822 118px 122px);
    box-shadow:0 14px 30px rgba(0,0,0,.5)}
  .placa{text-align:center;margin-bottom:6px}
  .placa h1{margin:0;font-size:29px;letter-spacing:3px;text-transform:uppercase}
  .placa p{margin:5px 0 0;font-style:italic;color:#d8bd8f}
  .aviso{font-family:ui-monospace,Menlo,monospace;font-size:12.5px;color:#2b1d12;background:#e8cf9a;
    border:2px dashed #8a6a3f;border-radius:6px;padding:9px 13px;margin:14px 0}
  .grade{display:grid;grid-template-columns:400px 1fr;gap:22px;align-items:start}
  @media(max-width:820px){.grade{grid-template-columns:1fr}}
  .mao-caixa{background:linear-gradient(180deg,rgba(23,14,6,.55),rgba(23,14,6,.15));border:2px solid #6b4423;
    border-radius:10px;padding:8px}
  .gesto-atual{text-align:center;font-size:19px;letter-spacing:2px;text-transform:uppercase;color:#e8cf9a;margin:4px 0 8px}
  .gestos{display:flex;flex-wrap:wrap;gap:7px;justify-content:center;margin:8px 0 4px}
  .gestos button{background:#4a2f18;color:#f3e2c2;border:1px solid #b5762f;border-radius:20px;padding:6px 14px;
    font-family:Georgia,serif;font-size:14px;cursor:pointer}
  .gestos button.ativo{background:#b5762f;color:#1d130b;font-weight:bold}
  h2{letter-spacing:2px;text-transform:uppercase;font-size:15px;color:#e8cf9a;margin:20px 0 10px;
    border-bottom:1px solid #6b4423;padding-bottom:5px}
  .canal{display:grid;grid-template-columns:86px 1fr 44px;gap:10px;align-items:center;margin:9px 0;
    font-family:ui-monospace,monospace;font-size:13px}
  input[type=range]{width:100%;accent-color:#b5762f}
  .barra{height:10px;background:#170e06;border:1px solid #6b4423;border-radius:5px;overflow:hidden}
  .barra i{display:block;height:100%;background:#c98a3d}
  table{width:100%;border-collapse:collapse;font-family:ui-monospace,monospace;font-size:12.5px}
  th{color:#e8cf9a;text-align:left;border-bottom:2px solid #b5762f;padding:5px 7px}
  td{padding:5px 7px;border-bottom:1px solid #4a2f18;color:#efe0c4}
  td.erro-cel{background:rgba(190,70,50,.35);font-weight:bold}
  td.ok-cel{background:rgba(110,160,80,.28)}
  .resumo{display:flex;gap:24px;flex-wrap:wrap;font-family:ui-monospace,monospace;font-size:13.5px;margin-top:12px}
  .resumo b{color:#e8cf9a}
  .mano{display:flex;gap:16px;align-items:center}
  .mano ul{margin:0;padding-left:18px;font-size:14px;color:#e6d3ab}
  textarea{width:100%;min-height:150px;background:#170e06;color:#e6d3ab;border:1px solid #6b4423;border-radius:6px;
    font-family:ui-monospace,monospace;font-size:12px;padding:10px}
  button.acao{margin-top:10px;background:#a83c2a;color:#fff3df;border:2px solid #6e2417;border-radius:6px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:9px 22px;cursor:pointer}
  .erro{color:#ffab99;font-family:ui-monospace,monospace;font-size:13px;margin-top:8px;white-space:pre-wrap}
  footer{font-size:12.5px;color:#b99c6e;font-style:italic;text-align:center;padding:14px 0 16px}
  .ferramentas{display:flex;justify-content:space-between;padding:0 6px;opacity:.92}
</style>
</head>
<body>
<div class="bancada">
  <div class="placa">
    <h1>Bancada de Protético · ARA 960</h1>
    <p>Próteses Inteligentes — a mão mecânica aprende os gestos na calibração simulada.</p>
  </div>
  <div class="ferramentas" aria-hidden="true">
    <svg width="120" height="54" viewBox="0 0 120 54"><g stroke="#c9a45c" stroke-width="5" fill="none" stroke-linecap="round">
      <path d="M14 44 L44 14"/><circle cx="50" cy="10" r="8"/><path d="M74 46 L74 16"/><path d="M64 16 h20"/>
      <path d="M100 46 L92 22 M108 46 L104 20"/></g></svg>
    <svg width="120" height="54" viewBox="0 0 120 54"><g stroke="#c9a45c" stroke-width="5" fill="none" stroke-linecap="round">
      <path d="M16 10 v26 M8 36 h16"/><circle cx="52" cy="24" r="13"/><path d="M52 11 v-6 M52 43 v-6 M39 24 h-6 M71 24 h-6"/>
      <path d="M92 46 L104 14 M104 46 L98 18"/></g></svg>
  </div>
  <div class="aviso">⚠ SIMULAÇÃO com sinais fictícios — NÃO é dispositivo médico: não lê sensor, não controla
  prótese real, não diagnostica nem prescreve. Ajuste de verdade é com protético e equipe de saúde.
  Tudo roda só nesta máquina (127.0.0.1:9600).</div>

  <div class="grade">
    <div class="mao-caixa">
      <div class="gesto-atual" id="gestoAtual">repouso</div>
      <svg id="mao" viewBox="0 0 360 360" width="100%" role="img" aria-label="Mão mecânica articulada">
        <defs>
          <linearGradient id="metal" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0" stop-color="#8d9299"/><stop offset=".5" stop-color="#c7ccd1"/><stop offset="1" stop-color="#7c8288"/>
          </linearGradient>
          <linearGradient id="cobre" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0" stop-color="#9a5a28"/><stop offset=".5" stop-color="#d18a45"/><stop offset="1" stop-color="#8a4f22"/>
          </linearGradient>
        </defs>
        <g id="dedos"></g>
        <rect x="118" y="178" width="124" height="104" rx="26" fill="url(#metal)" stroke="#3c4046" stroke-width="3"/>
        <rect x="136" y="198" width="88" height="58" rx="12" fill="none" stroke="#5b6066" stroke-width="2"/>
        <circle cx="180" cy="227" r="17" fill="url(#cobre)" stroke="#5e3a17" stroke-width="3"/>
        <circle cx="180" cy="227" r="6" fill="#3c4046"/>
        <g fill="#3c4046"><circle cx="134" cy="194" r="4"/><circle cx="226" cy="194" r="4"/>
        <circle cx="134" cy="266" r="4"/><circle cx="226" cy="266" r="4"/></g>
        <path d="M138 282 h84 l10 52 h-104 z" fill="url(#cobre)" stroke="#5e3a17" stroke-width="3"/>
        <rect x="124" y="332" width="112" height="14" rx="6" fill="#4a2f18"/>
        <path d="M180 244 C150 300 120 318 84 330" fill="none" stroke="#2e2e2e" stroke-width="4"/>
        <path d="M196 244 C226 300 252 318 286 330" fill="none" stroke="#2e2e2e" stroke-width="4"/>
      </svg>
      <div class="gestos" id="botoesGestos"></div>
    </div>

    <div>
      <h2>Potenciômetros dos canais fictícios</h2>
      <div id="canais"></div>
      <div class="resumo" id="classificacao"></div>

      <h2>Matriz de confusão da calibração</h2>
      <div id="matriz"></div>
      <div class="resumo" id="resumo"></div>

      <h2>Manômetro de conforto do encaixe</h2>
      <div class="mano">
        <svg width="170" height="104" viewBox="0 0 170 104">
          <path d="M15 92 A72 72 0 0 1 155 92" fill="#f3e2c2" stroke="#6b4423" stroke-width="3"/>
          <path d="M15 92 A72 72 0 0 1 49 32" fill="none" stroke="#b0402e" stroke-width="9"/>
          <path d="M121 32 A72 72 0 0 1 155 92" fill="none" stroke="#5f8f4e" stroke-width="9"/>
          <g id="agulha"><line x1="85" y1="92" x2="85" y2="34" stroke="#2b1d12" stroke-width="4"/></g>
          <circle cx="85" cy="92" r="8" fill="#2b1d12"/>
          <text x="85" y="80" text-anchor="middle" font-family="monospace" font-size="13" fill="#2b1d12" id="indiceTxt">–</text>
        </svg>
        <ul id="confortoLista"></ul>
      </div>
    </div>
  </div>

  <h2>Calibrar outra bancada fictícia</h2>
  <p style="color:#d8bd8f;font-size:14.5px">Edite o JSON (gestos com amostras de calibração, amostras de teste
  e o encaixe simulado) e aperte o botão da prensa:</p>
  <textarea id="entrada" spellcheck="false"></textarea>
  <button class="acao" id="calibrar">Apertar a prensa</button>
  <div class="erro" id="erro"></div>
  <footer>Mão, sinais e conforto são simulação de bancada · quem ajusta prótese de verdade é o protético</footer>
</div>
<div class="tampo"></div>
<script>
// Poses da mão: ângulos [base, meio, ponta] por dedo (índice, médio, anelar, mínimo) + polegar.
const POSES={
  repouso:{dedos:[[6,10,8],[6,10,8],[8,12,8],[10,14,10]],polegar:[18,10]},
  pinca:{dedos:[[38,52,30],[52,68,44],[58,74,48],[62,78,50]],polegar:[-38,34]},
  gancho:{dedos:[[58,72,46],[58,74,46],[60,76,48],[62,78,50]],polegar:[24,18]},
  apontar:{dedos:[[0,2,0],[62,80,52],[66,84,54],[70,86,56]],polegar:[30,26]},
  aberta:{dedos:[[-9,0,0],[-3,0,0],[4,0,0],[11,2,0]],polegar:[-30,4]}
};
const BASES=[140,172,204,232], LARGURAS=[21,22,20,17], COMPR=[44,36,27];
const NS='http://www.w3.org/2000/svg';
function el(nome,attrs,pai){const e=document.createElementNS(NS,nome);
  for(const k in attrs)e.setAttribute(k,attrs[k]); if(pai)pai.appendChild(e); return e;}
const grupos=[];
(function montarMao(){
  const raiz=document.getElementById('dedos');
  for(let f=0;f<4;f++){
    let pai=raiz, segs=[];
    for(let s=0;s<3;s++){
      const g=el('g',{},pai);
      const w=LARGURAS[f]-s*2.5, len=COMPR[s]-(f===3?7:0);
      el('rect',{x:-w/2,y:-len,width:w,height:len,rx:w/2.6,
        fill:s===1?'url(#cobre)':'url(#metal)',stroke:'#3c4046','stroke-width':2.4},g);
      el('circle',{cx:0,cy:0,r:w/3.4,fill:'#3c4046'},g);
      segs.push({g,len});
      const prox=el('g',{transform:'translate(0 '+(-len)+')'},g);
      pai=prox;
    }
    grupos.push(segs);
  }
  // polegar: dois segmentos saindo da lateral esquerda da palma
  let pai=raiz, segs=[];
  [40,32].forEach(function(len,s){
    const g=el('g',{},pai), w=22-s*3;
    el('rect',{x:-w/2,y:-len,width:w,height:len,rx:w/2.6,
      fill:s===0?'url(#cobre)':'url(#metal)',stroke:'#3c4046','stroke-width':2.4},g);
    el('circle',{cx:0,cy:0,r:w/3.4,fill:'#3c4046'},g);
    segs.push({g,len});
    pai=el('g',{transform:'translate(0 '+(-len)+')'},g);
  });
  grupos.push(segs);
})();
let poseAtual=JSON.parse(JSON.stringify(POSES.repouso)), anim=null;
function aplicarPose(p){
  for(let f=0;f<4;f++)for(let s=0;s<3;s++){
    const t=s===0?'translate('+BASES[f]+' 186) rotate('+p.dedos[f][s]+')':'rotate('+p.dedos[f][s]+')';
    grupos[f][s].g.setAttribute('transform',t);
  }
  grupos[4][0].g.setAttribute('transform','translate(122 252) rotate('+(p.polegar[0]-38)+')');
  grupos[4][1].g.setAttribute('transform','rotate('+p.polegar[1]+')');
}
function moverPara(nome){
  const alvo=POSES[nome]||POSES.repouso, inicio=JSON.parse(JSON.stringify(poseAtual));
  const t0=performance.now();
  if(anim)cancelAnimationFrame(anim);
  function passo(t){
    const k=Math.min(1,(t-t0)/650), e=k<.5?2*k*k:1-Math.pow(-2*k+2,2)/2;
    const p={dedos:inicio.dedos.map((d,f)=>d.map((a,s)=>a+(alvo.dedos[f][s]-a)*e)),
             polegar:inicio.polegar.map((a,s)=>a+(alvo.polegar[s]-a)*e)};
    aplicarPose(p);
    if(k<1)anim=requestAnimationFrame(passo); else poseAtual=JSON.parse(JSON.stringify(alvo));
  }
  anim=requestAnimationFrame(passo);
}
aplicarPose(poseAtual);

let centroides=[], rotulos={};
const canaisEl=document.getElementById('canais');
for(let c=0;c<4;c++){
  const div=document.createElement('div'); div.className='canal';
  div.innerHTML='<span>canal '+(c+1)+'</span><input type="range" min="0" max="100" value="10" id="canal'+c+'">'+
    '<span id="valor'+c+'">0.10</span>';
  canaisEl.appendChild(div);
}
function sinalAtual(){return [0,1,2,3].map(c=>document.getElementById('canal'+c).value/100);}
function classificar(){
  const s=sinalAtual();
  s.forEach((v,c)=>document.getElementById('valor'+c).textContent=v.toFixed(2));
  if(!centroides.length)return;
  const dist=centroides.map(ct=>({gesto:ct.gesto,
    d:Math.sqrt(ct.centroide.reduce((acc,v,i)=>acc+(v-s[i])*(v-s[i]),0))}))
    .sort((a,b)=>a.d-b.d);
  const conf=dist[1].d/(dist[0].d+dist[1].d)*100;
  document.getElementById('gestoAtual').textContent=rotulos[dist[0].gesto]||dist[0].gesto;
  document.getElementById('classificacao').innerHTML=
    '<span>Previsto <b>'+dist[0].gesto+'</b></span><span>distância <b>'+dist[0].d.toFixed(3)+
    '</b></span><span>confiança <b>'+conf.toFixed(1)+'%</b></span><span>segundo <b>'+dist[1].gesto+'</b></span>';
  document.querySelectorAll('#botoesGestos button').forEach(b=>
    b.classList.toggle('ativo',b.dataset.gesto===dist[0].gesto));
  moverPara(dist[0].gesto);
}
[0,1,2,3].forEach(c=>document.getElementById('canal'+c).addEventListener('input',classificar));

function desenhar(r){
  centroides=r.centroides; rotulos={};
  r.centroides.forEach(ct=>rotulos[ct.gesto]=ct.rotulo);
  const botoes=document.getElementById('botoesGestos'); botoes.innerHTML='';
  r.centroides.forEach(ct=>{
    const b=document.createElement('button'); b.textContent=ct.rotulo; b.dataset.gesto=ct.gesto;
    b.onclick=()=>{ct.centroide.forEach((v,c)=>document.getElementById('canal'+c).value=Math.round(v*100));classificar();};
    botoes.appendChild(b);
  });
  const gestos=r.centroides.map(ct=>ct.gesto);
  let html='<table><tr><th>esperado \\ previsto</th>'+gestos.map(g=>'<th>'+g+'</th>').join('')+'<th>acertos</th></tr>';
  r.matriz_confusao.forEach(l=>{
    html+='<tr><td>'+l.esperado+'</td>'+gestos.map(g=>{
      const v=l.previstos[g]||0;
      const cls=v===0?'':(g===l.esperado?'ok-cel':'erro-cel');
      return '<td class="'+cls+'">'+v+'</td>';}).join('')+
      '<td>'+l.acertos+'/'+l.total+'</td></tr>';
  });
  document.getElementById('matriz').innerHTML=html+'</table>';
  document.getElementById('resumo').innerHTML=
    '<span>Acurácia <b>'+r.acuracia_pct.toFixed(1)+'%</b> ('+r.acertos+'/'+r.total_teste+
    ')</span><span>Gestos <b>'+r.centroides.length+'</b></span><span>Canais fictícios <b>'+r.canais+'</b></span>';
  const ang=-90+r.conforto_encaixe.indice_0_100*1.8;
  document.getElementById('agulha').setAttribute('transform','rotate('+ang+' 85 92)');
  document.getElementById('indiceTxt').textContent=r.conforto_encaixe.indice_0_100.toFixed(1);
  document.getElementById('confortoLista').innerHTML=
    '<li><b>'+r.conforto_encaixe.faixa+'</b></li>'+
    '<li>pressão média '+r.conforto_encaixe.pressao_media_kpa.toFixed(1)+' kPa · pico '+
      r.conforto_encaixe.pressao_pico_kpa.toFixed(1)+' kPa</li>'+
    r.conforto_encaixe.penalidades.map(p=>'<li>'+p+'</li>').join('')+
    r.recomendacoes_simuladas.map(p=>'<li>'+p+'</li>').join('');
  classificar();
}
const exemplo={gestos:[
 {nome:'repouso',rotulo:'Repouso',amostras_calibracao:[[0.13,0.10,0.10,0.13],[0.06,0.15,0.07,0.10],[0.11,0.16,0.12,0.08]]},
 {nome:'pinca',rotulo:'Pinça',amostras_calibracao:[[0.85,0.72,0.29,0.24],[0.78,0.77,0.26,0.21],[0.83,0.78,0.31,0.19]]},
 {nome:'gancho',rotulo:'Gancho',amostras_calibracao:[[0.81,0.78,0.73,0.68],[0.74,0.83,0.70,0.65],[0.79,0.84,0.75,0.63]]},
 {nome:'apontar',rotulo:'Apontar',amostras_calibracao:[[0.33,0.83,0.26,0.23],[0.26,0.88,0.23,0.20],[0.31,0.89,0.28,0.17]]},
 {nome:'aberta',rotulo:'Mão aberta',amostras_calibracao:[[0.48,0.38,0.86,0.90],[0.41,0.43,0.83,0.87],[0.46,0.44,0.88,0.85]]}],
 amostras_teste:[
  {esperado:'repouso',sinal:[0.15,0.09,0.11,0.09]},{esperado:'pinca',sinal:[0.87,0.71,0.30,0.20]},
  {esperado:'gancho',sinal:[0.83,0.77,0.74,0.64]},{esperado:'apontar',sinal:[0.70,0.80,0.30,0.24]},
  {esperado:'aberta',sinal:[0.50,0.37,0.87,0.86]}],
 encaixe:{pressoes_kpa:[32,38,41,29,82,35],temperatura_c:37.0,umidade_pct:76,horas_uso:11.5,folga_mm:3.6}};
document.getElementById('entrada').value=JSON.stringify(exemplo,null,1);
document.getElementById('calibrar').onclick=async()=>{
  const erro=document.getElementById('erro'); erro.textContent='';
  let corpo;
  try{corpo=JSON.parse(document.getElementById('entrada').value);}
  catch(e){erro.textContent='JSON inválido: '+e.message;return;}
  const r=await fetch('/api/calibrar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  const dados=await r.json();
  if(!r.ok){erro.textContent='A bancada recusou: '+(dados.erro||r.status);return;}
  desenhar(dados);
};
fetch('/api/demo').then(r=>r.json()).then(desenhar);
</script>
</body>
</html>
`
