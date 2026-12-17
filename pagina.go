package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1280 — Meeting Manager</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#123a6e,transparent),radial-gradient(820px 520px at 112% 112%,#0a2a52,transparent),#051426;color:#eaf2ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(120,180,255,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cfe0f5;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#38e1ff,#2b7fff);color:#04182e}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9db8d9;max-width:760px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(155px,1fr));gap:14px;margin:20px 0}
.kpi{background:rgba(18,42,78,.62);border:1px solid rgba(120,180,255,.24);border-radius:22px;padding:16px;backdrop-filter:blur(14px)}
.kpi b{font-size:32px;display:block;color:#fff}.kpi span{color:#9db8d9;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.grid{display:grid;grid-template-columns:minmax(300px,1.55fr) minmax(260px,1fr);gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(13,34,64,.66);border:1px solid rgba(120,180,255,.24);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38)}
.day{color:#38e1ff;font-weight:800;letter-spacing:.06em;margin:18px 0 8px;text-transform:uppercase;font-size:13px}
.timeline{border-left:3px solid rgba(56,225,255,.35);margin-left:64px;padding-left:22px}
.meet{position:relative;background:rgba(255,255,255,.06);border:1px solid rgba(120,180,255,.22);border-radius:18px;padding:14px 16px;margin:0 0 14px}
.meet::before{content:"";position:absolute;left:-31px;top:20px;width:13px;height:13px;border-radius:50%;background:#38e1ff;box-shadow:0 0 14px #38e1ff}
.meet.warn{border-color:rgba(255,176,66,.65)}.meet.warn::before{background:#ffb042;box-shadow:0 0 14px #ffb042}
.clock{position:absolute;left:-92px;top:16px;width:52px;text-align:right;font-weight:800;color:#cfe0f5}
.meet h3{margin:0 0 6px;font-size:18px}
.meta{display:flex;flex-wrap:wrap;gap:8px;color:#9db8d9;font-size:13px}
.chip{background:rgba(56,225,255,.14);border:1px solid rgba(56,225,255,.35);color:#bdf3ff;border-radius:999px;padding:2px 10px;font-size:12px}
.flag{background:rgba(255,176,66,.16);border:1px solid rgba(255,176,66,.5);color:#ffd9a0;border-radius:999px;padding:2px 10px;font-size:12px}
.agenda{margin:10px 0 2px;padding:0;list-style:none}
.agenda li{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:7px 10px;border-radius:10px;background:rgba(5,20,38,.55);margin-top:6px;font-size:14px}
.agenda li b{color:#38e1ff;white-space:nowrap}
.bar{height:8px;border-radius:99px;background:rgba(255,255,255,.12);overflow:hidden;margin-top:10px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#38e1ff,#2b7fff)}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:12px 14px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #38e1ff;font-size:14px}
.row.over{border-color:#ff6b6b}.row.sug{border-color:#ffb042}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(120,180,255,.3);background:#04101f;color:#eaf2ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#38e1ff,#2b7fff);color:#04182e;cursor:pointer;margin-top:12px}
.note{color:#8fb0d4;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1280</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="weekly"></span><b id="k-weekly">–</b></div>
<div class="kpi"><span data-i18n="personhours"></span><b id="k-person">–</b></div>
<div class="kpi"><span data-i18n="cost"></span><b id="k-cost">–</b></div>
<div class="kpi"><span data-i18n="coverage"></span><b id="k-cov">–</b></div>
<div class="kpi"><span data-i18n="overdue"></span><b id="k-over">–</b></div>
<div class="kpi"><span data-i18n="conflicts"></span><b id="k-conf">–</b></div></div>
<div class="grid">
<section class="card"><h2 data-i18n="agenda"></h2><div id="agenda"></div></section>
<section class="card"><h2 data-i18n="attention"></h2><div id="flags"></div>
<h2 data-i18n="overduelist"></h2><div id="overdue"></div>
<h2 data-i18n="suggestions"></h2><div id="suggestions"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Meeting Manager",subtitle:"A navy agenda board for the week: every meeting with its timed agenda items, people, cost, decisions and follow-up actions — local and private.",weekly:"Weekly hours",personhours:"Person-hours",cost:"Estimated cost",coverage:"Agenda coverage",overdue:"Overdue actions",conflicts:"Time conflicts",agenda:"Week agenda — meetings & agenda items",attention:"Needs attention",overduelist:"Overdue actions",suggestions:"Organization suggestions",try:"Plan your own week",tryhint:"Paste JSON like the example ({\"reference_date\":\"2026-12-17\",\"meetings\":[...]}) and analyze locally.",analyze:"Analyze",limits:"Honest limits: indicators come only from the meetings, costs and dates you provide; the set is treated as one working week. It organizes the process — it does not judge meeting quality or replace your team's agreements.",min:"min",people:"people",decisions:"decisions",noagenda:"no agenda",nodecision:"no decision",overlap:"overlaps",due:"due",from:"from",none:"Nothing here. ",noagenda_n:"meetings without agenda",nodecision_n:"meetings without decision",ok:"Analysis updated.",err:"Invalid JSON or meetings.",add_agenda:"Add an agenda to",fill_agenda:"Agenda covers little of",trim_agenda:"Agenda overflows",record_decision:"Record a decision (or cancel)",shorten:"Consider shortening",shrink_invite:"Trim the invite list of",resolve_conflict:"Resolve the overlap",chase_overdue:"Chase overdue actions:",protect_focus_time:"Weekly meeting load is high — protect focus time."},
pt:{title:"Gestor de Reuniões",subtitle:"Um quadro de agenda azul-marinho da semana: cada reunião com pautas cronometradas, pessoas, custo, decisões e ações — local e privado.",weekly:"Horas semanais",personhours:"Horas-pessoa",cost:"Custo estimado",coverage:"Cobertura de pauta",overdue:"Ações vencidas",conflicts:"Conflitos de horário",agenda:"Agenda da semana — reuniões e pautas",attention:"Precisa de atenção",overduelist:"Ações vencidas",suggestions:"Sugestões de organização",try:"Planeje sua semana",tryhint:"Cole JSON como o exemplo ({\"reference_date\":\"2026-12-17\",\"meetings\":[...]}) e analise localmente.",analyze:"Analisar",limits:"Limites honestos: os indicadores vêm só das reuniões, custos e datas que você fornece; o conjunto é tratado como uma semana de trabalho. Ele organiza o processo — não julga a qualidade das reuniões nem substitui os acordos da equipe.",min:"min",people:"pessoas",decisions:"decisões",noagenda:"sem pauta",nodecision:"sem decisão",overlap:"sobrepõe",due:"vence",from:"de",none:"Nada aqui. ",noagenda_n:"reuniões sem pauta",nodecision_n:"reuniões sem decisão",ok:"Análise atualizada.",err:"JSON ou reuniões inválidas.",add_agenda:"Adicione uma pauta a",fill_agenda:"A pauta cobre pouco de",trim_agenda:"A pauta estoura",record_decision:"Registre uma decisão (ou cancele)",shorten:"Considere encurtar",shrink_invite:"Reduza os convidados de",resolve_conflict:"Resolva a sobreposição",chase_overdue:"Cobre ações vencidas:",protect_focus_time:"Carga semanal alta — proteja tempo de foco."},
es:{title:"Gestor de Reuniones",subtitle:"Un tablero de agenda azul marino de la semana: cada reunión con temas cronometrados, personas, coste, decisiones y acciones — local y privado.",weekly:"Horas semanales",personhours:"Horas-persona",cost:"Coste estimado",coverage:"Cobertura de agenda",overdue:"Acciones vencidas",conflicts:"Conflictos de horario",agenda:"Agenda de la semana — reuniones y temas",attention:"Necesita atención",overduelist:"Acciones vencidas",suggestions:"Sugerencias de organización",try:"Planifica tu semana",tryhint:"Pega JSON como el ejemplo ({\"reference_date\":\"2026-12-17\",\"meetings\":[...]}) y analiza localmente.",analyze:"Analizar",limits:"Límites honestos: los indicadores vienen solo de las reuniones, costes y fechas que aportas; el conjunto se trata como una semana laboral. Organiza el proceso: no juzga la calidad de las reuniones ni sustituye los acuerdos del equipo.",min:"min",people:"personas",decisions:"decisiones",noagenda:"sin agenda",nodecision:"sin decisión",overlap:"se solapa con",due:"vence",from:"de",none:"Nada aquí. ",noagenda_n:"reuniones sin agenda",nodecision_n:"reuniones sin decisión",ok:"Análisis actualizado.",err:"JSON o reuniones no válidos.",add_agenda:"Añade una agenda a",fill_agenda:"La agenda cubre poco de",trim_agenda:"La agenda desborda",record_decision:"Registra una decisión (o cancela)",shorten:"Considera acortar",shrink_invite:"Reduce los invitados de",resolve_conflict:"Resuelve el solape",chase_overdue:"Reclama acciones vencidas:",protect_focus_time:"Carga semanal alta: protege tiempo de foco."}};
let lang=localStorage.getItem("ara1280-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-weekly").textContent=d.weekly_hours.toFixed(2)+" h";
 document.getElementById("k-person").textContent=d.person_hours.toFixed(2);
 document.getElementById("k-cost").textContent=d.estimated_cost.toFixed(2);
 document.getElementById("k-cov").textContent=d.coverage_pct.toFixed(1)+"%";
 document.getElementById("k-over").textContent=d.actions_overdue;
 document.getElementById("k-conf").textContent=d.conflicts.length;
 let html="",lastDay="";
 d.meetings.forEach(m=>{if(m.day!==lastDay){if(lastDay)html+="</div>";html+='<div class="day">'+esc(m.day)+'</div><div class="timeline">';lastDay=m.day;}
  const warn=!m.has_agenda||!m.has_decision||m.overlaps_with.length>0;
  html+='<article class="meet'+(warn?" warn":"")+'"><span class="clock">'+esc(m.time)+'</span><h3>'+esc(m.title)+'</h3>';
  html+='<div class="meta"><span>'+m.duration_min+" "+t.min+'</span><span>'+m.participants.length+" "+t.people+'</span><span>'+m.decisions+" "+t.decisions+'</span><span>'+m.cost.toFixed(2)+'</span>';
  if(!m.has_agenda)html+='<span class="flag">'+t.noagenda+'</span>';
  if(!m.has_decision)html+='<span class="flag">'+t.nodecision+'</span>';
  m.overlaps_with.forEach(o=>{html+='<span class="flag">'+t.overlap+" "+esc(o)+'</span>';});
  html+='</div><div class="meta" style="margin-top:8px">'+m.participants.map(p=>'<span class="chip">'+esc(p)+'</span>').join("")+'</div>';
  if(m.agenda.length)html+='<ul class="agenda">'+m.agenda.map(a=>'<li><span>'+esc(a.topic)+'</span><b>'+a.minutes+" "+t.min+'</b></li>').join("")+'</ul>';
  html+='<div class="bar"><i style="width:'+Math.min(100,m.coverage_pct)+'%"></i></div></article>';});
 if(lastDay)html+="</div>";
 document.getElementById("agenda").innerHTML=html;
 document.getElementById("flags").innerHTML='<div class="row"><span>'+t.noagenda_n+'</span><strong>'+d.no_agenda+'</strong></div><div class="row"><span>'+t.nodecision_n+'</span><strong>'+d.no_decision+'</strong></div>';
 document.getElementById("overdue").innerHTML=d.overdue_actions.length?d.overdue_actions.map(a=>'<div class="row over"><span><strong>'+esc(a.task)+'</strong> · '+esc(a.owner)+'</span><span>'+t.due+" "+esc(a.due)+" · "+t.from+" "+esc(a.meeting)+'</span></div>').join(""):'<div class="row">'+t.none+'</div>';
 document.getElementById("suggestions").innerHTML=d.suggestions.length?d.suggestions.map(s=>{const i=s.indexOf(":");const code=i<0?s:s.slice(0,i);const rest=i<0?"":s.slice(i+1);return '<div class="row sug"><span>'+esc(t[code]||code)+" "+esc(rest)+'</span></div>';}).join(""):'<div class="row">'+t.none+'</div>';}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1280-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({reference_date:"2026-12-17",meetings:[{title:"Weekly planning",start:"2026-12-14T09:00",duration_min:60,participants:["Ana","Bruno"],hourly_cost:80,agenda:[{topic:"Priorities",minutes:40}],decisions:["Freeze scope"],actions:[{task:"Publish draft",owner:"Ana",due:"2026-12-16",done:false}]}]},null,2);
apply();
</script></body></html>`
