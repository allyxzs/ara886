package main

// Página-objeto: a treliça frontal de um palco visto da plateia —
// refletores pendurados na treliça, feixes cônicos até o piso de
// tábuas, mesa de cues embaixo. Sem CDN, tudo inline.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 886 — Iluminação Cênica</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#0b0b0f;color:#e8e4da;font-family:Georgia,serif}
header{padding:14px 22px 4px;display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:8px}
h1{margin:0;font-size:26px;letter-spacing:.5px}h1 small{color:#ffb454;font-size:14px}
.sub{color:#9aa3ad;font-style:italic}
#palco{position:relative;margin:10px 18px 0;height:52vh;min-height:340px;background:radial-gradient(ellipse at 50% 115%,#241a10 0,#0b0b0f 62%);border:1px solid #33291c;overflow:hidden}
#trelica{position:absolute;left:3%;right:3%;top:26px;height:34px;
 background:repeating-linear-gradient(55deg,transparent 0 14px,#6b747e 14px 16px,transparent 16px 30px),
 repeating-linear-gradient(-55deg,transparent 0 14px,#565e68 14px 16px,transparent 16px 30px);
 border-top:4px solid #9aa3ad;border-bottom:4px solid #9aa3ad}
#piso{position:absolute;left:0;right:0;bottom:0;height:17%;
 background:repeating-linear-gradient(90deg,#3a2a18 0 86px,#2b1f11 86px 88px);border-top:3px solid #8a6d4a;transform:perspective(300px) rotateX(38deg);transform-origin:bottom}
.feixe{position:absolute;top:60px;transform-origin:top center;clip-path:polygon(46% 0,54% 0,100% 100%,0 100%);mix-blend-mode:screen;transition:opacity .6s}
.lamp{position:absolute;top:44px;width:34px;height:26px;margin-left:-17px;background:#1c1c22;border:2px solid #9aa3ad;border-radius:4px 4px 9px 9px;text-align:center;font:11px monospace;color:#e8e4da;padding-top:4px;z-index:3}
.lamp i{display:block;width:14px;height:8px;margin:1px auto 0;border-radius:50%}
#mesa{margin:14px 18px 22px;background:#17171e;border:1px solid #333;border-radius:8px;padding:14px 16px}
button{background:#26262f;color:#e8e4da;border:1px solid #ffb454;border-radius:6px;padding:8px 14px;font-family:monospace;cursor:pointer;margin:0 6px 8px 0}
button.ativo{background:#ffb454;color:#171207;font-weight:bold}
#leitura{font-family:monospace;color:#ffd9a0;margin:6px 0}
pre{background:#0e0e13;border:1px solid #2a2a33;padding:10px;overflow:auto;font-size:12.5px}
details{margin-top:10px}summary{cursor:pointer;color:#ffb454}
textarea{width:100%;height:150px;background:#0e0e13;color:#cfd6de;border:1px solid #333;font-family:monospace}
footer{padding:0 22px 20px;color:#77808a;font-size:13px}
</style></head><body>
<header><h1>ARA 886 <small>ILUMINAÇÃO CÊNICA</small></h1>
<span class="sub">a treliça acende, o plot não sai da sala — 127.0.0.1:8860</span></header>
<div id="palco"><div id="trelica"></div><div id="feixes"></div><div id="piso"></div></div>
<section id="mesa">
<div id="cues"></div>
<div id="leitura">carregando a mesa de luz…</div>
<pre id="cuelist"></pre>
<details><summary>Plot de luz (planta SVG) e projeto JSON</summary>
<div id="plot"></div>
<textarea id="json" spellcheck="false"></textarea>
<button id="replot">Recalcular plot e consumo</button>
<span id="erro" style="color:#ff8a8a"></span></details>
</section>
<footer>Estimativa elétrica = potência × dimmer; confira disjuntor e cabeamento com um eletricista antes do show. Nada sai desta máquina.</footer>
<script>
let projeto=null;
function desenhar(niveis){
  const palco=document.getElementById('palco'),fx=document.getElementById('feixes');
  fx.innerHTML='';palco.querySelectorAll('.lamp').forEach(e=>e.remove());
  const W=projeto.palco.largura_m,H=palco.clientHeight;
  projeto.refletores.forEach(r=>{
    const x=3+94*(r.x_m/W), nivel=niveis? (niveis[r.nome]||0) : r.dimmer;
    const f=document.createElement('div');f.className='feixe';
    const larg=60+r.angulo_graus*3.4;
    f.style.left='calc('+x+'% - '+(larg/2)+'px)';f.style.width=larg+'px';f.style.height=(H-110)+'px';
    f.style.background='linear-gradient('+r.cor+'cc,'+r.cor+'00)';f.style.opacity=nivel;
    fx.appendChild(f);
    const l=document.createElement('div');l.className='lamp';l.style.left=x+'%';
    l.innerHTML=r.nome+'<i style="background:'+r.cor+';opacity:'+(0.15+0.85*nivel)+'"></i>';
    palco.appendChild(l);
  });
}
function leitura(cue){
  const w=projeto.refletores.reduce((s,r)=>s+r.potencia_w*(cue?(cue.niveis[r.nome]||0):r.dimmer),0);
  document.getElementById('leitura').textContent=
    (cue?('Q'+cue.numero+' '+cue.nome+' · fade '+cue.fade_s+'s · '):'nível padrão · ')+
    Math.round(w)+' W · '+(w/220).toFixed(1)+' A a 220 V';
}
async function carregar(){
  const d=await (await fetch('/api/demo')).json();
  projeto=d.projeto;
  document.getElementById('cuelist').textContent=d.cue_list;
  document.getElementById('plot').innerHTML=d.plot_svg;
  document.getElementById('json').value=JSON.stringify(projeto,null,2);
  const cx=document.getElementById('cues');
  projeto.cues.forEach(c=>{
    const b=document.createElement('button');b.textContent='Q'+c.numero+' '+c.nome;
    b.onclick=()=>{cx.querySelectorAll('button').forEach(x=>x.classList.remove('ativo'));
      b.classList.add('ativo');desenhar(c.niveis);leitura(c);};
    cx.appendChild(b);
  });
  desenhar(null);leitura(null);
}
document.getElementById('replot').onclick=async()=>{
  const erro=document.getElementById('erro');erro.textContent='';
  let p;try{p=JSON.parse(document.getElementById('json').value);}catch(e){erro.textContent='JSON inválido';return;}
  const resp=await fetch('/api/plot',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(p)});
  const d=await resp.json();
  if(!resp.ok){erro.textContent=d.erro||'erro';return;}
  projeto=p;document.getElementById('plot').innerHTML=d.plot_svg;
  document.getElementById('cuelist').textContent=d.cue_list;desenhar(null);leitura(null);
};
carregar();
</script></body></html>`
