package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1228 — Industrial Production Assistant</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#064e4a,transparent),radial-gradient(820px 520px at 112% 112%,#042f2e,transparent),#021615;color:#e6fff9}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(94,234,212,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#b8f1e6;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2dd4bf,#14b8a6);color:#022c29}
h1{font-size:clamp(29px,5vw,50px);margin:18px 0 4px}.sub{color:#93c9be;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(94,234,212,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38);margin-top:18px}
.beltwrap{overflow-x:auto;padding:14px 4px 6px}
.belt{position:relative;min-width:640px;height:128px;border-radius:22px;background:repeating-linear-gradient(90deg,#0b2f2c 0 46px,#0e3a36 46px 92px);border:1px solid rgba(94,234,212,.35);overflow:hidden}
.belt:before,.belt:after{content:"";position:absolute;left:0;right:0;height:8px;background:linear-gradient(90deg,#2dd4bf,#14b8a6,#2dd4bf)}
.belt:before{top:0}.belt:after{bottom:0}
.box{position:absolute;top:44px;width:42px;height:42px;border-radius:9px;background:linear-gradient(145deg,#5eead4,#0d9488);box-shadow:0 0 18px rgba(45,212,191,.55);animation:ride 9s linear infinite}
.box:nth-child(2){animation-delay:-3s}.box:nth-child(3){animation-delay:-6s}
@keyframes ride{from{left:-60px}to{left:calc(100% + 20px)}}
.stations{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}
.station{flex:1 1 140px;text-align:center;padding:12px 8px;border-radius:16px;background:rgba(255,255,255,.06);border:1px solid rgba(94,234,212,.25);transition:.25s}
.station.hot{border-color:#2dd4bf;background:rgba(45,212,191,.18);box-shadow:0 0 22px rgba(45,212,191,.35)}
.station b{display:block;font-size:15px}.station span{color:#93c9be;font-size:13px}
.grid{display:grid;grid-template-columns:1.25fr 1fr;gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.qitem{display:flex;flex-wrap:wrap;gap:8px 14px;align-items:center;justify-content:space-between;width:100%;text-align:left;color:inherit;font:inherit;cursor:pointer;padding:14px 16px;border-radius:18px;background:rgba(255,255,255,.05);border:1px solid rgba(255,255,255,.1);border-left:6px solid #64748b;margin-top:10px}
.qitem.automate_now{border-left-color:#2dd4bf}.qitem.pilot{border-left-color:#facc15}
.qitem.sel{outline:2px solid #2dd4bf}
.qitem .bar{flex:1 1 160px;height:10px;border-radius:99px;background:rgba(255,255,255,.12);overflow:hidden}
.qitem .bar i{display:block;height:100%;background:linear-gradient(90deg,#14b8a6,#5eead4)}
.tag{font-size:12px;font-weight:800;letter-spacing:.06em;text-transform:uppercase;padding:5px 10px;border-radius:999px;background:rgba(45,212,191,.16);color:#5eead4}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(94,234,212,.2);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block}.kpi span{color:#93c9be;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.big{font-size:clamp(44px,7vw,72px);font-weight:800;line-height:1;color:#5eead4}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(94,234,212,.3);background:#02100f;color:#e6fff9;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#2dd4bf,#14b8a6);color:#022c29;cursor:pointer;margin-top:12px}
.note{color:#93c9be;font-size:14px;line-height:1.55;margin-top:14px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1228</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="belt"></h2>
<div class="beltwrap"><div class="belt"><div class="box"></div><div class="box"></div><div class="box"></div></div></div>
<div class="stations" id="stations"></div>
<p class="note" data-i18n="belthint"></p><p class="note" id="detail"></p></section>
<div class="grid">
<section class="card"><h2 data-i18n="queue"></h2><div id="queue"></div></section>
<section class="card"><h2 data-i18n="indicators"></h2>
<div class="big"><span id="k-saved">–</span><span style="font-size:24px"> min</span></div>
<p class="note"><span data-i18n="saved"></span> · <span id="k-hours">–</span> h · <span id="k-pct">–</span>% <span data-i18n="savingspct"></span></p>
<div class="kpis">
<div class="kpi"><span data-i18n="automate"></span><b id="k-now">–</b></div>
<div class="kpi"><span data-i18n="runs"></span><b id="k-runs">–</b></div>
<div class="kpi"><span data-i18n="conflicts"></span><b id="k-conf">–</b></div>
</div></section>
</div>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="simulate"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Industrial Production Assistant",subtitle:"Plan the automation of repetitive production tasks: triggers, an automation queue ranked by minutes saved, setup payback and a deterministic shift simulation — private and offline.",belt:"Production line",belthint:"Stations on the line. Select a task in the queue to light up its station.",queue:"Automation queue (biggest saving first)",indicators:"Estimated saving per shift",saved:"minutes saved",savingspct:"of manual time",automate:"Automate now",runs:"Runs per shift",conflicts:"Station conflicts",try:"Simulate your tasks",tryhint:"Paste JSON like the example ({\"shift_minutes\":480,\"tasks\":[...]}) with trigger schedule, sensor, batch or manual, and simulate locally.",simulate:"Simulate",limits:"Honest limits: this agent only plans and simulates with the numbers you provide. It does not control machines, robots or PLCs, runs no external commands, and estimates are only as good as your timings — validate on the floor with qualified staff and safety review before automating anything.",automate_now:"automate now",pilot:"pilot",keep_manual:"keep manual",payback:"payback",shifts:"shifts",saveddetail:"saves",ok:"Simulation updated.",err:"Invalid JSON or tasks."},
pt:{title:"Assistente de Produção Industrial",subtitle:"Planeje a automação de tarefas repetitivas de produção: gatilhos, fila de automação ordenada pelos minutos economizados, retorno do setup e simulação determinística do turno — privado e offline.",belt:"Linha de produção",belthint:"Estações da linha. Selecione uma tarefa na fila para acender a estação dela.",queue:"Fila de automação (maior economia primeiro)",indicators:"Economia estimada por turno",saved:"minutos economizados",savingspct:"do tempo manual",automate:"Automatizar já",runs:"Execuções por turno",conflicts:"Conflitos de estação",try:"Simule suas tarefas",tryhint:"Cole JSON como o exemplo ({\"shift_minutes\":480,\"tasks\":[...]}) com gatilho schedule, sensor, batch ou manual, e simule localmente.",simulate:"Simular",limits:"Limites honestos: este agente apenas planeja e simula com os números que você fornece. Não controla máquinas, robôs nem CLPs, não executa comandos externos, e as estimativas valem o quanto valem seus tempos — valide no chão de fábrica com equipe qualificada e revisão de segurança antes de automatizar qualquer coisa.",automate_now:"automatizar já",pilot:"piloto",keep_manual:"manter manual",payback:"retorno",shifts:"turnos",saveddetail:"economiza",ok:"Simulação atualizada.",err:"JSON ou tarefas inválidos."},
es:{title:"Asistente de Producción Industrial",subtitle:"Planifica la automatización de tareas repetitivas de producción: disparadores, una cola de automatización ordenada por minutos ahorrados, retorno de la puesta en marcha y una simulación determinista del turno — privado y sin conexión.",belt:"Línea de producción",belthint:"Estaciones de la línea. Selecciona una tarea en la cola para encender su estación.",queue:"Cola de automatización (mayor ahorro primero)",indicators:"Ahorro estimado por turno",saved:"minutos ahorrados",savingspct:"del tiempo manual",automate:"Automatizar ya",runs:"Ejecuciones por turno",conflicts:"Conflictos de estación",try:"Simula tus tareas",tryhint:"Pega JSON como el ejemplo ({\"shift_minutes\":480,\"tasks\":[...]}) con disparador schedule, sensor, batch o manual, y simula localmente.",simulate:"Simular",limits:"Límites honestos: este agente solo planifica y simula con los números que aportas. No controla máquinas, robots ni PLC, no ejecuta comandos externos, y las estimaciones valen lo que valen tus tiempos: valida en planta con personal cualificado y revisión de seguridad antes de automatizar cualquier cosa.",automate_now:"automatizar ya",pilot:"piloto",keep_manual:"mantener manual",payback:"retorno",shifts:"turnos",saveddetail:"ahorra",ok:"Simulación actualizada.",err:"JSON o tareas no válidos."}};
let lang=localStorage.getItem("ara1228-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, selected=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-saved").textContent=d.saved_minutes;
 document.getElementById("k-hours").textContent=d.saved_hours;
 document.getElementById("k-pct").textContent=d.savings_pct;
 document.getElementById("k-now").textContent=d.automate_now;
 document.getElementById("k-runs").textContent=d.total_runs_per_shift;
 document.getElementById("k-conf").textContent=d.station_conflicts;
 const stations=[...new Set(d.queue.map(r=>r.station))];
 document.getElementById("stations").innerHTML=stations.map(s=>{
  const mins=d.queue.filter(r=>r.station===s).reduce((a,r)=>a+r.saved_minutes,0);
  return '<div class="station'+(selected&&selected.station===s?" hot":"")+'"><b>'+s+'</b><span>'+mins+' min</span></div>';}).join("");
 const max=Math.max(...d.queue.map(r=>r.saved_minutes),1);
 document.getElementById("queue").innerHTML=d.queue.map((r,i)=>
  '<button class="qitem '+r.recommendation+(selected&&selected.name===r.name?" sel":"")+'" data-i="'+i+'"><span><strong>#'+r.queue_position+' '+r.name+'</strong><br><small>'+r.station+' · '+r.trigger+' · '+r.runs_per_shift+'× · '+t.payback+' '+(r.payback_shifts<0?"—":r.payback_shifts)+' '+t.shifts+'</small></span><span class="bar"><i style="width:'+Math.max(0,r.saved_minutes/max*100)+'%"></i></span><span><strong>'+r.saved_minutes+' min</strong> <span class="tag">'+t[r.recommendation]+'</span></span></button>').join("");
 document.querySelectorAll(".qitem").forEach(b=>b.onclick=()=>{selected=d.queue[+b.dataset.i];render();});
 document.getElementById("detail").textContent=selected?("#"+selected.queue_position+" "+selected.name+" — "+selected.station+" · "+selected.trigger+" · "+t.saveddetail+" "+selected.saved_minutes+" min ("+selected.savings_pct+"%)"):"";}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1228-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/simulate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); selected=null; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({shift_minutes:480,tasks:[{name:"Label printing & check",station:"Packing",trigger:"batch",manual_minutes:6,automated_minutes:1,runs_per_shift:40,setup_minutes:180,offset_minutes:4},{name:"Box seal inspection",station:"Packing",trigger:"sensor",manual_minutes:3,automated_minutes:2.5,runs_per_shift:80,setup_minutes:600}]},null,2);
apply();
</script></body></html>`
