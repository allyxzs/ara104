package main

// Página web do ARA 104: preto minimalista, grade sutil de pontos,
// pílula com brilho vermelho, números binários enormes em mono e
// bits clicáveis — decimal, hex e caractere mudam ao vivo.
// Sem CDN, sem fonte externa: tudo embutido.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 104 — Bits &amp; Bytes</title>
<style>
  :root{--fundo:#050506;--painel:#0d0d10;--borda:#232329;--texto:#f5f5f7;
    --muted:#8a8a94;--vermelho:#e63946}
  *{box-sizing:border-box;margin:0}
  body{background:var(--fundo);color:var(--texto);min-height:100vh;padding:28px 22px;
    font-family:Verdana,Geneva,sans-serif;
    background-image:radial-gradient(circle,#1d1d22 1.4px,transparent 1.5px);
    background-size:26px 26px}
  .wrap{max-width:1020px;margin:auto}
  header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
  .pilula{display:inline-flex;align-items:center;gap:9px;background:var(--vermelho);color:#fff;
    border-radius:999px;padding:9px 20px;font-weight:bold;font-size:14px;letter-spacing:1px;
    box-shadow:0 0 26px rgba(230,57,70,.65),0 0 64px rgba(230,57,70,.3)}
  .pilula i{width:9px;height:9px;border-radius:50%;background:#fff;display:block;
    box-shadow:0 0 10px #fff}
  nav{display:flex;gap:8px;flex-wrap:wrap}
  nav button{background:transparent;border:1px solid var(--borda);color:var(--muted);
    border-radius:999px;padding:8px 16px;font-size:13px;cursor:pointer}
  nav button.ativa{color:#fff;border-color:var(--vermelho);
    box-shadow:0 0 16px rgba(230,57,70,.35) inset}
  h1{font-size:30px;margin:26px 0 6px;font-weight:600}
  h1 span{color:var(--vermelho)}
  .sub{color:var(--muted);font-size:14px;max-width:640px;line-height:1.6}
  .painel{background:rgba(13,13,16,.88);border:1px solid var(--borda);border-radius:24px;
    padding:26px;margin-top:20px}
  .painel h2{font-size:13px;letter-spacing:2px;text-transform:uppercase;color:var(--muted);
    margin-bottom:18px}
  .bits{display:flex;gap:10px;flex-wrap:wrap}
  .bit{flex:1;min-width:78px;background:#101014;border:1px solid var(--borda);
    border-radius:18px;padding:16px 6px 12px;text-align:center;cursor:pointer;color:#3d3d46;
    transition:all .18s ease;font-family:ui-monospace,Menlo,Consolas,monospace}
  .bit .digito{font-size:56px;font-weight:bold;line-height:1;display:block}
  .bit .peso{font-size:12px;color:var(--muted);display:block;margin-top:10px}
  .bit.ligado{color:#fff;border-color:var(--vermelho);
    background:linear-gradient(180deg,rgba(230,57,70,.28),rgba(230,57,70,.06));
    box-shadow:0 0 22px rgba(230,57,70,.4)}
  .bit.ligado .peso{color:#ffb3ba}
  .bit:active{transform:scale(.96)}
  .leituras{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:20px}
  .leitura{border:1px solid var(--borda);border-radius:16px;padding:14px 16px;background:#0a0a0c}
  .leitura .rotulo{font-size:11px;letter-spacing:1.6px;text-transform:uppercase;color:var(--muted)}
  .leitura .valor{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:30px;
    font-weight:bold;margin-top:5px;word-break:break-all}
  .leitura .valor.vermelho{color:var(--vermelho);text-shadow:0 0 18px rgba(230,57,70,.5)}
  .grade{display:grid;grid-template-columns:1fr 1fr;gap:20px}
  @media(max-width:820px){.grade{grid-template-columns:1fr}.bit .digito{font-size:40px}}
  input[type=text]{width:100%;background:#0a0a0c;border:1px solid var(--borda);color:var(--texto);
    border-radius:999px;padding:11px 18px;font-size:15px;outline:none}
  input[type=text]:focus{border-color:var(--vermelho)}
  .bytes{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:13px;line-height:2;
    color:var(--muted);margin-top:14px;word-break:break-all}
  .bytes b{color:#fff}.bytes .vermelho{color:var(--vermelho)}
  .cor-linha{display:flex;gap:16px;align-items:center}
  input[type=color]{width:74px;height:74px;border:1px solid var(--borda);border-radius:18px;
    background:none;cursor:pointer;padding:4px}
  .canais{flex:1}
  .canal{margin-bottom:11px;font-family:ui-monospace,Menlo,Consolas,monospace;font-size:12px;
    color:var(--muted)}
  .canal b{color:#fff;float:right}
  .trilho{height:8px;border-radius:5px;background:#1b1b20;margin-top:5px;overflow:hidden}
  .preench{height:100%;border-radius:5px;transition:width .25s ease}
  .ops{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:14px;line-height:2.1;
    color:var(--muted)}
  .ops b{color:#fff}.ops .vermelho{color:var(--vermelho)}
  footer{color:#55555e;font-size:12px;margin-top:22px}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <span class="pilula"><i></i>ARA 104 · BITS &amp; BYTES</span>
    <nav id="nav">
      <button class="ativa">Número</button><button>Texto</button>
      <button>Imagem</button><button>Operações</button>
    </nav>
  </header>

  <h1>Tudo é <span>zero e um</span>.</h1>
  <p class="sub">Como o computador representa números, texto e imagens — só com bits.
    Clique nos bits para ligar e desligar e veja decimal, hexadecimal e caractere
    mudarem ao vivo. Um byte são 8 bits: 256 combinações.</p>

  <section class="painel" id="secao-numero">
    <h2>Um byte clicável — clique para ligar/desligar</h2>
    <div class="bits" id="bits"></div>
    <div class="leituras">
      <div class="leitura"><div class="rotulo">Decimal</div><div class="valor vermelho" id="decimal">42</div></div>
      <div class="leitura"><div class="rotulo">Hexadecimal</div><div class="valor" id="hex">0x2A</div></div>
      <div class="leitura"><div class="rotulo">Octal</div><div class="valor" id="octal">0o52</div></div>
      <div class="leitura"><div class="rotulo">Caractere ASCII</div><div class="valor" id="caractere">*</div></div>
      <div class="leitura"><div class="rotulo">Bits ligados</div><div class="valor" id="ligados">3 / 8</div></div>
    </div>
    <p class="bytes" id="explicacao"></p>
  </section>

  <div class="grade">
    <section class="painel" id="secao-texto">
      <h2>Texto vira bytes (UTF-8)</h2>
      <input type="text" id="texto" value="Oi!" maxlength="24" aria-label="Texto">
      <div class="bytes" id="bytes-texto"></div>
    </section>

    <section class="painel" id="secao-imagem">
      <h2>Imagem vira pixels RGB</h2>
      <div class="cor-linha">
        <input type="color" id="cor" value="#7c3aed" aria-label="Cor">
        <div class="canais" id="canais"></div>
      </div>
      <p class="bytes" id="cor-info"></p>
    </section>
  </div>

  <section class="painel" id="secao-operacoes">
    <h2>Operações bitwise da demo — 12 e 10</h2>
    <div class="ops" id="ops">carregando…</div>
  </section>

  <footer>ARA 104 roda só na sua máquina, em 127.0.0.1:1040: sem nuvem, sem telemetria.
    API: GET /api/health · GET /api/demo · POST /api/analisar</footer>
</div>

<script>
const $=id=>document.getElementById(id);
let valor=42; // a demo: 0010 1010

document.querySelectorAll("#nav button").forEach(b=>b.onclick=()=>{
  document.querySelectorAll("#nav button").forEach(x=>x.classList.remove("ativa"));
  b.classList.add("ativa");
  const alvo={"Número":"secao-numero","Texto":"secao-texto","Imagem":"secao-imagem",
    "Operações":"secao-operacoes"}[b.textContent];
  if(alvo)$(alvo).scrollIntoView({behavior:"smooth",block:"center"});
});

function desenharBits(){
  let html="",ligados=0,parcelas=[];
  for(let pos=7;pos>=0;pos--){
    const ligado=(valor>>pos)&1, peso=1<<pos;
    if(ligado){ligados++;parcelas.push(peso)}
    html+='<button class="bit'+(ligado?" ligado":"")+'" data-pos="'+pos+'" '+
      'aria-label="bit de peso '+peso+'"><span class="digito">'+ligado+'</span>'+
      '<span class="peso">peso '+peso+'</span></button>';
  }
  $("bits").innerHTML=html;
  document.querySelectorAll(".bit").forEach(b=>b.onclick=()=>{
    valor^=(1<<Number(b.dataset.pos));desenharBits();
  });
  $("decimal").textContent=valor;
  $("hex").textContent="0x"+valor.toString(16).toUpperCase().padStart(2,"0");
  $("octal").textContent="0o"+valor.toString(8);
  $("caractere").textContent=(valor>=32&&valor<127)?String.fromCharCode(valor):"—";
  $("ligados").textContent=ligados+" / 8";
  $("explicacao").innerHTML=parcelas.length
    ?"os bits ligados somam <b>"+parcelas.join(" + ")+" = "+valor+"</b> — é assim que "+
     "o byte guarda o número."
    :"nenhum bit ligado: o byte vale <b>zero</b>.";
}

function desenharTexto(){
  const texto=$("texto").value;
  const bytes=new TextEncoder().encode(texto);
  let html="<b>"+[...texto].length+" caractere(s) · "+bytes.length+" byte(s) · "+
    (bytes.length*8)+" bits</b><br>";
  for(const b of bytes){
    const bin=b.toString(2).padStart(8,"0");
    const ch=(b>=32&&b<127)?" '"+String.fromCharCode(b)+"'":"";
    html+='<span class="vermelho">'+bin.slice(0,4)+" "+bin.slice(4)+"</span> = "+
      b+" = 0x"+b.toString(16).toUpperCase().padStart(2,"0")+ch+"<br>";
  }
  $("bytes-texto").innerHTML=html||"digite algo…";
}

function desenharCor(){
  const hex=$("cor").value.toUpperCase();
  const canais=[["vermelho (R)",parseInt(hex.slice(1,3),16),"#e63946"],
                ["verde (G)",parseInt(hex.slice(3,5),16),"#2ec4b6"],
                ["azul (B)",parseInt(hex.slice(5,7),16),"#4361ee"]];
  $("canais").innerHTML=canais.map(([nome,v,cor])=>
    '<div class="canal">'+nome+" · "+v.toString(2).padStart(8,"0")+"<b>"+v+"</b>"+
    '<div class="trilho"><div class="preench" style="width:'+(v/255*100)+
    '%;background:'+cor+'"></div></div></div>').join("");
  const ligados=canais.reduce((s,[,v])=>s+v.toString(2).split("1").length-1,0);
  $("cor-info").innerHTML="um pixel <b>"+hex+"</b> são 3 bytes = <b>24 bits</b> ("+
    ligados+" ligados). Uma foto de 12 megapixels, sem compressão: 36 milhões de bytes.";
}

$("texto").addEventListener("input",desenharTexto);
$("cor").addEventListener("input",desenharCor);
desenharBits();desenharTexto();desenharCor();

fetch("/api/demo").then(r=>r.json()).then(d=>{
  valor=d.numero.decimal;desenharBits();
  $("texto").value=d.texto.texto;desenharTexto();
  $("cor").value=d.cor.hex.toLowerCase();desenharCor();
  const o=d.operacoes;
  $("ops").innerHTML=
    "a = <b>"+o.a_binario+"</b> ("+o.a+") &nbsp; b = <b>"+o.b_binario+"</b> ("+o.b+")<br>"+
    "a <span class='vermelho'>AND</span> b = <b>"+o.and+"</b> · "+
    "a <span class='vermelho'>OR</span> b = <b>"+o.or+"</b> · "+
    "a <span class='vermelho'>XOR</span> b = <b>"+o.xor+"</b><br>"+
    "<span class='vermelho'>NOT</span> a (8 bits) = <b>"+o.not_a_8bits+"</b> · "+
    "a &lt;&lt; 1 = <b>"+o.a_desloca_esquerda_1+"</b> (×2) · "+
    "a &gt;&gt; 1 = <b>"+o.a_desloca_direita_1+"</b> (÷2)";
}).catch(()=>{$("ops").textContent="Não consegui ler /api/demo; os bits seguem clicáveis."});
</script>
</body>
</html>
`
