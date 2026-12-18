package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1780 — Coach Session Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#4ade8033,transparent),radial-gradient(700px 420px at -10% 110%,#38bdf82e,transparent),#04140a;color:#f4f6f8;padding:22px}
.wrap{max-width:1080px;margin:0 auto}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(26px,4.5vw,42px);margin:0}h1 .num{color:#4ade80}
.slogan{color:#c7d0d8;margin:6px 0 18px;max-width:70ch}
.langs{display:flex;gap:6px;background:#ffffff14;border:1px solid #ffffff26;border-radius:999px;padding:4px}
.langs button{border:0;background:transparent;color:#dbe4ea;padding:7px 14px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#4ade80;color:#101418}
.card{background:#ffffff10;border:1px solid #ffffff24;border-radius:20px;padding:18px;backdrop-filter:blur(10px);box-shadow:0 18px 40px #00000055}
.hero svg{width:100%;height:auto;display:block}
.hero h2,.card h2{margin:0 0 12px;font-size:15px;letter-spacing:.12em;text-transform:uppercase;color:#4ade80}
textarea{width:100%;min-height:190px;background:#00000055;color:#eef4f7;border:1px solid #ffffff2a;border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
.row{display:flex;flex-wrap:wrap;gap:10px;margin-top:12px}
.btn{border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;background:linear-gradient(120deg,#4ade80,#38bdf8);color:#101418}
.btn.ghost{background:#ffffff14;color:#eef4f7;border:1px solid #ffffff2a}
input[type=range]{width:100%;accent-color:#4ade80}
.readout{font-size:30px;font-weight:800;color:#4ade80}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin:18px 0}
.stat{background:#ffffff0d;border:1px solid #ffffff20;border-radius:16px;padding:14px}
.stat b{display:block;font-size:26px;color:#4ade80;overflow-wrap:anywhere}
.stat span{color:#b9c6cf;font-size:13px}
table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:9px 8px;border-bottom:1px solid #ffffff1c;overflow-wrap:anywhere}
th{color:#4ade80;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.warn{background:#4ade8022;border:1px solid #4ade8066;border-radius:14px;padding:12px 14px;margin-top:12px}
.small{color:#aebcc6;font-size:13.5px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,6fr) minmax(300px,6fr);gap:18px}@media(max-width:820px){.grid{grid-template-columns:1fr}}
</style></head><body><div class="wrap">
<header><h1><span class="num">ARA 1780</span> · <span id="t-title"></span></h1>
<nav class="langs" aria-label="language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<p class="slogan" id="t-slogan"></p>
<div class="grid">
<section class="card hero"><h2 id="t-hero"></h2><svg viewBox="0 0 340 190" role="img" aria-label="whiteboard grid"><rect x="14" y="12" width="312" height="166" rx="14" fill="#0b2416" stroke="#4ade80" stroke-width="3"/><rect x="30" y="26" width="62" height="42" rx="7" fill="#4ade80" opacity="0.9"/><rect x="102" y="26" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="174" y="26" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="246" y="26" width="62" height="42" rx="7" fill="#4ade80" opacity="0.9"/><rect x="30" y="78" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="102" y="78" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="174" y="78" width="62" height="42" rx="7" fill="#4ade80" opacity="0.9"/><rect x="246" y="78" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="30" y="130" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="102" y="130" width="62" height="42" rx="7" fill="#4ade80" opacity="0.9"/><rect x="174" y="130" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/><rect x="246" y="130" width="62" height="42" rx="7" fill="#38bdf8" opacity="0.45"/></svg>
<label class="small" id="t-slider" for="slider"></label>
<input id="slider" type="range" min="1" max="10" value="6">
<div class="readout" id="readout"></div></section>
<section class="card"><h2 id="t-input"></h2>
<textarea id="input" spellcheck="false"></textarea>
<div class="row"><button class="btn" id="analyze"></button><button class="btn ghost" id="load-demo"></button></div>
<p class="small" id="status"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 id="t-results"></h2>
<div class="cards" id="cards"></div>
<div style="overflow-x:auto"><table><thead><tr id="thead"></tr></thead><tbody id="tbody"></tbody></table></div>
<div id="warnings"></div></section>
<p class="small" id="t-limits" style="margin-top:16px"></p>
<p class="small" id="t-local"></p>
</div>
<script>
var I18N = {"en": {"title": "Coach Session Planner", "slogan": "Session blocks, load and constraints on one whiteboard — planned before you reach the pitch.", "hero": "Whiteboard session grid", "slider": "Block intensity (1–10)", "limits": "Load units are a simple planning heuristic (session-RPE style), not a physiological measurement. Adapt to your athletes, age group and medical guidance; this planner does not replace qualified coaching or health professionals.", "input": "Input (JSON)", "analyze": "Analyze", "load_demo": "Load demo", "results": "Results", "warnings": "Watch out", "local": "Local & private — runs only on 127.0.0.1, nothing leaves this machine.", "error": "Could not analyze: ", "ready": "Demo loaded. Press Analyze.", "col0": "Block", "col1": "Minutes", "col2": "Intensity", "col3": "Load (AU)", "card_total_min": "Planned minutes", "card_total_load": "Session load", "card_avg_intensity": "Avg intensity", "card_blocks": "Blocks", "warn_over_time": "Planned blocks exceed the available time — trim or merge before the session, not during it.", "warn_intensity_jump": "Intensity jumps more than 3 points between blocks — add a ramp or a breather."}, "pt": {"title": "Planejador de Sessões do Treinador", "slogan": "Blocos de sessão, carga e restrições num quadro só — planejados antes de chegar ao campo.", "hero": "Grade da sessão no quadro", "slider": "Intensidade do bloco (1–10)", "limits": "As unidades de carga são uma heurística simples de planejamento (estilo RPE de sessão), não uma medição fisiológica. Adapte aos seus atletas, faixa etária e orientação médica; este planejador não substitui treinadores nem profissionais de saúde qualificados.", "input": "Entrada (JSON)", "analyze": "Analisar", "load_demo": "Carregar demo", "results": "Resultados", "warnings": "Atenção", "local": "Local e privado — roda só em 127.0.0.1, nada sai desta máquina.", "error": "Não foi possível analisar: ", "ready": "Demo carregada. Aperte Analisar.", "col0": "Bloco", "col1": "Minutos", "col2": "Intensidade", "col3": "Carga (UA)", "card_total_min": "Minutos planejados", "card_total_load": "Carga da sessão", "card_avg_intensity": "Intensidade média", "card_blocks": "Blocos", "warn_over_time": "Os blocos planejados passam do tempo disponível — corte ou junte antes da sessão, não durante.", "warn_intensity_jump": "A intensidade salta mais de 3 pontos entre blocos — adicione uma rampa ou respiro."}, "es": {"title": "Planificador de Sesiones del Entrenador", "slogan": "Bloques de sesión, carga y restricciones en una pizarra — planificados antes de llegar al campo.", "hero": "Cuadrícula de sesión en la pizarra", "slider": "Intensidad del bloque (1–10)", "limits": "Las unidades de carga son una heurística simple de planificación (estilo RPE de sesión), no una medición fisiológica. Adáptala a tus atletas, edad y orientación médica; este planificador no reemplaza a entrenadores ni profesionales de salud cualificados.", "input": "Entrada (JSON)", "analyze": "Analizar", "load_demo": "Cargar demo", "results": "Resultados", "warnings": "Atención", "local": "Local y privado — corre solo en 127.0.0.1, nada sale de esta máquina.", "error": "No se pudo analizar: ", "ready": "Demo cargada. Pulsa Analizar.", "col0": "Bloque", "col1": "Minutos", "col2": "Intensidad", "col3": "Carga (UA)", "card_total_min": "Minutos planificados", "card_total_load": "Carga de la sesión", "card_avg_intensity": "Intensidad media", "card_blocks": "Bloques", "warn_over_time": "Los bloques planificados superan el tiempo disponible — recorta o fusiona antes de la sesión, no durante.", "warn_intensity_jump": "La intensidad salta más de 3 puntos entre bloques — añade una rampa o un respiro."}};
var DEMO = {"available_min": 90, "blocks": [{"label": "Warm-up", "minutes": 12, "intensity": 4, "players": 18}, {"label": "Rondo", "minutes": 15, "intensity": 6, "players": 18}, {"label": "Small-sided game", "minutes": 24, "intensity": 8, "players": 16}, {"label": "Finishing", "minutes": 18, "intensity": 7, "players": 18}, {"label": "Cool-down", "minutes": 8, "intensity": 4, "players": 18}]};
var lang = localStorage.getItem("ara1780-lang") || "en";
if (!I18N[lang]) lang = "en";
function t(k) { return I18N[lang][k] || I18N.en[k] || k; }
function esc(s) { return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
var last = null;
function render() {
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = "ARA 1780 — " + t("title");
  ["title","slogan","hero","slider","input","results","limits","local"].forEach(function(k) {
    document.getElementById("t-" + k).textContent = t(k);
  });
  document.getElementById("analyze").textContent = t("analyze");
  document.getElementById("load-demo").textContent = t("load_demo");
  document.querySelectorAll(".langs button").forEach(function(b) {
    b.classList.toggle("on", b.dataset.lang === lang);
  });
  document.getElementById("thead").innerHTML = [0,1,2,3].map(function(i) {
    return "<th>" + esc(t("col" + i)) + "</th>";
  }).join("");
  sliderOut();
  if (last) show(last);
}
function sliderOut() {
  var v = Number(document.getElementById("slider").value);
  document.getElementById("readout").textContent = ((v*15) + ' AU for a 15 min block');
}
function show(r) {
  last = r;
  document.getElementById("cards").innerHTML = r.cards.map(function(c) {
    return '<div class="stat"><b>' + esc(c.v) + "</b><span>" + esc(t("card_" + c.k)) + "</span></div>";
  }).join("");
  document.getElementById("tbody").innerHTML = r.rows.map(function(row) {
    return "<tr><td>" + esc(row.label) + "</td>" + row.cells.map(function(c) {
      return "<td>" + esc(c) + "</td>";
    }).join("") + "</tr>";
  }).join("");
  document.getElementById("warnings").innerHTML = (r.warnings || []).map(function(w) {
    return '<div class="warn"><b>' + esc(t("warnings")) + ":</b> " + esc(t("warn_" + w)) + "</div>";
  }).join("");
}
document.querySelectorAll(".langs button").forEach(function(b) {
  b.addEventListener("click", function() {
    lang = b.dataset.lang;
    localStorage.setItem("ara1780-lang", lang);
    render();
  });
});
document.getElementById("slider").addEventListener("input", sliderOut);
document.getElementById("load-demo").addEventListener("click", function() {
  document.getElementById("input").value = JSON.stringify(DEMO, null, 2);
  document.getElementById("status").textContent = t("ready");
});
document.getElementById("analyze").addEventListener("click", function() {
  var body;
  try { body = JSON.parse(document.getElementById("input").value); }
  catch (e) { document.getElementById("status").textContent = t("error") + e.message; return; }
  fetch("/api/analyze", {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(body)})
    .then(function(r) { return r.json().then(function(j) { if (!r.ok) throw new Error(j.error || r.status); return j; }); })
    .then(function(j) { show(j); document.getElementById("status").textContent = ""; })
    .catch(function(e) { document.getElementById("status").textContent = t("error") + e.message; });
});
document.getElementById("input").value = JSON.stringify(DEMO, null, 2);
render();
fetch("/api/demo").then(function(r) { return r.json(); }).then(show).catch(function() {});
</script></body></html>
`
