package main

// Cabine de rádio: microfone com pop filter, relógio de estúdio,
// placa NO AR acesa e cartucheiras com os blocos da pauta.
// HTML/CSS/JS inline, sem CDN, sem fonte externa.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 808 — Podcasts · cabine</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#14100c;color:#f3e5c8;font-family:Georgia,serif;
background-image:repeating-linear-gradient(90deg,#191309 0 46px,#14100c 46px 92px)}
.cabine{max-width:1020px;margin:0 auto;padding:22px 18px 40px}
.placa{display:flex;justify-content:space-between;align-items:center;gap:16px;flex-wrap:wrap}
h1{margin:0;font-size:30px;letter-spacing:.02em}h1 small{display:block;font-size:14px;color:#d8c9a8;font-style:italic;font-weight:normal;margin-top:4px}
.noar{background:#2a0d08;border:3px solid #571f12;border-radius:10px;padding:10px 26px;font-family:Arial,sans-serif;
font-weight:900;letter-spacing:.35em;font-size:26px;color:#ff4b2e;text-shadow:0 0 14px #ff4b2e,0 0 34px #c22;transition:.3s}
.noar.apagada{color:#5c2a1e;text-shadow:none}
.mesa{display:grid;grid-template-columns:300px 1fr;gap:20px;margin-top:20px}
@media(max-width:760px){.mesa{grid-template-columns:1fr}}
.painel{background:linear-gradient(160deg,#2b2118,#1e1710);border:2px solid #4a3823;border-radius:14px;padding:16px;box-shadow:inset 0 1px 0 #5c4630,0 10px 24px rgba(0,0,0,.5)}
.relogio{width:150px;height:150px;margin:2px auto;border-radius:50%;background:#f6eed8;border:8px solid #3a2c1c;position:relative}
.relogio .ponteiro{position:absolute;left:50%;bottom:50%;transform-origin:bottom center;background:#2b2118;border-radius:3px}
#ph{width:6px;height:38px;margin-left:-3px}#pm{width:4px;height:56px;margin-left:-2px}
#ps{width:2px;height:62px;margin-left:-1px;background:#e4572e}
.relogio .eixo{position:absolute;left:50%;top:50%;width:12px;height:12px;margin:-6px;border-radius:50%;background:#e4572e}
.legenda{text-align:center;color:#d8c9a8;font-style:italic;font-size:13px}
.vu{background:#f6eed8;border-radius:8px;padding:10px 12px;color:#2b2118;font-family:monospace}
.vu .barra{height:16px;background:linear-gradient(90deg,#5bc0a7 55%,#f2c14e 78%,#e4572e);border-radius:4px;position:relative;overflow:hidden}
.vu .mascara{position:absolute;right:0;top:0;bottom:0;background:#d9cdb2;width:38%}
button{cursor:pointer;background:#e4572e;color:#fff;border:0;border-radius:8px;padding:9px 16px;font-family:Arial,sans-serif;font-weight:bold}
button.sec{background:#3a2c1c;color:#f3e5c8;border:1px solid #6b543a}
.cartuchos{display:grid;gap:10px}
.cartucho{display:flex;align-items:center;gap:12px;background:linear-gradient(90deg,#f6eed8,#e9dcc0);color:#2b2118;
border-radius:6px;padding:10px 14px;border-left:14px solid #e4572e;box-shadow:0 3px 8px rgba(0,0,0,.45);cursor:pointer;text-align:left;width:100%}
.cartucho .tempo{font-family:monospace;font-weight:bold}
.cartucho .tipo{margin-left:auto;font-family:monospace;font-size:12px;color:#7a6748;text-transform:uppercase}
.cartucho.tocando{outline:3px solid #ffb84d}
form{display:grid;grid-template-columns:1fr 130px 110px auto;gap:8px;margin-top:14px}
@media(max-width:760px){form{grid-template-columns:1fr 1fr}}
input,select{background:#17120e;color:#f3e5c8;border:1px solid #6b543a;border-radius:8px;padding:9px;font-family:Georgia,serif}
pre{background:#0d0a07;border:1px solid #4a3823;border-radius:10px;padding:14px;overflow:auto;font-size:13px;line-height:1.5;white-space:pre-wrap}
.acoes{display:flex;gap:10px;flex-wrap:wrap;margin-top:14px}
.total{font-family:monospace;font-size:15px;color:#ffb84d}
</style></head><body><div class="cabine">
<div class="placa"><h1>ARA 808 · Podcasts<small>pauta, gravação, edição e publicação de episódios — tudo nesta máquina</small></h1>
<div class="noar" id="noar">NO AR</div></div>
<div class="mesa">
<div class="painel">
<svg viewBox="0 0 260 210" width="100%" aria-label="Microfone de estúdio com pop filter">
<defs><linearGradient id="metal" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#8d99a6"/><stop offset=".5" stop-color="#e8eef4"/><stop offset="1" stop-color="#7c8794"/></linearGradient></defs>
<line x1="70" y1="200" x2="130" y2="120" stroke="#3a2c1c" stroke-width="9" stroke-linecap="round"/>
<ellipse cx="62" cy="202" rx="42" ry="8" fill="#3a2c1c"/>
<circle cx="96" cy="86" r="44" fill="rgba(20,16,12,.55)" stroke="#222" stroke-width="5"/>
<circle cx="96" cy="86" r="36" fill="none" stroke="#555" stroke-width="1" stroke-dasharray="3 4"/>
<rect x="150" y="34" width="52" height="104" rx="26" fill="url(#metal)" stroke="#4c565f" stroke-width="2"/>
<path d="M150 58h52M150 74h52M150 90h52M150 106h52" stroke="#5b6670" stroke-width="3"/>
<rect x="168" y="138" width="16" height="34" fill="#3a2c1c"/><path d="M176 172q30 26 8 34" fill="none" stroke="#222" stroke-width="4"/>
<circle cx="176" cy="48" r="5" fill="#e4572e"/></svg>
<div class="relogio"><div class="ponteiro" id="ph"></div><div class="ponteiro" id="pm"></div><div class="ponteiro" id="ps"></div><div class="eixo"></div></div>
<p class="legenda">relógio de estúdio — pauta boa é pauta com tempo</p>
<div class="vu">VU <span id="vudb">-9,03 dBFS</span><div class="barra"><div class="mascara" id="vumasc"></div></div>
<small>RMS do WAV de teste da demo</small></div>
<div class="acoes"><button class="sec" id="btnoar">apagar placa</button></div>
</div>
<div class="painel">
<h2 style="margin-top:0" id="titulo">cartucheiras da pauta</h2>
<p class="total" id="total"></p>
<div class="cartuchos" id="cartuchos"></div>
<form id="novo"><input id="ntitulo" placeholder="novo bloco (ex.: Quadro do ouvinte)" required>
<select id="ntipo"><option>quadro</option><option>entrevista</option><option>vinheta</option><option>recados</option><option>abertura</option><option>fechamento</option></select>
<input id="nseg" type="number" min="5" step="5" value="180" aria-label="duração em segundos">
<button>encaixar cartucho</button></form>
<div class="acoes">
<button class="sec" data-saida="capitulos">capítulos JSON</button>
<button class="sec" data-saida="marcas">marcas da descrição</button>
<button class="sec" data-saida="notas">show notes</button>
<button class="sec" data-saida="feed">feed RSS</button>
</div>
<pre id="saida">Clique num cartucho para marcar o bloco no ar, adicione blocos à pauta ou peça uma saída acima.</pre>
</div></div></div>
<script>
let blocos=[],episodio=null;
const fmt=s=>{const h=Math.floor(s/3600),m=Math.floor(s%3600/60),x=s%60;
 return (h?h+":"+String(m).padStart(2,"0"):String(m).padStart(2,"0"))+":"+String(x).padStart(2,"0")};
const cores=["#e4572e","#f2a03d","#2e86ab","#5bc0a7","#8e5ea2","#c94f7c"];
function desenhar(){let acum=0;const caixa=document.getElementById("cartuchos");caixa.innerHTML="";
 blocos.forEach((b,i)=>{const el=document.createElement("button");el.className="cartucho";
  el.style.borderLeftColor=cores[i%cores.length];
  el.innerHTML="<span class=tempo>"+fmt(acum)+"</span><span>"+b.titulo+"</span><span class=tipo>"+b.tipo+" · "+fmt(b.duracao_seg)+"</span>";
  el.onclick=()=>{document.querySelectorAll(".cartucho").forEach(c=>c.classList.remove("tocando"));el.classList.add("tocando");
   document.getElementById("saida").textContent="No ar: "+b.titulo+" ("+b.tipo+", "+fmt(b.duracao_seg)+")\n"+(b.notas||"");};
  caixa.appendChild(el);acum+=b.duracao_seg;});
 document.getElementById("total").textContent="duração total "+fmt(acum)+" · "+blocos.length+" blocos";}
async function carregar(){const r=await fetch("/api/demo");const d=await r.json();
 episodio=d.episodio;blocos=episodio.blocos;
 document.getElementById("titulo").textContent=episodio.programa+" "+episodio.numero+" — "+episodio.titulo;
 desenhar();}
document.getElementById("novo").addEventListener("submit",async ev=>{ev.preventDefault();
 blocos.push({titulo:document.getElementById("ntitulo").value,tipo:document.getElementById("ntipo").value,
  duracao_seg:+document.getElementById("nseg").value});desenhar();
 const r=await fetch("/api/pauta",{method:"POST",headers:{"Content-Type":"application/json"},
  body:JSON.stringify({...episodio,blocos})});
 const d=await r.json();
 document.getElementById("saida").textContent=r.ok?d.marcas:("erro: "+d.erro);});
document.querySelectorAll("[data-saida]").forEach(bt=>bt.onclick=async()=>{
 const tipo=bt.dataset.saida;
 if(tipo==="feed"){document.getElementById("saida").textContent=await (await fetch("/api/feed")).text();return;}
 const r=await fetch("/api/pauta",{method:"POST",headers:{"Content-Type":"application/json"},
  body:JSON.stringify({...episodio,blocos})});const d=await r.json();
 document.getElementById("saida").textContent=tipo==="capitulos"?JSON.stringify(d.capitulos,null,2)
  :tipo==="marcas"?d.marcas:d.show_notes;});
document.getElementById("btnoar").onclick=ev=>{const p=document.getElementById("noar");
 p.classList.toggle("apagada");ev.target.textContent=p.classList.contains("apagada")?"acender placa":"apagar placa";};
setInterval(()=>{const a=new Date();
 document.getElementById("ps").style.transform="rotate("+(a.getSeconds()*6)+"deg)";
 document.getElementById("pm").style.transform="rotate("+((a.getMinutes()+a.getSeconds()/60)*6)+"deg)";
 document.getElementById("ph").style.transform="rotate("+(((a.getHours()%12)+a.getMinutes()/60)*30)+"deg)";
 const nivel=55+38*Math.abs(Math.sin(Date.now()/420));
 document.getElementById("vumasc").style.width=(100-nivel)+"%";},120);
carregar();
</script></body></html>
`
