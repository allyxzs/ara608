package main

// paginaHTML é o prelo: cilindro de ferro com manivela no topo, a folha
// única de papel-jornal à esquerda e as seis bancas de calçada à direita,
// cada uma com toldo listrado, balcão e carimbo. Sem CDN, sem fonte externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 608 — Publicador Multicanal · O Prelo</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; background:#241a12 radial-gradient(ellipse at 50% -10%, #4a3520, #241a12 65%);
         font-family: Georgia, "Times New Roman", serif; color:#2b2118; padding:18px 14px 30px; }
  .prelo { max-width:1180px; margin:0 auto; background:linear-gradient(180deg,#5d4126,#4a3018 60%,#3a2510);
           border:6px solid #2c1c0c; border-radius:10px; padding:14px 18px 18px;
           box-shadow:0 24px 60px rgba(0,0,0,.65), inset 0 2px 0 rgba(255,220,170,.25); }
  /* cilindro de ferro + manivela */
  .cilindro { position:relative; height:64px; border-radius:32px; margin:2px 46px 4px 8px;
    background:repeating-linear-gradient(90deg,#3c3f45 0 26px,#565b63 26px 30px,#2e3138 30px 56px);
    box-shadow:inset 0 14px 18px rgba(255,255,255,.28), inset 0 -16px 20px rgba(0,0,0,.7), 0 6px 10px rgba(0,0,0,.5);
    display:flex; align-items:center; justify-content:center; }
  .cilindro span { color:#e8dcc2; letter-spacing:.35em; font-size:13px; text-transform:uppercase;
    text-shadow:0 1px 2px #000; background:rgba(20,16,10,.55); padding:4px 14px 4px 18px; border-radius:3px; }
  .manivela { position:absolute; right:-52px; top:50%; width:44px; height:44px; margin-top:-22px;
    border:7px solid #22252b; border-radius:50%; box-shadow:inset 0 0 0 3px #4c5158, 0 4px 8px rgba(0,0,0,.6); }
  .manivela::after { content:""; position:absolute; right:-4px; top:-14px; width:14px; height:26px;
    background:linear-gradient(180deg,#8a5a30,#5d3a18); border-radius:7px; transform:rotate(24deg);
    box-shadow:0 3px 5px rgba(0,0,0,.55); }
  .girando { animation:rodar .9s ease-in-out; }
  @keyframes rodar { from { transform:rotate(0); } to { transform:rotate(360deg); } }
  .mesa { display:grid; grid-template-columns: minmax(320px,5fr) 7fr; gap:18px; margin-top:12px; }
  @media (max-width:860px){ .mesa{ grid-template-columns:1fr; } }
  /* a folha única */
  .folha { background:linear-gradient(180deg,#f7efdb,#f1e5c9);
    background-image:repeating-linear-gradient(180deg,transparent 0 27px,rgba(120,90,50,.12) 27px 28px),
                     linear-gradient(180deg,#f7efdb,#efe2c2);
    border:1px solid #c9b586; padding:16px 20px 18px; transform:rotate(-.4deg);
    box-shadow:0 14px 28px rgba(0,0,0,.5); }
  .folha h1 { margin:0; text-align:center; font-size:40px; letter-spacing:.04em; font-variant:small-caps;
    border-bottom:4px double #2b2118; padding-bottom:6px; }
  .folha .linha-fina { text-align:center; font-style:italic; font-size:13px; color:#5a4a36;
    border-bottom:1px solid #2b2118; padding:5px 0 8px; margin-bottom:12px; }
  .folha label { display:block; font-size:12px; letter-spacing:.18em; text-transform:uppercase;
    color:#6b5636; margin:12px 0 4px; }
  .folha textarea, .folha input[type=text], .folha input[type=url] { width:100%; background:rgba(255,252,240,.65);
    border:none; border-bottom:1px dashed #a68d5f; font:inherit; font-size:15px; color:#2b2118; padding:5px 2px; }
  .folha textarea { min-height:170px; resize:vertical; line-height:1.5; }
  .folha textarea:focus, .folha input:focus { outline:2px solid #8c3b1f; outline-offset:1px; }
  .contagem { text-align:right; font-size:12px; font-style:italic; color:#6b5636; }
  .alavanca { margin-top:16px; width:100%; font:inherit; font-size:18px; letter-spacing:.12em;
    text-transform:uppercase; cursor:pointer; color:#f3ead8; padding:12px;
    background:linear-gradient(180deg,#9c4526,#7c3016); border:3px solid #4c1d0c; border-radius:4px;
    box-shadow:0 5px 0 #4c1d0c, 0 10px 16px rgba(0,0,0,.45); }
  .alavanca:active { transform:translateY(4px); box-shadow:0 1px 0 #4c1d0c; }
  .problemas { margin-top:12px; font-size:14px; }
  .problemas .erro { color:#8c1f1f; } .problemas .aviso { color:#8a5a10; }
  /* as bancas */
  .bancas { display:grid; grid-template-columns:1fr 1fr; gap:16px 14px; align-content:start; }
  @media (max-width:560px){ .bancas{ grid-template-columns:1fr; } }
  .banca { position:relative; background:#efe4cb; border:2px solid #2c1c0c; padding:30px 12px 12px;
    box-shadow:0 10px 20px rgba(0,0,0,.45); }
  .banca::before { content:""; position:absolute; left:-4px; right:-4px; top:-4px; height:26px;
    border:2px solid #2c1c0c; border-radius:0 0 12px 12px;
    background:repeating-linear-gradient(90deg, var(--cor) 0 22px, #f3ead8 22px 44px);
    box-shadow:0 5px 7px rgba(0,0,0,.35); }
  .banca h2 { margin:2px 0 0; font-size:19px; font-variant:small-caps; letter-spacing:.05em; }
  .banca .limite { font-size:12px; font-style:italic; color:#6b5636; }
  .pilha { margin-top:8px; background:#fbf6e8; border:1px solid #c9b586; padding:9px 10px;
    font-size:13.5px; line-height:1.45; max-height:190px; overflow:auto; white-space:pre-wrap;
    word-break:break-word; box-shadow:3px 3px 0 #e0d0a8, 6px 6px 0 #d3bf92; }
  .pilha .parte + .parte { border-top:1px dashed #a68d5f; margin-top:8px; padding-top:8px; }
  .balcao { margin-top:10px; border-top:6px solid #5d4126; padding-top:7px;
    display:flex; justify-content:space-between; align-items:center; gap:8px; }
  .contador { font-family:"Courier New",monospace; font-weight:bold; font-size:14px;
    background:#2b2118; color:#f0d9a0; padding:3px 8px; border-radius:3px; letter-spacing:.08em; }
  .carimbo { font-size:12px; font-weight:bold; letter-spacing:.14em; text-transform:uppercase;
    color:var(--cor); border:2.5px solid var(--cor); border-radius:4px; padding:2px 8px;
    transform:rotate(-5deg); opacity:.88; }
  .banca .avisos { font-size:12px; font-style:italic; color:#8a5a10; margin-top:6px; }
  .roteiro { max-width:1180px; margin:16px auto 0; background:#f3ead8; border:2px dashed #2b2118;
    padding:12px 18px; font-size:14.5px; box-shadow:0 10px 22px rgba(0,0,0,.45); }
  .roteiro strong { letter-spacing:.14em; text-transform:uppercase; font-size:12.5px; }
  .roteiro ul { margin:8px 0 2px; padding-left:20px; }
  footer { text-align:center; color:#c9b586; font-style:italic;
    font-size:13px; margin-top:16px; }
</style>
</head>
<body>
<div class="prelo">
  <div class="cilindro"><span>Prelo · ARA 608</span><div class="manivela" id="manivela"></div></div>
  <div class="mesa">
    <section class="folha" aria-label="Folha única de conteúdo">
      <h1>O Prelo</h1>
      <div class="linha-fina">um conteúdo, todas as redes — edição composta na sua máquina</div>
      <label for="texto">Texto da folha</label>
      <textarea id="texto"></textarea>
      <div class="contagem" id="contagem"></div>
      <label for="link">Link (ganha UTM de cada banca)</label>
      <input type="url" id="link" placeholder="https://…">
      <label for="tags">Hashtags (separadas por espaço)</label>
      <input type="text" id="tags">
      <label for="alt">Texto alternativo da imagem (alt)</label>
      <input type="text" id="alt">
      <label for="agenda">Agendamento (RFC3339, opcional)</label>
      <input type="text" id="agenda" placeholder="2026-12-16T09:00:00-03:00">
      <button class="alavanca" id="rodar" type="button">Rodar o prelo</button>
      <div class="problemas" id="problemas"></div>
    </section>
    <section class="bancas" id="bancas" aria-label="Bancas por canal"></section>
  </div>
</div>
<div class="roteiro" id="roteiro"><strong>Roteiro de distribuição</strong> — rode o prelo para compor as bancas.</div>
<footer>Simulação local (dry-run): nada sai desta máquina. Envio real só pelo comando <code>enviar --url</code> explícito.</footer>
<script>
const cores = {x:"#8c3b1f", bluesky:"#1f5c6e", mastodon:"#5b4a8c", instagram:"#a03a5e", linkedin:"#24507e", blog:"#4a6b2a"};
const $ = id => document.getElementById(id);
function esc(s){ const d=document.createElement("div"); d.textContent=s; return d.innerHTML; }
function contar(){ $("contagem").textContent = [...$("texto").value].length + " caracteres na folha"; }
$("texto").addEventListener("input", contar);

function desenhar(dados){
  $("bancas").innerHTML = dados.adaptacoes.map(ad => {
    const maior = Math.max(...ad.caracteres_por_parte);
    return '<article class="banca" style="--cor:' + (cores[ad.canal]||"#333") + '">' +
      "<h2>Banca " + esc(ad.nome) + '</h2><div class="limite">limite de ' + ad.limite_caracteres +
      " caracteres · " + ad.partes.length + (ad.partes.length>1 ? " partes" : " parte") + "</div>" +
      '<div class="pilha">' + ad.partes.map(p => '<div class="parte">' + esc(p) + "</div>").join("") + "</div>" +
      (ad.avisos && ad.avisos.length ? '<div class="avisos">' + ad.avisos.map(esc).join("<br>") + "</div>" : "") +
      '<div class="balcao"><span class="contador">' + maior + " / " + ad.limite_caracteres + '</span>' +
      '<span class="carimbo">' + esc(ad.status) + "</span></div></article>";
  }).join("");
  $("problemas").innerHTML = (dados.problemas||[]).map(p =>
    '<div class="' + p.nivel + '">[' + p.nivel + "] " + esc(p.campo) + ": " + esc(p.mensagem) + "</div>").join("");
  $("roteiro").innerHTML = "<strong>Roteiro de distribuição</strong> — " + esc(dados.plano.nota) +
    "<ul>" + dados.plano.itens.map(i => "<li>" + esc(i.nome) + " · " + esc(i.horario) + " · " +
      i.partes + " parte(s) · " + esc(i.status) + "</li>").join("") + "</ul>";
}

async function rodar(){
  const manivela = $("manivela");
  manivela.classList.remove("girando"); void manivela.offsetWidth; manivela.classList.add("girando");
  const conteudo = {
    texto: $("texto").value, link: $("link").value.trim(),
    hashtags: $("tags").value.split(/\s+/).filter(Boolean),
    tem_imagem: $("alt").value.trim() !== "", alt_imagem: $("alt").value.trim(),
    agendamento: $("agenda").value.trim()
  };
  const r = await fetch("/api/adaptar", {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({conteudo})});
  desenhar(await r.json());
}
$("rodar").addEventListener("click", rodar);

fetch("/api/demo").then(r => r.json()).then(d => {
  $("texto").value = d.conteudo.texto; $("link").value = d.conteudo.link || "";
  $("tags").value = (d.conteudo.hashtags||[]).join(" ");
  $("alt").value = d.conteudo.alt_imagem || ""; $("agenda").value = d.conteudo.agendamento || "";
  contar(); desenhar(d);
});
</script>
</body>
</html>
`
