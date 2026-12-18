package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2000 — Future Architect · Home Robots</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#22d3ee33,transparent),radial-gradient(820px 520px at 112% 112%,#38bdf82e,transparent),#070b14;color:#eef4ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f5;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#38bdf8);color:#0a0f1c}
h1{font-size:clamp(28px,5vw,50px);margin:20px 0 4px;line-height:1.08}.sub{color:#a9bcd4;max-width:760px;line-height:1.55}
.grid{display:grid;gap:18px;margin-top:22px;.grid{grid-template-columns:minmax(300px,430px) 1fr}}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.heroCard svg{width:100%;height:auto;display:block}
.dash{animation:dashmove 1.6s linear infinite}@keyframes dashmove{to{stroke-dashoffset:-36}}
.fld{display:block;margin:14px 0}.fld>span:first-child{display:block;color:#c3d4e8;font-size:14px;margin-bottom:6px}
.row{display:flex;gap:10px;align-items:center}.row input[type=range]{flex:1;accent-color:#22d3ee;min-width:0}
.row input[type=number]{width:92px;border-radius:12px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#fff;padding:9px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#38bdf8);color:#0a0f1c;cursor:pointer;margin:10px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.1);color:#eef4ff;border:1px solid rgba(255,255,255,.25)}
.verdict{font-size:clamp(26px,4vw,42px);font-weight:850;color:#22d3ee;line-height:1.1}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:16px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bcd4;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.warn{padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #22d3ee;line-height:1.5}
.note{color:#8fa6bf;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 2000</strong><span style="padding:8px 6px;color:#a9bcd4" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card inputsCard"><h2 data-i18n="inputs"></h2>
<label class="fld"><span data-i18n="field_area_m2"></span><span class="row"><input type="range" id="r_area_m2" min="20" max="600" step="5" value="120"><input type="number" id="n_area_m2" min="20" max="600" step="5" value="120"></span></label>
<label class="fld"><span data-i18n="field_rooms"></span><span class="row"><input type="range" id="r_rooms" min="1" max="20" step="1" value="6"><input type="number" id="n_rooms" min="1" max="20" step="1" value="6"></span></label>
<label class="fld"><span data-i18n="field_residents"></span><span class="row"><input type="range" id="r_residents" min="1" max="12" step="1" value="3"><input type="number" id="n_residents" min="1" max="12" step="1" value="3"></span></label>
<label class="fld"><span data-i18n="field_pets"></span><span class="row"><input type="range" id="r_pets" min="0" max="8" step="1" value="1"><input type="number" id="n_pets" min="0" max="8" step="1" value="1"></span></label>
<label class="fld"><span data-i18n="field_tasks_day"></span><span class="row"><input type="range" id="r_tasks_day" min="0" max="30" step="1" value="8"><input type="number" id="n_tasks_day" min="0" max="30" step="1" value="8"></span></label>
<label class="fld"><span data-i18n="field_privacy"></span><span class="row"><input type="range" id="r_privacy" min="0" max="10" step="1" value="7"><input type="number" id="n_privacy" min="0" max="10" step="1" value="7"></span></label>
<label class="fld"><span data-i18n="field_budget_k"></span><span class="row"><input type="range" id="r_budget_k" min="0" max="100" step="1" value="18"><input type="number" id="n_budget_k" min="0" max="100" step="1" value="18"></span></label>
<label class="fld"><span data-i18n="field_stairs"></span><span class="row"><input type="range" id="r_stairs" min="0" max="4" step="1" value="1"><input type="number" id="n_stairs" min="0" max="4" step="1" value="1"></span></label>

<button class="btn" id="runBtn" data-i18n="run"></button><button class="btn ghost" id="demoBtn" data-i18n="demoBtn"></button>
<p class="note" data-i18n="note"></p></section>
<div>
<section class="card heroCard"><h2 data-i18n="heroTitle"></h2><svg viewBox="0 0 640 360" role="img" aria-label="floorplan"><rect x="30" y="30" width="580" height="300" rx="18" fill="rgba(255,255,255,.04)" stroke="#22d3ee" stroke-width="3"/><path d="M30 180h240M270 30v300M270 210h340M430 210v120" stroke="rgba(255,255,255,.35)" stroke-width="3"/><rect x="60" y="60" width="120" height="60" rx="10" fill="#22d3ee" opacity=".25"/><rect x="470" y="60" width="100" height="80" rx="10" fill="#38bdf8" opacity=".25"/><circle cx="150" cy="260" r="26" fill="none" stroke="#22d3ee" stroke-width="4"/><circle cx="141" cy="252" r="5" fill="#fff"/><circle cx="159" cy="252" r="5" fill="#fff"/><path d="M150 260 L350 120 L520 260" fill="none" stroke="#22d3ee" stroke-width="3" stroke-dasharray="8 8" class="dash"/><g id="heroMark"><circle cx="350" cy="120" r="14" fill="#22d3ee"/><circle cx="350" cy="120" r="5" fill="#04121d"/></g><text x="60" y="52" fill="#cfe9f7" font-size="15">LIVING</text><text x="470" y="52" fill="#cfe9f7" font-size="15">KITCHEN</text><text x="60" y="322" fill="#cfe9f7" font-size="15">DOCK</text><text x="470" y="322" fill="#fda4af" font-size="15">NO-GO</text></svg></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="results"></h2>
<div class="verdict" id="verdict"></div><div class="kpis" id="kpis"></div>
<h3 data-i18n="warnings"></h3><div id="warns"></div></section>
</div></div></div>
<script>
const I18N = {"en": {"inputs": "Inputs", "run": "Run analysis", "demoBtn": "Load demo", "results": "Results", "verdict": "Verdict", "warnings": "Warnings & limits", "noWarnings": "No warnings for this scenario.", "note": "Local-first: this page talks only to 127.0.0.1 on your machine. No cloud, no telemetry.", "heroTitle": "Home robot floorplan stage", "local": "LOCAL · 127.0.0.1", "title": "ARA 2000 — Future Architect · Home Robots", "subtitle": "Design home-robot scenarios with honest risks and limits — before any robot crosses your door.", "field_area_m2": "Home area (m²)", "field_rooms": "Rooms", "field_residents": "Residents", "field_pets": "Pets", "field_tasks_day": "Tasks per day", "field_privacy": "Privacy sensitivity (0–10)", "field_budget_k": "Budget (thousand)", "field_stairs": "Stair flights", "metric_readiness_pct": "Readiness", "metric_risk_pct": "Risk index", "metric_hours_saved_week": "Hours saved / week", "metric_robots_suggested": "Robots suggested", "metric_monthly_cost": "Monthly cost estimate", "metric_privacy_exposure_pct": "Privacy exposure", "warn_stairs": "Stairs block most floor robots: plan per-floor docks or ramps.", "warn_privacy_high": "High privacy sensitivity: prefer on-device processing and camera shutters.", "warn_pets": "Pets need obstacle training and no-go zones around food and beds.", "warn_budget_low": "Budget looks low for the task load: start with one robot, not a fleet.", "verdict_ready": "Ready to pilot", "verdict_pilot": "Pilot with limits", "verdict_wait": "Wait and prepare"}, "pt": {"inputs": "Entradas", "run": "Executar análise", "demoBtn": "Carregar demo", "results": "Resultados", "verdict": "Veredito", "warnings": "Avisos e limites", "noWarnings": "Sem avisos para este cenário.", "note": "Local primeiro: esta página fala só com 127.0.0.1 na sua máquina. Sem nuvem, sem telemetria.", "heroTitle": "Palco de planta baixa com robôs domésticos", "local": "LOCAL · 127.0.0.1", "title": "ARA 2000 — Arquiteto de Futuros · Robôs Domésticos", "subtitle": "Desenhe cenários de robôs em casa com riscos e limites honestos — antes de qualquer robô cruzar sua porta.", "field_area_m2": "Área da casa (m²)", "field_rooms": "Cômodos", "field_residents": "Moradores", "field_pets": "Pets", "field_tasks_day": "Tarefas por dia", "field_privacy": "Sensibilidade de privacidade (0–10)", "field_budget_k": "Orçamento (mil)", "field_stairs": "Lances de escada", "metric_readiness_pct": "Prontidão", "metric_risk_pct": "Índice de risco", "metric_hours_saved_week": "Horas economizadas / semana", "metric_robots_suggested": "Robôs sugeridos", "metric_monthly_cost": "Custo mensal estimado", "metric_privacy_exposure_pct": "Exposição de privacidade", "warn_stairs": "Escadas bloqueiam a maioria dos robôs de chão: planeje docas por andar ou rampas.", "warn_privacy_high": "Privacidade sensível: prefira processamento no aparelho e tampas de câmera.", "warn_pets": "Pets exigem treino de obstáculos e zonas proibidas perto de comida e camas.", "warn_budget_low": "Orçamento baixo para a carga de tarefas: comece com um robô, não uma frota.", "verdict_ready": "Pronto para piloto", "verdict_pilot": "Piloto com limites", "verdict_wait": "Esperar e preparar"}, "es": {"inputs": "Entradas", "run": "Ejecutar análisis", "demoBtn": "Cargar demo", "results": "Resultados", "verdict": "Veredicto", "warnings": "Avisos y límites", "noWarnings": "Sin avisos para este escenario.", "note": "Local primero: esta página habla solo con 127.0.0.1 en tu máquina. Sin nube, sin telemetría.", "heroTitle": "Escenario de plano con robots domésticos", "local": "LOCAL · 127.0.0.1", "title": "ARA 2000 — Arquitecto de Futuros · Robots Domésticos", "subtitle": "Diseña escenarios de robots en casa con riesgos y límites honestos, antes de que cualquier robot cruce tu puerta.", "field_area_m2": "Área de la casa (m²)", "field_rooms": "Habitaciones", "field_residents": "Residentes", "field_pets": "Mascotas", "field_tasks_day": "Tareas por día", "field_privacy": "Sensibilidad de privacidad (0–10)", "field_budget_k": "Presupuesto (miles)", "field_stairs": "Tramos de escalera", "metric_readiness_pct": "Preparación", "metric_risk_pct": "Índice de riesgo", "metric_hours_saved_week": "Horas ahorradas / semana", "metric_robots_suggested": "Robots sugeridos", "metric_monthly_cost": "Costo mensual estimado", "metric_privacy_exposure_pct": "Exposición de privacidad", "warn_stairs": "Las escaleras bloquean a la mayoría de los robots de suelo: planifica bases por planta o rampas.", "warn_privacy_high": "Privacidad sensible: prefiere procesamiento en el dispositivo y tapas de cámara.", "warn_pets": "Las mascotas exigen entrenamiento de obstáculos y zonas prohibidas cerca de comida y camas.", "warn_budget_low": "Presupuesto bajo para la carga de tareas: empieza con un robot, no una flota.", "verdict_ready": "Listo para piloto", "verdict_pilot": "Piloto con límites", "verdict_wait": "Esperar y preparar"}};
const FIELDS = ["area_m2", "rooms", "residents", "pets", "tasks_day", "privacy", "budget_k", "stairs"];
const DEMO = {"area_m2": 120, "rooms": 6, "residents": 3, "pets": 1, "tasks_day": 8, "privacy": 7, "budget_k": 18, "stairs": 1};
let lang = localStorage.getItem("ara2000-lang") || "en";
if (!I18N[lang]) lang = "en";
let last = null;
function t(k){ return I18N[lang][k] || k; }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(el => el.textContent = t(el.dataset.i18n));
  document.querySelectorAll("[data-lang]").forEach(b => b.classList.toggle("on", b.dataset.lang === lang));
  localStorage.setItem("ara2000-lang", lang);
  if (last) render(last);
}
function readInputs(){ const o = {}; FIELDS.forEach(k => o[k] = parseFloat(document.getElementById("n_"+k).value) || 0); return o; }
function render(r){
  last = r;
  document.getElementById("verdict").textContent = t("verdict_"+r.verdict);
  document.getElementById("kpis").innerHTML = r.metrics.map(m =>
    '<div class="kpi"><span>'+t("metric_"+m.key)+'</span><b>'+m.value.toFixed(2)+(m.unit?' <small>'+m.unit+'</small>':'')+'</b></div>').join("");
  document.getElementById("warns").innerHTML = r.warnings.length
    ? r.warnings.map(w => '<div class="warn">'+t("warn_"+w)+'</div>').join("")
    : '<div class="warn">'+t("noWarnings")+'</div>';
  const mark = document.getElementById("heroMark");
  if (mark && r.metrics.length){ const p = Math.max(0, Math.min(100, r.metrics[0].value)); mark.setAttribute("transform","translate("+(p-50)*1.6+",0)"); }
}
async function run(body){
  const res = await fetch(body ? "/api/scenario" : "/api/demo", body ? {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)} : {});
  render(await res.json());
}
FIELDS.forEach(k => {
  const r = document.getElementById("r_"+k), num = document.getElementById("n_"+k);
  r.addEventListener("input", () => num.value = r.value);
  num.addEventListener("input", () => r.value = num.value);
});
document.querySelectorAll("[data-lang]").forEach(b => b.addEventListener("click", () => { lang = b.dataset.lang; applyLang(); }));
document.getElementById("runBtn").addEventListener("click", () => run(readInputs()));
document.getElementById("demoBtn").addEventListener("click", () => {
  FIELDS.forEach(k => { document.getElementById("n_"+k).value = DEMO[k]; document.getElementById("r_"+k).value = DEMO[k]; });
  run(null);
});
applyLang(); run(null);
</script></body></html>
`
