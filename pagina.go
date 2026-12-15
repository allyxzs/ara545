package main

// Painel de carro: hodômetro de dígitos, velocímetro com ponteiro, marcador
// de combustível e luzes de manutenção. HTML/CSS/JS inline, sem CDN.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 545 · Mobilidade — painel</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#0b0e11;color:#e8eef2;
font-family:ui-monospace,Menlo,Consolas,monospace;padding:22px}
.painel{max-width:900px;margin:0 auto;background:linear-gradient(180deg,#1c2229,#12171d);
border:2px solid #2c353f;border-radius:26px;padding:26px 30px 30px;
box-shadow:inset 0 2px 0 #39434e,0 18px 40px #0009}
h1{font-size:15px;letter-spacing:.35em;color:#f5c542;margin:0 0 4px;text-align:center}
.sub{text-align:center;color:#8fa1b0;font-size:12px;margin-bottom:20px}
.mostradores{display:flex;gap:26px;justify-content:center;align-items:flex-end;flex-wrap:wrap}
.odo{display:flex;gap:3px;justify-content:center;margin:6px 0 2px}
.digito{background:#05070a;border:1px solid #39434e;border-radius:5px;width:34px;height:48px;
font-size:32px;line-height:48px;text-align:center;color:#f2f6f9;
box-shadow:inset 0 -14px 18px #000,inset 0 10px 14px #ffffff14}
.digito.dec{color:#f5c542}
.rotulo{text-align:center;font-size:11px;letter-spacing:.25em;color:#8fa1b0}
.luzes{display:flex;gap:10px;justify-content:center;flex-wrap:wrap;margin:20px 0 4px}
.luz{border:1px solid #39434e;border-radius:20px;padding:5px 12px;font-size:12px;color:#5f7182;background:#0d1116}
.luz.alerta{color:#101418;background:#f5c542;border-color:#f5c542;font-weight:700}
.luz.vencida{color:#fff;background:#c73e1d;border-color:#c73e1d;font-weight:700}
.controles{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:16px;margin:22px 0}
label{font-size:12px;color:#8fa1b0;display:block}
label b{color:#f5c542;font-size:15px}
input[type=range]{width:100%;accent-color:#f5c542}
select{background:#0d1116;color:#e8eef2;border:1px solid #39434e;border-radius:6px;padding:6px;width:100%}
.leitura{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.caixa{background:#0d1116;border:1px solid #2c353f;border-radius:12px;padding:12px}
.caixa .v{font-size:22px;color:#f5c542}.caixa .k{font-size:11px;color:#8fa1b0;letter-spacing:.15em}
table{width:100%;border-collapse:collapse;margin-top:18px;font-size:13px}
td,th{padding:7px 8px;border-bottom:1px solid #232b33;text-align:right}
th{color:#8fa1b0;font-weight:400}td:first-child,th:first-child{text-align:left}
.nota{color:#71838f;font-size:12px;margin-top:16px;line-height:1.5}
</style></head><body>
<div class="painel">
<h1>ARA 545 · MOBILIDADE</h1>
<div class="sub">painel local — diário de exemplo, sem GPS, sem trânsito ao vivo, nada sai da máquina</div>
<div class="mostradores">
 <div>
  <svg width="300" height="190" viewBox="0 0 300 190" role="img" aria-label="Velocímetro">
   <path d="M30 165 A125 125 0 0 1 270 165" fill="none" stroke="#39434e" stroke-width="10"/>
   <path id="arco" d="M30 165 A125 125 0 0 1 270 165" fill="none" stroke="#f5c542" stroke-width="10"
     stroke-dasharray="393" stroke-dashoffset="393"/>
   <g id="marcas" fill="#8fa1b0" font-size="13" font-family="monospace" text-anchor="middle"></g>
   <line id="ponteiro" x1="150" y1="165" x2="150" y2="62" stroke="#e4572e" stroke-width="5" stroke-linecap="round"/>
   <circle cx="150" cy="165" r="12" fill="#39434e"/><circle cx="150" cy="165" r="5" fill="#f5c542"/>
  </svg>
  <div class="rotulo">VELOCIDADE MÉDIA · <span id="velTxt">36</span> km/h</div>
 </div>
 <div>
  <div class="odo" id="odo"></div>
  <div class="rotulo">HODÔMETRO · km</div>
  <div class="luzes" id="luzes"></div>
 </div>
</div>
<div class="controles">
 <label>Distância da rota <b id="dTxt">24 km</b>
  <input type="range" id="dist" min="1" max="300" value="24"></label>
 <label>Velocidade média <b id="vTxt">36 km/h</b>
  <input type="range" id="vel" min="5" max="120" value="36"></label>
 <label>Preço do litro <b id="pTxt">R$ 5,99</b>
  <input type="range" id="preco" min="3" max="9" step="0.01" value="5.99"></label>
 <label>Combustível
  <select id="comb"><option>gasolina</option><option>etanol</option><option>diesel</option></select></label>
</div>
<div class="leitura">
 <div class="caixa"><div class="k">CONSUMO MÉDIO DO DIÁRIO</div><div class="v" id="consumo">—</div></div>
 <div class="caixa"><div class="k">CUSTO DA ROTA</div><div class="v" id="custo">—</div></div>
 <div class="caixa"><div class="k">LITROS</div><div class="v" id="litros">—</div></div>
 <div class="caixa"><div class="k">TEMPO</div><div class="v" id="tempo">—</div></div>
 <div class="caixa"><div class="k">CO₂ (COMBUSTÃO)</div><div class="v" id="co2">—</div></div>
</div>
<table><thead><tr><th>Modal (premissas fixas)</th><th>Custo</th><th>Tempo</th><th>CO₂</th></tr></thead>
<tbody id="modais"></tbody></table>
<p class="nota" id="nota"></p>
</div>
<script>
const $=id=>document.getElementById(id);
const fmt=(v,c=2)=>v.toFixed(c).replace('.',',');
const din=v=>'R$ '+fmt(v);
let consumoMedio=12;
const marcas=$('marcas');
for(let v=0;v<=120;v+=20){const a=Math.PI*(1-v/120);
 const t=document.createElementNS('http://www.w3.org/2000/svg','text');
 t.setAttribute('x',150+102*Math.cos(a));t.setAttribute('y',165-102*Math.sin(a)+4);
 t.textContent=v;marcas.appendChild(t);}
function hodometro(km){
 const s=String(Math.floor(km)).padStart(6,'0');
 $('odo').innerHTML=[...s].map(d=>'<div class="digito">'+d+'</div>').join('')
  +'<div class="digito dec">'+Math.floor((km%1)*10)+'</div>';}
async function atualizar(){
 const d=+$('dist').value,v=+$('vel').value,p=+$('preco').value;
 $('dTxt').textContent=d+' km';$('vTxt').textContent=v+' km/h';
 $('pTxt').textContent=din(p);$('velTxt').textContent=v;
 const ang=-90+180*v/120;
 $('ponteiro').setAttribute('transform','rotate('+ang+' 150 165)');
 $('arco').style.strokeDashoffset=393*(1-v/120);
 const r=await fetch('/api/rota',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({distancia_km:d,consumo_km_l:consumoMedio,preco_litro:p,
   velocidade_media_kmh:v,combustivel:$('comb').value})});
 const j=await r.json();if(!r.ok)return;
 $('custo').textContent=din(j.rota.custo_combustivel);
 $('litros').textContent=fmt(j.rota.litros)+' L';
 $('tempo').textContent=Math.round(j.rota.minutos)+' min';
 $('co2').textContent=fmt(j.rota.co2_kg)+' kg';
 $('modais').innerHTML=j.modais.map(m=>'<tr><td>'+m.nome+'</td><td>'+din(m.custo)
  +'</td><td>'+Math.round(m.minutos)+' min</td><td>'+fmt(m.co2_kg)+' kg</td></tr>').join('');
}
async function iniciar(){
 const j=await (await fetch('/api/demo')).json();
 consumoMedio=j.resumo.consumo_medio_km_l;
 $('consumo').textContent=fmt(consumoMedio)+' km/L';
 hodometro(j.resumo.odometro_atual_km);
 $('luzes').innerHTML=j.manutencao.slice(0,4).map(m=>
  '<span class="luz'+(m.vencido?' vencida':m.faltam_km<1500?' alerta':'')+'">'
  +m.nome+': faltam '+Math.round(m.faltam_km).toLocaleString('pt-BR')+' km</span>').join('');
 $('nota').textContent='Diário de exemplo: '+j.resumo.km_total.toLocaleString('pt-BR')
  +' km em '+j.resumo.abastecimentos+' abastecimentos, custo médio '
  +din(j.resumo.custo_medio_por_km)+'/km. Tarifas de ônibus/metrô e fatores de CO₂ são '
  +'premissas fixas documentadas no README — confira os valores da sua cidade.';
 atualizar();
}
for(const id of ['dist','vel','preco','comb'])$(id).addEventListener('input',atualizar);
iniciar();
</script></body></html>
`
