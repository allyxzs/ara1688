package main

const paginaHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1688 · Superconductivity Explorer</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#818cf833,transparent),#070b16;color:#eef2ff}
.wrap{max-width:1080px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-block;padding:6px 14px;border:1px solid #818cf888;border-radius:999px;color:#818cf8;font-weight:700;letter-spacing:.08em}
.langs button{background:#ffffff14;color:#eef2ff;border:1px solid #ffffff2a;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#818cf8;color:#0b1020;border-color:#818cf8}
h1{font-size:clamp(30px,5vw,52px);margin:14px 0 6px;line-height:1.05}.sub{color:#aeb9d4;max-width:720px;font-size:17px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(290px,1fr));gap:18px;margin-top:22px}
.card{background:linear-gradient(160deg,#ffffff14,#ffffff07);border:1px solid #ffffff1f;border-radius:24px;padding:22px;backdrop-filter:blur(8px);box-shadow:0 18px 40px #0008}
.hero svg{width:100%;height:auto;display:block}.big{font-size:clamp(38px,6vw,62px);font-weight:800;color:#818cf8;word-break:break-word}
.field{display:block;margin:14px 0}.field span{display:block;color:#c6d0ea;margin-bottom:6px;font-weight:600}
input{width:100%;padding:13px 15px;border-radius:14px;border:1px solid #ffffff2a;background:#0b1226;color:#fff;font-size:17px}
.btn{background:#818cf8;color:#0b1020;border:0;border-radius:999px;padding:13px 24px;font-weight:800;cursor:pointer;font-size:16px;margin:8px 8px 0 0}
.btn.ghost{background:#ffffff14;color:#eef2ff;border:1px solid #ffffff2a}
.bar-row{display:grid;grid-template-columns:minmax(90px,1fr) 2fr auto;gap:10px;align-items:center;margin:12px 0;font-size:14px}
.bar{height:14px;background:#ffffff14;border-radius:999px;overflow:hidden}.bar i{display:block;height:100%;width:0;background:linear-gradient(90deg,#818cf8,#ffffffcc);border-radius:999px;transition:width .4s}
.note{color:#aeb9d4;line-height:1.55}footer{color:#7f8cab;padding:22px 4px;font-size:14px}
@media(max-width:560px){.bar-row{grid-template-columns:1fr auto}.bar{grid-column:1/-1;order:3}}
</style></head><body><div class="wrap">
<header><span class="pill">ARA 1688 · Go</span><nav class="langs">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card hero"><svg viewBox="0 0 300 190" role="img"><path d="M20 145 Q150 105 285 145" fill="none" stroke="#818cf8" stroke-width="10" stroke-linecap="round"/><path d="M20 162 Q150 122 285 162" fill="none" stroke="#334155" stroke-width="6"/><rect x="118" y="62" width="64" height="34" rx="12" fill="#e2e8f0"/><rect x="118" y="62" width="32" height="34" rx="12" fill="#ef4444"/><path d="M95 118 l14 -14 M150 112 l0 -14 M205 118 l-14 -14" stroke="#818cf8" stroke-width="4" stroke-linecap="round"/></svg>
<p class="note" data-i18n="note"></p><p class="note" data-i18n="disclaimer"></p></section>
<section class="card"><label class="field"><span data-i18n="in0"></span><input id="in0" type="number" step="any" value="92"></label><label class="field"><span data-i18n="in1"></span><input id="in1" type="number" step="any" value="77"></label><label class="field"><span data-i18n="in2"></span><input id="in2" type="number" step="any" value="300"></label>
<button class="btn" id="calc" data-i18n="calculate"></button><button class="btn ghost" id="demoBtn" data-i18n="demo"></button>
<p class="note" data-i18n="resultLabel"></p><div class="big" id="result">–</div>
<h3 data-i18n="breakdown"></h3><div class="bar-row"><span data-i18n="part0"></span><div class="bar"><i id="bar0"></i></div><b id="val0">–</b></div><div class="bar-row"><span data-i18n="part1"></span><div class="bar"><i id="bar1"></i></div><b id="val1">–</b></div><div class="bar-row"><span data-i18n="part2"></span><div class="bar"><i id="bar2"></i></div><b id="val2">–</b></div></section>
</div><footer><span data-i18n="privacy"></span> · ara1688 · 127.0.0.1:16880</footer></div>
<script>
const I18N={"en": {"title": "Superconductivity Explorer", "subtitle": "Explores superconductors and cryogenics: thermal margin below Tc, operating ratio and the ideal cooling effort to stay cold.", "note": "YBCO Tc≈92 K (liquid nitrogen, 77 K); NbTi Tc≈9.2 K (liquid helium).", "disclaimer": "Educational explorer only — cryogenic liquids cause severe burns; follow official safety procedures.", "resultLabel": "Thermal margin (K)", "calculate": "Calculate", "result": "Result", "breakdown": "Breakdown", "demo": "Load demo", "privacy": "Local only · 127.0.0.1 · no account · no telemetry", "how": "How it works", "share": "Share of total", "in0": "Critical temperature Tc (K)", "in1": "Operating temperature (K)", "in2": "Hot side temperature (K)", "part0": "Margin (K)", "part1": "T/Tc (%)", "part2": "Ideal COP"}, "pt": {"title": "Explorador de Supercondutividade", "subtitle": "Explora supercondutores e criogenia: margem térmica abaixo de Tc, razão de operação e esforço ideal de refrigeração para manter o frio.", "note": "YBCO Tc≈92 K (nitrogênio líquido, 77 K); NbTi Tc≈9,2 K (hélio líquido).", "disclaimer": "Explorador educacional — líquidos criogênicos causam queimaduras graves; siga procedimentos oficiais de segurança.", "resultLabel": "Margem térmica (K)", "calculate": "Calcular", "result": "Resultado", "breakdown": "Detalhamento", "demo": "Carregar demo", "privacy": "Somente local · 127.0.0.1 · sem conta · sem telemetria", "how": "Como funciona", "share": "Parte do total", "in0": "Temperatura crítica Tc (K)", "in1": "Temperatura de operação (K)", "in2": "Temperatura do lado quente (K)", "part0": "Margem (K)", "part1": "T/Tc (%)", "part2": "COP ideal"}, "es": {"title": "Explorador de Superconductividad", "subtitle": "Explora superconductores y criogenia: margen térmico bajo Tc, razón de operación y esfuerzo ideal de refrigeración para mantener el frío.", "note": "YBCO Tc≈92 K (nitrógeno líquido, 77 K); NbTi Tc≈9,2 K (helio líquido).", "disclaimer": "Explorador educativo — los líquidos criogénicos causan quemaduras graves; sigue procedimientos oficiales de seguridad.", "resultLabel": "Margen térmico (K)", "calculate": "Calcular", "result": "Resultado", "breakdown": "Desglose", "demo": "Cargar demo", "privacy": "Solo local · 127.0.0.1 · sin cuenta · sin telemetría", "how": "Cómo funciona", "share": "Parte del total", "in0": "Temperatura crítica Tc (K)", "in1": "Temperatura de operación (K)", "in2": "Temperatura del lado caliente (K)", "part0": "Margen (K)", "part1": "T/Tc (%)", "part2": "COP ideal"}};let lang=localStorage.getItem("ara1688-lang")||"en";if(!I18N[lang])lang="en";
function fmt(v){return Math.abs(v)>=1000||(Math.abs(v)<0.01&&v!==0)?v.toExponential(3):v.toFixed(2)}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1688-lang",lang);apply();});
async function calc(){const body={x:+document.getElementById("in0").value,y:+document.getElementById("in1").value,z:+document.getElementById("in2").value};
const r=await fetch("/api/calc",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});const d=await r.json();
document.getElementById("result").textContent=fmt(d.value);
const mx=Math.max(...d.parts.map(Math.abs),1e-9);
d.parts.forEach((p,i)=>{document.getElementById("bar"+i).style.width=(Math.abs(p)/mx*100)+"%";document.getElementById("val"+i).textContent=fmt(p);});}
document.getElementById("calc").onclick=calc;
document.getElementById("demoBtn").onclick=async()=>{const d=await (await fetch("/api/demo")).json();
["x","y","z"].forEach((k,i)=>document.getElementById("in"+i).value=d.inputs[k]);calc();};
apply();calc();
</script></body></html>`
