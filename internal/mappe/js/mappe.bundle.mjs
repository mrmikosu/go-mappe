// src/lib/url-safety.ts
function normalizeExternalUrl(raw) {
  if (raw === null || raw === void 0) return { ok: true, value: null };
  const s = String(raw).trim();
  if (!s) return { ok: true, value: null };
  const withScheme = /^[a-zA-Z][a-zA-Z\d+\-.]*:/.test(s) ? s : `https://${s}`;
  try {
    const parsed = new URL(withScheme);
    if (parsed.protocol !== "https:" && parsed.protocol !== "http:") {
      return { ok: false, error: "Nur http:// oder https:// Links erlaubt." };
    }
    return { ok: true, value: parsed.toString() };
  } catch {
    return { ok: false, error: "Ung\xFCltige URL." };
  }
}
function safeHref(raw) {
  const res = normalizeExternalUrl(raw);
  return res.ok ? res.value : null;
}

// src/lib/mappe.ts
var PUBLISH_TEMPLATES = [
  "classic",
  "modern",
  "dark",
  "folio",
  "stage",
  "nord",
  "mono"
];
var SECTION_IDS = [
  "header",
  "photo",
  "bio",
  "skills",
  "career",
  "references",
  "video",
  "documents",
  "contact"
];
var DEFAULT_SECTIONS = SECTION_IDS.map((id) => ({
  id,
  enabled: true
}));
function isPublishTemplate(v) {
  return typeof v === "string" && PUBLISH_TEMPLATES.includes(v);
}
function parseSectionsJson(raw) {
  if (!raw) return DEFAULT_SECTIONS.map((s) => ({ ...s }));
  try {
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return DEFAULT_SECTIONS.map((s) => ({ ...s }));
    const seen = /* @__PURE__ */ new Set();
    const out = [];
    for (const item of parsed) {
      if (!item || typeof item !== "object") continue;
      const id = item.id;
      const enabled = item.enabled;
      if (typeof id !== "string" || !SECTION_IDS.includes(id)) continue;
      if (seen.has(id)) continue;
      seen.add(id);
      out.push({ id, enabled: Boolean(enabled) });
    }
    for (const id of SECTION_IDS) {
      if (!seen.has(id)) {
        if (id === "skills") {
          const bioIdx = out.findIndex((s) => s.id === "bio");
          if (bioIdx >= 0) {
            out.splice(bioIdx + 1, 0, { id, enabled: true });
            continue;
          }
        }
        if (id === "references") {
          const careerIdx = out.findIndex((s) => s.id === "career");
          if (careerIdx >= 0) {
            out.splice(careerIdx + 1, 0, { id, enabled: true });
            continue;
          }
        }
        out.push({ id, enabled: true });
      }
    }
    return out;
  } catch {
    return DEFAULT_SECTIONS.map((s) => ({ ...s }));
  }
}
function normalizeSections(input) {
  if (!Array.isArray(input)) return null;
  const seen = /* @__PURE__ */ new Set();
  const out = [];
  for (const item of input) {
    if (!item || typeof item !== "object") return null;
    const id = item.id;
    const enabled = item.enabled;
    if (typeof id !== "string" || !SECTION_IDS.includes(id)) return null;
    if (typeof enabled !== "boolean") return null;
    if (seen.has(id)) return null;
    seen.add(id);
    out.push({ id, enabled });
  }
  for (const id of SECTION_IDS) {
    if (!seen.has(id)) out.push({ id, enabled: true });
  }
  return out;
}
function esc(s) {
  return String(s ?? "").replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");
}
function nl2br(s) {
  return esc(s).replaceAll("\n", "<br/>");
}
function on(sections, id) {
  return sections.find((s) => s.id === id)?.enabled ?? true;
}
function enabledOrder(sections) {
  return sections.filter((s) => s.enabled).map((s) => s.id);
}
function isHeroEmbeddedPhoto(sections, hasPhoto) {
  if (!hasPhoto) return false;
  const order = enabledOrder(sections);
  const hIdx = order.indexOf("header");
  const pIdx = order.indexOf("photo");
  return hIdx >= 0 && pIdx === hIdx + 1;
}
function fmtDatePart(raw) {
  const s = (raw ?? "").trim();
  if (!s) return "";
  const m = s.match(/^(\d{4})(?:-(\d{1,2}))?/);
  if (!m) return s;
  const year = m[1];
  const month = m[2] ? m[2].padStart(2, "0") : null;
  return month ? `${month}/${year}` : year;
}
function fmtPeriod(start, end, isCurrent) {
  const s = fmtDatePart(start);
  if (isCurrent) return s ? `${s} \u2014 heute` : "heute";
  const e = fmtDatePart(end);
  if (s && e) return `${s} \u2014 ${e}`;
  return s || e || "";
}
function fmtBytes(bytes) {
  if (!bytes || bytes <= 0) return "";
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1).replace(".", ",")} MB`;
}
function bioParts(snapshot) {
  const raw = (snapshot.shortBio ?? "").trim();
  const paras = raw.split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean);
  const firstSentence = (paras[0] ?? "").split(/(?<=[.!?])\s+/)[0] ?? "";
  const headline = (snapshot.headline ?? "").trim();
  const heroLead = headline || firstSentence;
  const heroIntro = headline && paras[0] ? paras[0] : "";
  const bioBody = headline && paras.length > 1 ? paras.slice(1).join("\n\n") : raw;
  const quoteMatch = raw.match(/[„"]([^„"]{12,140})[“"]/);
  const quote = (snapshot.claimQuote ?? "").trim() || quoteMatch?.[1] || "";
  return { heroLead, heroIntro, bioBody, quote };
}
function phoneHref(phone) {
  const clean = phone.replace(/[^\d+]/g, "");
  return `tel:${clean || phone}`;
}
function headMeta(snapshot, token, appUrl, preview) {
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const desc = (snapshot.headline || (snapshot.shortBio ?? "").replace(/\s+/g, " ").trim().slice(0, 155) || `Digitale Bewerbungsmappe von ${name}`).trim();
  const baseUrl = (appUrl ?? "").replace(/\/$/, "");
  const pageUrl = baseUrl && token ? `${baseUrl}/m/${token}` : "";
  const ogImg = !preview && snapshot.hasPhoto && baseUrl ? `<meta property="og:image" content="${esc(`${baseUrl}/m/${token}/photo`)}"/>` : "";
  const ogUrl = pageUrl ? `<meta property="og:url" content="${esc(pageUrl)}"/>` : "";
  return `<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width,initial-scale=1"/>
<meta name="robots" content="noindex,nofollow,noarchive"/>
<meta name="description" content="${esc(desc)}"/>
<meta property="og:type" content="profile"/>
<meta property="og:site_name" content="Mappenwerk"/>
<meta property="og:title" content="${esc(name)} \u2013 Bewerbungsmappe"/>
<meta property="og:description" content="${esc(desc)}"/>
${ogUrl}
${ogImg}
<title>${esc(name)} \u2013 Bewerbungsmappe</title>`;
}
function mappeFooterHtml(name, templateLabel, appUrl) {
  const base = (appUrl ?? "").replace(/\/$/, "");
  const privacyHref = base ? `${base}/datenschutz` : "/datenschutz";
  return `<footer><span>${esc(name)}</span><span>Bewerbungsmappe \xB7 ${esc(templateLabel)}</span></footer>
<p class="privacy-note">Beim \xD6ffnen kann Mappenwerk den Besuch und die aktive Verweildauer mit einer Sitzungskennung erfassen. <a href="${esc(privacyHref)}">Datenschutz</a></p>`;
}
function printButtonHtml(className = "btn") {
  return `<button type="button" class="${className} no-print" onclick="window.print()">Drucken</button>`;
}
function anchorNavHtml(snapshot, extras) {
  const bioBody = extras?.bioBody ?? (snapshot.shortBio ?? "").trim();
  const hasSkills = extras?.hasSkills ?? Boolean(snapshot.skills?.length);
  const hasDocs = extras?.hasDocs ?? snapshot.documents.length > 0;
  const navItems = {
    bio: bioBody ? `<a href="#profil">Profil</a>` : "",
    skills: hasSkills ? `<a href="#kompetenzen">Kompetenzen</a>` : "",
    career: `<a href="#weg">Werdegang</a>`,
    references: (snapshot.references?.length ?? 0) > 0 ? `<a href="#referenzen">Referenzen</a>` : "",
    video: snapshot.hasVideo ? `<a href="#video">Video</a>` : "",
    documents: hasDocs ? `<a href="#dokumente">Unterlagen</a>` : "",
    contact: `<a href="#kontakt">Kontakt</a>`
  };
  return enabledOrder(snapshot.sections).map((id) => navItems[id] ?? "").filter(Boolean).join("");
}
var SHARED_BASE = `
*{box-sizing:border-box}
html{scroll-behavior:smooth}
img,video{max-width:100%;display:block}
a{color:inherit;text-decoration:none}
:focus-visible{outline:2px solid currentColor;outline-offset:3px;border-radius:2px}
.mail,.phone-link{overflow-wrap:anywhere;word-break:break-word}
.copy-btn{display:inline-flex;align-items:center;gap:6px;margin-left:10px;padding:6px 11px;font:600 11px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.04em;border:1px solid currentColor;background:transparent;color:inherit;border-radius:999px;cursor:pointer;opacity:.82;vertical-align:middle;transition:opacity .15s}
.copy-btn:hover{opacity:1}
.contact-line{display:flex;flex-wrap:wrap;align-items:center;gap:8px 12px;margin:12px 0}
.skills-grid{display:flex;flex-wrap:wrap;gap:10px;margin-top:20px}
.skill-chip{display:inline-flex;align-items:center;padding:8px 14px;border-radius:999px;font-size:13px;font-weight:600;border:1px solid var(--line,rgba(127,127,127,.35))}
.doc-grid{display:grid;gap:12px;margin-top:24px;max-width:820px}
.doc-item{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:12px;padding:16px 18px;border:1px solid var(--line,rgba(127,127,127,.28));border-radius:6px}
.doc-meta{min-width:0}
.doc-title{font-weight:700;font-size:15px;margin:0}
.doc-size{font:500 11px ui-monospace,SFMono-Regular,Menlo,monospace;opacity:.75;margin:4px 0 0;letter-spacing:.05em}
.doc-btns{display:flex;flex-wrap:wrap;gap:8px}
.career-badges{display:flex;flex-wrap:wrap;gap:6px;margin:0 0 8px}
.career-badges span{font-size:10px;letter-spacing:.08em;text-transform:uppercase;border:1px solid var(--line,rgba(127,127,127,.4));padding:2px 8px;border-radius:999px}
.career-loc{font-size:12px;opacity:.78;margin:0 0 8px}
.entry.is-featured,.act.is-featured,.row.is-featured{border-left:3px solid var(--accent,var(--lime,#2f6fed));padding-left:16px}
.entry.is-degree h3,.act.is-degree h3,.skill-card.is-degree h3,.row.is-degree h3{text-decoration:underline;text-underline-offset:4px}
.standalone-photo{padding:56px 8vw;border-bottom:1px solid var(--line,rgba(127,127,127,.2))}
.standalone-photo img{width:min(100%,340px);aspect-ratio:1;object-fit:cover;border-radius:8px}
.privacy-note{padding:0 8vw 28px;font:500 11px/1.5 ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;letter-spacing:.02em;opacity:.72;max-width:72ch}
.privacy-note a{text-decoration:underline;text-underline-offset:2px}
@media(prefers-reduced-motion:reduce){*,*::before,*::after{animation:none!important;transition:none!important;scroll-behavior:auto!important}}
@media print{
  *{-webkit-print-color-adjust:exact;print-color-adjust:exact}
  html,body{background:#fff!important;color:#111!important;font-size:11pt!important}
  .topbar,.no-print,.copy-btn,video,.video-band,.crt,.crt-overlay,.orb,.spot,.blob,.panel-art,.rule-art,.signal,.ascii,.actions,.doc-btns{display:none!important}
  .hero,.contact,.contact-block,.block,.section,.sec,.band,.side,.main,.grid-sec,.skills-block{background:#fff!important;color:#111!important;padding:18pt 0!important;min-height:0!important;border-color:#d4d4d8!important;position:static!important}
  .shell{display:block!important}
  .hero-grid,.hero-row,.hero-inner,.section,.grid-sec,.contact{display:block!important}
  .hero-photo,.photo{max-width:120pt!important;margin:10pt 0!important;border:1px solid #d4d4d8!important}
  .skill-card{background:#f8f8f8!important;color:#111!important;border:1px solid #d4d4d8!important;min-height:0!important}
  .skill-card p,.skill-card .role,.intro,.copy,.bodycopy,.eyebrow,.section-no,time,.when,.role,.meta,.lead{color:#333!important}
  h1,h2,h3,.mail,.phone-link{color:#111!important}
  h1{font-size:24pt!important}h2{font-size:16pt!important}
  .entry,.act,.skill-card,.row,.doc-item,section{break-inside:avoid;page-break-inside:avoid}
  .network-link{border:1px solid #d4d4d8!important;color:#111!important;background:#fff!important}
  .network-link::after{content:" (" attr(href) ")";font-size:9pt;color:#444}
}
`;
function clientScripts(token, preview, includeCrt) {
  const copyScript = `<script>
(function(){
  document.addEventListener('click',function(e){
    var btn=e.target&&e.target.closest?e.target.closest('[data-copy]'):null;
    if(!btn)return;
    var val=btn.getAttribute('data-copy')||'';
    if(!val)return;
    var orig=btn.textContent;
    function done(){btn.textContent='Kopiert \u2713';setTimeout(function(){btn.textContent=orig;},1600);}
    if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(val).then(done).catch(function(){});}
  });
})();
</script>`;
  if (preview) return `${copyScript}${includeCrt ? crtScript() : ""}`;
  return `${copyScript}<script>
(function(){
  var token=${JSON.stringify(token)};
  var qr=new URLSearchParams(location.search).get('qr')||'';
  if(qr){
    document.querySelectorAll('a[data-doc-link]').forEach(function(a){
      try{var u=new URL(a.getAttribute('href'),location.origin);u.searchParams.set('qr',qr);a.setAttribute('href',u.pathname+u.search);}catch(_){}
    });
  }
  function makeId(){
    try{if(window.crypto&&crypto.randomUUID)return crypto.randomUUID().replace(/-/g,'');}catch(_){}
    return (Date.now().toString(36)+Math.random().toString(36).slice(2,12));
  }
  var visitor='';
  try{visitor=sessionStorage.getItem('bp_v')||'';if(!visitor){visitor=makeId();sessionStorage.setItem('bp_v',visitor);}}catch(_){visitor=makeId();}
  var last=Date.now(),lastActive=Date.now(),visible=document.visibilityState==='visible',endedSent=false;
  var IDLE_MS=120000;
  function markActivity(){lastActive=Date.now();}
  ['mousemove','keydown','scroll','touchstart','pointerdown'].forEach(function(ev){window.addEventListener(ev,markActivity,{passive:true});});
  function send(delta,ended,useBeacon){
    var clean=Math.max(0,Math.min(60000,Math.round(delta||0)));
    if(!ended&&clean<250)return;
    var payload=JSON.stringify({publicationToken:token,visitorSession:visitor,eventId:makeId(),activeMsDelta:clean,qrToken:qr||null,ended:!!ended});
    if(useBeacon&&navigator.sendBeacon){
      try{if(navigator.sendBeacon('/api/dwell',new Blob([payload],{type:'application/json'})))return;}catch(_){}
    }
    try{fetch('/api/dwell',{method:'POST',headers:{'content-type':'application/json'},body:payload,keepalive:true}).catch(function(){});}catch(_){}
  }
  function activeDelta(now){
    if(!visible)return 0;
    if(now-lastActive>IDLE_MS)return 0;
    return Math.max(0,now-last);
  }
  setInterval(function(){
    var n=Date.now();
    var d=activeDelta(n);
    last=n;
    if(d>0)send(d,false,false);
  },15000);
  document.addEventListener('visibilitychange',function(){
    var n=Date.now();
    if(document.visibilityState==='hidden'){
      var d=activeDelta(n);
      visible=false;
      last=n;
      send(d,false,true);
    }else{
      visible=true;
      last=n;
      lastActive=n;
      endedSent=false;
    }
  });
  window.addEventListener('pagehide',function(){
    if(endedSent)return;
    endedSent=true;
    var n=Date.now();
    var d=visible?activeDelta(n):0;
    last=n;
    send(d,true,true);
  });
  window.addEventListener('pageshow',function(ev){
    if(ev.persisted){visible=document.visibilityState==='visible';last=Date.now();lastActive=Date.now();endedSent=false;}
  });
})();
</script>${includeCrt ? crtScript() : ""}`;
}
function crtScript() {
  return `<script>
(function(){
  var CHANNELS=[
    {id:'0',name:'KLAR',label:'CH 01 · KLAR'},
    {id:'1',name:'RETRO',label:'CH 02 · RETRO'},
    {id:'2',name:'MONO',label:'CH 03 · MONO'},
    {id:'3',name:'PHOSPHOR',label:'CH 04 · PHOSPHOR'}
  ];
  function fmtTime(s){
    if(!isFinite(s)||s<0)return '0:00';
    var t=Math.floor(s),m=Math.floor(t/60),sec=t%60;
    return m+':'+(sec<10?'0':'')+sec;
  }
  function wire(stage){
    var root=stage.querySelector('[data-crt]');
    if(!root)return;
    var video=root.querySelector('.crt-video');
    var startBtn=root.querySelector('[data-crt-start]');
    var playBtn=root.querySelector('[data-crt-play]');
    var muteBtn=root.querySelector('[data-crt-mute]');
    var powerBtn=root.querySelector('[data-crt-power]');
    var chBtn=root.querySelector('[data-crt-ch]');
    var chLabel=root.querySelector('[data-crt-ch-label]');
    var pipBtn=root.querySelector('[data-crt-pip]');
    var zoomBtn=root.querySelector('[data-crt-zoom]');
    var dockBackBtn=stage.querySelector('[data-crt-dock-back]');
    var seek=root.querySelector('[data-crt-seek]');
    var timeEl=root.querySelector('[data-crt-time]');
    var durEl=root.querySelector('[data-crt-dur]');
    var osd=root.querySelector('[data-crt-osd]');
    var led=root.querySelector('[data-crt-led]');
    var screen=root.querySelector('.crt-screen');
    if(!video)return;

    var chIdx=0;
    var osdTimer=null;
    var fxTimer=null;
    var powered=false;
    var seeking=false;
    var hasSrc=!!(video.getAttribute('src')&&video.getAttribute('src').trim());

    function showOsd(text){
      if(!osd)return;
      osd.textContent=text;
      osd.classList.add('is-visible');
      clearTimeout(osdTimer);
      osdTimer=setTimeout(function(){osd.classList.remove('is-visible');},1800);
    }
    function flashStatic(){
      root.classList.add('is-static');
      clearTimeout(fxTimer);
      fxTimer=setTimeout(function(){root.classList.remove('is-static');},230);
    }
    function syncUi(){
      var playing=!video.paused&&!video.ended;
      root.classList.toggle('is-on',powered);
      root.classList.toggle('is-playing',playing);
      root.classList.toggle('is-muted',!!video.muted);
      if(led)led.classList.toggle('is-on',powered);
      if(playBtn){
        playBtn.textContent=playing?'\u275A\u275A':'\u25B6';
        playBtn.setAttribute('aria-label',playing?'Pause':'Abspielen');
        playBtn.title=playing?'Pause':'Abspielen';
      }
      if(muteBtn){
        muteBtn.textContent=video.muted?'TON AUS':'TON';
        muteBtn.setAttribute('aria-label',video.muted?'Ton einschalten':'Ton ausschalten');
      }
      if(timeEl){
        var cur=fmtTime(video.currentTime);
        var tot=isFinite(video.duration)&&video.duration>0?fmtTime(video.duration):'';
        timeEl.textContent=tot?(cur+' / '+tot):cur;
      }
      if(seek&&!seeking&&isFinite(video.duration)&&video.duration>0){
        seek.value=String(Math.round((video.currentTime/video.duration)*1000));
      }
    }
    function powerOnAndPlay(){
      if(!hasSrc){
        powered=true;
        root.classList.add('is-on');
        flashStatic();
        showOsd('VORSCHAU · BEREIT');
        syncUi();
        return;
      }
      if(!powered){
        powered=true;
        root.classList.add('is-on','is-booting');
        setTimeout(function(){root.classList.remove('is-booting');},460);
        flashStatic();
      }
      var p=video.play();
      showOsd(CHANNELS[chIdx].label+' · \u25B6 PLAY');
      syncUi();
      if(p&&p.catch)p.catch(function(){syncUi();});
    }
    function powerOff(){
      video.pause();
      powered=false;
      root.classList.add('is-shutoff');
      setTimeout(function(){root.classList.remove('is-shutoff');},300);
      showOsd('STANDBY');
      syncUi();
    }
    function togglePlay(){
      if(!powered||video.paused||video.ended){powerOnAndPlay();}
      else{video.pause();showOsd('\u275A\u275A PAUSE');syncUi();}
    }
    function cycleChannel(){
      chIdx=(chIdx+1)%CHANNELS.length;
      var ch=CHANNELS[chIdx];
      root.setAttribute('data-ch',ch.id);
      if(chBtn)chBtn.style.setProperty('--knob-deg',(chIdx*48-48)+'deg');
      if(chLabel)chLabel.textContent=ch.name;
      flashStatic();
      showOsd(ch.label);
    }
    function togglePip(force){
      var next=typeof force==='boolean'?force:!root.classList.contains('is-pip');
      if(next)root.classList.remove('is-theater');
      root.classList.toggle('is-pip',next);
      stage.classList.toggle('has-pip',next);
      if(pipBtn)pipBtn.classList.toggle('is-active',next);
      showOsd(next?'MINI-TV':'TV IM TEXT');
    }
    function toggleTheater(force){
      var next=typeof force==='boolean'?force:!root.classList.contains('is-theater');
      if(next){
        root.classList.remove('is-pip');
        stage.classList.remove('has-pip');
        if(pipBtn)pipBtn.classList.remove('is-active');
      }
      root.classList.toggle('is-theater',next);
      if(zoomBtn)zoomBtn.classList.toggle('is-active',next);
      showOsd(next?'KINO-MODUS':'NORMAL');
    }

    video.addEventListener('loadedmetadata',function(){
      if(durEl&&isFinite(video.duration)&&video.duration>0){
        durEl.textContent=fmtTime(video.duration);
        durEl.hidden=false;
      }
      syncUi();
    });
    video.addEventListener('timeupdate',syncUi);
    video.addEventListener('play',function(){powered=true;syncUi();});
    video.addEventListener('pause',syncUi);
    video.addEventListener('volumechange',syncUi);
    video.addEventListener('ended',function(){
      showOsd('ENDE');
      syncUi();
    });

    if(startBtn)startBtn.addEventListener('click',function(e){e.stopPropagation();powerOnAndPlay();});
    if(playBtn)playBtn.addEventListener('click',togglePlay);
    if(powerBtn)powerBtn.addEventListener('click',function(){if(powered)powerOff();else powerOnAndPlay();});
    if(muteBtn)muteBtn.addEventListener('click',function(){
      video.muted=!video.muted;
      showOsd(video.muted?'TON AUS':'TON AN');
      syncUi();
    });
    if(chBtn)chBtn.addEventListener('click',cycleChannel);
    if(pipBtn)pipBtn.addEventListener('click',function(){togglePip();});
    if(dockBackBtn)dockBackBtn.addEventListener('click',function(){togglePip(false);});
    if(zoomBtn)zoomBtn.addEventListener('click',function(){toggleTheater();});
    if(screen)screen.addEventListener('click',function(e){
      if(e.target.closest('button,input'))return;
      togglePlay();
    });
    if(seek){
      seek.addEventListener('input',function(){
        seeking=true;
        if(isFinite(video.duration)&&video.duration>0){
          video.currentTime=(Number(seek.value)/1000)*video.duration;
          syncUi();
        }
      });
      seek.addEventListener('change',function(){seeking=false;});
    }
    document.addEventListener('keydown',function(e){
      if(e.key==='Escape'&&root.classList.contains('is-theater'))toggleTheater(false);
    });
    root.addEventListener('click',function(e){
      if(root.classList.contains('is-theater')&&e.target===root)toggleTheater(false);
    });
    syncUi();
  }
  document.querySelectorAll('[data-crt-stage]').forEach(wire);
})();
</script>`;
}
function photoHtml(snapshot, token, preview, className) {
  if (!snapshot.hasPhoto) return "";
  const src = preview ? "data:image/svg+xml," + encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" width="400" height="400"><rect fill="#17202b" width="400" height="400"/><text x="50%" y="50%" fill="#d8f36a" text-anchor="middle" dy=".3em" font-family="sans-serif" font-size="28">Bewerbungsfoto</text></svg>`
  ) : `/m/${token}/photo`;
  return `<img class="${className}" src="${esc(src)}" alt="Profilfoto von ${esc(snapshot.firstName)} ${esc(snapshot.lastName)}" width="360" height="360" loading="lazy"/>`;
}
function quickDocButtons(docs, className = "button primary") {
  if (!docs.length) return "";
  return docs.slice(0, 2).map(
    (d) => `<a class="${className}" data-doc-link href="${esc(d.href)}" target="_blank" rel="noopener noreferrer">${esc(d.title)} \u2197</a>`
  ).join("");
}
function documentsListHtml(docs, primaryBtnClass = "button primary", secondaryBtnClass = "button secondary") {
  if (!docs.length) return "";
  return `<div class="doc-grid">${docs.map((d) => {
    const sz = fmtBytes(d.sizeBytes);
    const dlHref = d.href.startsWith("#") ? d.href : `${d.href}?download=1`;
    return `<article class="doc-item">
        <div class="doc-meta">
          <p class="doc-title">${esc(d.title)}</p>
          <p class="doc-size">PDF${sz ? ` \xB7 ${esc(sz)}` : ""}</p>
        </div>
        <div class="doc-btns">
          <a class="${primaryBtnClass}" data-doc-link href="${esc(d.href)}" target="_blank" rel="noopener noreferrer">Ansehen \u2197</a>
          <a class="${secondaryBtnClass}" data-doc-link href="${esc(dlHref)}">Download \u2193</a>
        </div>
      </article>`;
  }).join("")}</div>`;
}
function vcardButtonHtml(token, preview, className) {
  if (preview) {
    return `<span class="${className} no-print" aria-disabled="true">Kontakt speichern (vCard)</span>`;
  }
  return `<a class="${className} no-print" href="/m/${esc(token)}/vcard">Kontakt speichern (.vcf) \u2193</a>`;
}
function contactDetailsHtml(snapshot, token, preview, vcardClass) {
  const emailRow = `<div class="contact-line"><a class="mail" href="mailto:${esc(snapshot.email)}">${esc(snapshot.email)} \u2197</a><button type="button" class="copy-btn no-print" data-copy="${esc(snapshot.email)}">Kopieren</button></div>`;
  const phoneRow = snapshot.phone ? `<div class="contact-line"><a class="phone-link" href="${esc(phoneHref(snapshot.phone))}">${esc(snapshot.phone)}</a><button type="button" class="copy-btn no-print" data-copy="${esc(snapshot.phone)}">Kopieren</button></div>` : "";
  const locationParts = [
    snapshot.street,
    [snapshot.postalCode, snapshot.city].filter(Boolean).join(" "),
    snapshot.country
  ].filter((p) => Boolean(p && String(p).trim()));
  const locRow = locationParts.length ? `<p class="smallnote" style="margin-top:8px">${esc(locationParts.join(" \xB7 "))}</p>` : "";
  const vcardRow = `<div class="actions" style="margin-top:20px">${vcardButtonHtml(token, preview, vcardClass)}</div>`;
  return `${emailRow}${phoneRow}${locRow}${vcardRow}${networkLinks(snapshot)}`;
}
function videoHtml(snapshot, token, preview) {
  if (!snapshot.hasVideo) return "";
  const useCrt = snapshot.videoCrt !== false;
  if (!useCrt) {
    if (preview) {
      return `<video controls playsinline preload="metadata" data-preview-video src=""></video>`;
    }
    return `<video controls playsinline preload="metadata" src="/m/${esc(token)}/video"></video>`;
  }
  const src = preview ? "" : `/m/${esc(token)}/video`;
  const previewAttr = preview ? ` data-preview-video` : "";
  const standbySub = preview ? "Nach Ver\xF6ffentlichung oder in der App-Vorschau abspielbar" : "Pers\xF6nliche Videovorstellung";
  return `<div class="crt-stage no-print" data-crt-stage>
  <div class="crt-dock-note">
    <span>Video l\xE4uft im Mini-TV unten rechts.</span>
    <button type="button" class="crt-dock-back" data-crt-dock-back>Fernseher zur\xFCckholen</button>
  </div>
  <div class="crt no-print" data-crt data-ch="0">
    <div class="crt-set">
      <div class="crt-antenna" aria-hidden="true">
        <span class="crt-ear crt-ear-l"></span>
        <span class="crt-ear crt-ear-r"></span>
      </div>
      <div class="crt-bezel">
        <div class="crt-screen">
          <video class="crt-video" playsinline preload="metadata"${previewAttr} src="${src}"></video>
          <div class="crt-phosphor" aria-hidden="true"></div>
          <div class="crt-scanlines" aria-hidden="true"></div>
          <div class="crt-static" aria-hidden="true"></div>
          <div class="crt-beam" aria-hidden="true"></div>
          <div class="crt-glass" aria-hidden="true"></div>
          <div class="crt-osd" data-crt-osd aria-live="polite">AV-1 \xB7 KLAR</div>
          <div class="crt-standby">
            <div class="crt-bars" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i></div>
            <div class="crt-standby-inner">
              <span class="crt-av-tag">AV-1 \xB7 VIDEO-BEWERBUNG</span>
              <span class="crt-dur" data-crt-dur hidden>0:00</span>
              <button type="button" class="crt-start" data-crt-start>
                <span class="crt-start-tri" aria-hidden="true">\u25B6</span>
                <span>Einschalten</span>
              </button>
              <small>${standbySub}</small>
            </div>
            <div class="crt-bars crt-bars-bottom" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i></div>
          </div>
        </div>
        <div class="crt-controls">
          <button type="button" class="crt-btn crt-btn-play" data-crt-play aria-label="Abspielen" title="Abspielen">\u25B6</button>
          <input type="range" class="crt-seek" min="0" max="1000" value="0" data-crt-seek aria-label="Videoposition"/>
          <span class="crt-time" data-crt-time>0:00</span>
          <button type="button" class="crt-btn" data-crt-mute aria-label="Ton umschalten" title="Ton an/aus">TON</button>
          <button type="button" class="crt-btn" data-crt-pip aria-label="Mini-TV umschalten" title="Mini-TV unten rechts">PiP</button>
          <button type="button" class="crt-btn" data-crt-zoom aria-label="Kino-Modus umschalten" title="Kino-Modus">\u26F6</button>
        </div>
        <div class="crt-chassis">
          <div class="crt-brand-wrap">
            <button type="button" class="crt-power" data-crt-power aria-label="Fernseher ein-/ausschalten" title="Power">
              <span class="crt-led" data-crt-led aria-hidden="true"></span>
              <span>POWER</span>
            </button>
            <span class="crt-brand" aria-hidden="true">MAPPE \xB7 CRT</span>
          </div>
          <div class="crt-grille" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></div>
          <div class="crt-dials">
            <button type="button" class="crt-knob-wrap" data-crt-ch aria-label="Bildmodus wechseln" title="Kanal / Bildmodus wechseln">
              <span class="crt-knob" aria-hidden="true"></span>
              <span class="crt-knob-meta"><b>CH</b><small data-crt-ch-label>KLAR</small></span>
            </button>
          </div>
        </div>
      </div>
      <div class="crt-neck" aria-hidden="true"></div>
      <div class="crt-stand" aria-hidden="true"></div>
    </div>
  </div>
</div>`;
}
var CRT_CSS = `
.crt-stage{margin-top:24px;max-width:640px;position:relative}
.crt-dock-note{display:none;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;padding:18px 20px;border:1px dashed var(--line,rgba(127,127,127,.4));border-radius:12px;font:500 13px/1.5 ui-monospace,SFMono-Regular,Menlo,monospace}
.crt-stage.has-pip .crt-dock-note{display:flex}
.crt-dock-back{appearance:none;border:1px solid currentColor;background:transparent;color:inherit;border-radius:999px;padding:7px 14px;font:700 11px/1 ui-sans-serif,system-ui,sans-serif;letter-spacing:.04em;cursor:pointer}
.crt-dock-back:hover{opacity:.8}

.crt{width:100%;margin:0;position:relative}
.crt-set{display:flex;flex-direction:column;align-items:center;position:relative;transition:transform .24s ease}
.crt-antenna{position:relative;width:136px;height:28px;margin-bottom:-4px;pointer-events:none;z-index:0}
.crt-ear{position:absolute;bottom:0;left:50%;width:3px;height:36px;background:linear-gradient(90deg,#646b75,#cfd6df,#555c65);border-radius:3px;transform-origin:bottom center}
.crt-ear::after{content:"";position:absolute;top:-5px;left:50%;width:8px;height:8px;transform:translateX(-50%);border-radius:50%;background:radial-gradient(circle at 35% 35%,#fff,#6c747e)}
.crt-ear-l{transform:translateX(-8px) rotate(-32deg)}
.crt-ear-r{transform:translateX(6px) rotate(32deg)}

.crt-bezel{position:relative;z-index:1;width:100%;background:linear-gradient(160deg,#3b3d42 0%,#1f2024 48%,#2b2d32 100%);border-radius:22px 22px 16px 16px;padding:18px 18px 14px;border:1px solid rgba(255,255,255,.12);box-shadow:0 24px 48px rgba(0,0,0,.38),inset 0 1px 0 rgba(255,255,255,.16),inset 0 -3px 0 rgba(0,0,0,.4)}
.crt.is-on .crt-bezel{box-shadow:0 24px 54px rgba(0,0,0,.44),0 0 36px rgba(216,243,106,.12),inset 0 1px 0 rgba(255,255,255,.16),inset 0 -3px 0 rgba(0,0,0,.4)}

.crt-screen{position:relative;aspect-ratio:16/10;background:#040507;border-radius:16px/13px;overflow:hidden;cursor:pointer;box-shadow:inset 0 0 0 4px #0b0c0f,inset 0 0 48px rgba(0,0,0,.85)}
.crt .crt-video{position:relative;z-index:1;width:100%;height:100%;max-width:none;margin:0;border-radius:0;object-fit:contain;background:#040507;display:block;transition:filter .2s ease}
.crt[data-ch="0"] .crt-video{filter:contrast(1.02) saturate(1.04)}
.crt[data-ch="1"] .crt-video{filter:contrast(1.12) saturate(1.24) sepia(.14)}
.crt[data-ch="2"] .crt-video{filter:grayscale(1) contrast(1.22) brightness(1.03)}
.crt[data-ch="3"] .crt-video{filter:grayscale(1) sepia(1) hue-rotate(68deg) saturate(2.1) contrast(1.16)}

.crt-phosphor{position:absolute;inset:0;z-index:2;pointer-events:none;background:repeating-linear-gradient(90deg,rgba(255,0,0,.04) 0 1px,rgba(0,255,0,.04) 1px 2px,rgba(0,120,255,.04) 2px 3px);opacity:.12;transition:opacity .2s ease}
.crt[data-ch="1"] .crt-phosphor,.crt[data-ch="3"] .crt-phosphor{opacity:.3}
.crt-scanlines{position:absolute;inset:0;z-index:3;pointer-events:none;background:repeating-linear-gradient(to bottom,rgba(255,255,255,.05) 0 1px,transparent 1px 3px);opacity:.16;mix-blend-mode:soft-light;transition:opacity .2s ease}
.crt[data-ch="1"] .crt-scanlines,.crt[data-ch="2"] .crt-scanlines{opacity:.38}
.crt[data-ch="3"] .crt-scanlines{opacity:.46}
.crt-glass{position:absolute;inset:0;z-index:4;pointer-events:none;background:radial-gradient(120% 90% at 18% 8%,rgba(255,255,255,.16),transparent 42%),radial-gradient(110% 110% at 50% 50%,transparent 62%,rgba(0,0,0,.48) 100%),linear-gradient(180deg,rgba(255,255,255,.05),transparent 28%)}

.crt-static{position:absolute;inset:0;z-index:5;pointer-events:none;opacity:0;background:repeating-radial-gradient(circle at 20% 30%,rgba(255,255,255,.28) 0 1px,transparent 1px 3px),repeating-linear-gradient(0deg,rgba(255,255,255,.16) 0 2px,rgba(0,0,0,.4) 2px 4px);background-size:14px 14px,100% 6px}
.crt.is-static .crt-static{opacity:.78;animation:crt-snow .08s steps(2) infinite}
@keyframes crt-snow{0%{background-position:0 0,0 0}50%{background-position:7px 4px,0 3px}100%{background-position:2px 9px,0 1px}}

.crt-beam{position:absolute;inset:0;z-index:6;pointer-events:none;opacity:0;background:radial-gradient(ellipse at center,#f4ffd2 0%,rgba(216,243,106,.75) 28%,rgba(12,18,14,.92) 70%)}
.crt.is-booting .crt-beam{animation:crt-boot .45s cubic-bezier(.16,1,.3,1) forwards}
.crt.is-shutoff .crt-beam{animation:crt-off .28s ease-out forwards}
@keyframes crt-boot{0%{opacity:1;transform:scale(.04,.012)}45%{opacity:.95;transform:scale(1,.02)}100%{opacity:0;transform:scale(1,1)}}
@keyframes crt-off{0%{opacity:.9;transform:scale(1,1)}50%{opacity:1;transform:scale(1,.018)}100%{opacity:0;transform:scale(.02,.015)}}

.crt-osd{position:absolute;top:12px;left:14px;z-index:7;pointer-events:none;padding:4px 9px;border-radius:4px;background:rgba(4,12,8,.72);border:1px solid rgba(132,255,144,.32);color:#98ff9e;font:700 11px/1.1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.08em;text-shadow:0 0 8px rgba(120,255,130,.55);opacity:0;transform:translateY(-4px);transition:opacity .2s ease,transform .2s ease}
.crt-osd.is-visible{opacity:1;transform:translateY(0)}

.crt-standby{position:absolute;inset:0;z-index:5;display:flex;flex-direction:column;justify-content:space-between;background:radial-gradient(circle at 50% 45%,#121a20 0%,#06080b 78%);transition:opacity .25s ease}
.crt.is-on .crt-standby{opacity:0;pointer-events:none}
.crt-bars{display:grid;grid-template-columns:repeat(6,1fr);height:7px;opacity:.72}
.crt-bars i:nth-child(1){background:#e5e7eb}.crt-bars i:nth-child(2){background:#facc15}.crt-bars i:nth-child(3){background:#22d3ee}.crt-bars i:nth-child(4){background:#4ade80}.crt-bars i:nth-child(5){background:#e879f9}.crt-bars i:nth-child(6){background:#f87171}
.crt-bars-bottom{opacity:.38;height:4px}
.crt-standby-inner{display:grid;place-items:center;text-align:center;gap:10px;padding:18px;color:#cbd5e1}
.crt-av-tag{font:700 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.16em;color:#d8f36a;opacity:.88}
.crt-dur{font:700 11px/1 ui-monospace,SFMono-Regular,Menlo,monospace;color:#e2e8f0;background:rgba(255,255,255,.08);padding:4px 9px;border-radius:999px}
.crt-standby-inner small{font:500 11px/1.4 ui-monospace,SFMono-Regular,Menlo,monospace;color:#94a3b8;max-width:34ch}
.crt-start{appearance:none;display:inline-flex;align-items:center;gap:9px;border:1px solid rgba(216,243,106,.75);background:linear-gradient(180deg,rgba(24,34,26,.92),rgba(8,14,10,.96));color:#d8f36a;border-radius:999px;padding:11px 20px;font:700 12px/1 ui-sans-serif,system-ui,sans-serif;letter-spacing:.06em;text-transform:uppercase;cursor:pointer;box-shadow:0 8px 24px rgba(0,0,0,.45),0 0 18px rgba(216,243,106,.18);transition:transform .15s ease,box-shadow .15s ease}
.crt-start:hover{transform:translateY(-1px) scale(1.03);box-shadow:0 10px 28px rgba(0,0,0,.55),0 0 24px rgba(216,243,106,.32)}
.crt-start-tri{font-size:11px}

.crt-controls{display:flex;align-items:center;gap:8px;margin-top:10px;padding:6px 8px;border-radius:8px;background:rgba(10,11,14,.62);border:1px solid rgba(255,255,255,.07)}
.crt-btn{appearance:none;border:1px solid rgba(255,255,255,.14);background:rgba(255,255,255,.06);color:#e2e8f0;border-radius:5px;padding:5px 8px;font:700 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.04em;cursor:pointer;flex:0 0 auto;transition:background .14s,border-color .14s,color .14s}
.crt-btn:hover{background:rgba(255,255,255,.14);border-color:rgba(255,255,255,.28)}
.crt-btn.is-active{border-color:#d8f36a;color:#d8f36a;background:rgba(216,243,106,.12)}
.crt-btn-play{min-width:28px;text-align:center}
.crt-seek{flex:1 1 auto;min-width:60px;height:4px;accent-color:#d8f36a;cursor:pointer;margin:0 2px}
.crt-time{font:600 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;color:#94a3b8;white-space:nowrap;flex:0 0 auto}

.crt-chassis{display:flex;align-items:center;justify-content:space-between;gap:14px;margin-top:10px;padding-top:8px;border-top:1px solid rgba(255,255,255,.07)}
.crt-brand-wrap{display:flex;align-items:center;gap:10px;min-width:0}
.crt-power{appearance:none;display:inline-flex;align-items:center;gap:6px;padding:5px 9px;border-radius:999px;border:1px solid rgba(255,255,255,.14);background:rgba(0,0,0,.35);color:rgba(255,255,255,.78);font:700 9px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.1em;cursor:pointer}
.crt-power:hover{border-color:rgba(255,255,255,.32)}
.crt-led{width:8px;height:8px;border-radius:50%;background:#4a1717;box-shadow:inset 0 0 0 1px rgba(0,0,0,.6);transition:background .2s,box-shadow .2s}
.crt-led.is-on{background:#65ff7a;box-shadow:0 0 10px rgba(101,255,122,.9),inset 0 0 0 1px rgba(255,255,255,.35)}
.crt-brand{font:700 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.16em;color:rgba(255,255,255,.46);white-space:nowrap}

.crt-grille{display:flex;align-items:center;gap:4px;flex:1 1 auto;justify-content:center;max-width:140px;opacity:.45}
.crt-grille i{display:block;width:2px;height:14px;border-radius:2px;background:#0a0b0e;box-shadow:1px 0 0 rgba(255,255,255,.12)}

.crt-dials{display:flex;align-items:center;gap:10px;flex:0 0 auto}
.crt-knob-wrap{appearance:none;border:0;background:transparent;padding:0;display:inline-flex;align-items:center;gap:8px;cursor:pointer;color:#cbd5e1}
.crt-knob{width:26px;height:26px;border-radius:50%;position:relative;background:radial-gradient(circle at 35% 30%,#4d5159,#1a1c20 75%);border:1px solid rgba(255,255,255,.18);box-shadow:0 3px 6px rgba(0,0,0,.45),inset 0 1px 0 rgba(255,255,255,.2);transform:rotate(var(--knob-deg,-48deg));transition:transform .22s cubic-bezier(.22,1,.36,1)}
.crt-knob::after{content:"";position:absolute;top:3px;left:50%;width:2px;height:7px;transform:translateX(-50%);border-radius:2px;background:#d8f36a}
.crt-knob-meta{display:flex;flex-direction:column;align-items:flex-start;gap:2px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;line-height:1}
.crt-knob-meta b{font-size:9px;letter-spacing:.12em;color:rgba(255,255,255,.5)}
.crt-knob-meta small{font-size:10px;font-weight:700;color:#d8f36a;letter-spacing:.06em}

.crt-neck{width:26%;height:13px;margin-top:-2px;background:linear-gradient(90deg,#25272b,#474a52,#25272b);border-radius:0 0 4px 4px}
.crt-stand{width:46%;height:11px;background:linear-gradient(180deg,#3a3c42,#18191d);border-radius:0 0 10px 10px;box-shadow:0 8px 18px rgba(0,0,0,.28)}

.crt.is-pip{position:fixed;bottom:18px;right:18px;z-index:85;width:min(330px,calc(100vw - 24px));margin:0}
.crt.is-pip .crt-antenna,.crt.is-pip .crt-neck,.crt.is-pip .crt-stand,.crt.is-pip .crt-grille,.crt.is-pip .crt-brand{display:none}
.crt.is-pip .crt-bezel{padding:11px 11px 9px;border-radius:14px}
.crt.is-pip .crt-controls{gap:5px;padding:5px 6px}
.crt.is-pip .crt-time{display:none}

.crt.is-theater{position:fixed;inset:0;z-index:95;width:100%;max-width:none;margin:0;padding:24px;display:grid;place-items:center;background:rgba(5,7,11,.88);backdrop-filter:blur(8px)}
.crt.is-theater .crt-set{width:min(920px,94vw)}
.crt.is-theater .crt-antenna,.crt.is-theater .crt-neck,.crt.is-theater .crt-stand{display:none}

@media(max-width:640px){
  .crt-bezel{padding:12px 12px 10px}
  .crt-antenna{display:none}
  .crt-brand,.crt-grille{display:none}
  .crt-controls{flex-wrap:wrap}
  .crt-seek{order:10;flex-basis:100%;margin:4px 0 0}
}
`;
function referencesHtml(snapshot, linkClass = "network-link") {
  const refs = snapshot.references ?? [];
  if (!refs.length) return "";
  return `<div class="ref-grid">${refs.map((r) => {
    const href = r.url ? safeHref(r.url) : null;
    const logo = r.hasLogo && r.logoHref ? `<img class="ref-logo" src="${esc(r.logoHref)}" alt="" width="56" height="56" loading="lazy"/>` : `<span class="ref-mark" aria-hidden="true">${esc((r.name || "?").charAt(0).toUpperCase())}</span>`;
    const role = r.role ? `<small>${esc(r.role)}</small>` : "";
    const body = `<span class="ref-text"><strong>${esc(r.name)}</strong>${role}</span>`;
    if (href) {
      return `<a class="${linkClass} ref-card" href="${esc(href)}" target="_blank" rel="noopener noreferrer">${logo}${body}<span class="ref-cta">Empfehlung \u2197</span></a>`;
    }
    return `<div class="ref-card">${logo}${body}</div>`;
  }).join("")}</div>`;
}
var REF_CSS = `
.ref-grid{display:grid;gap:14px;margin-top:18px;grid-template-columns:repeat(auto-fill,minmax(240px,1fr))}
.ref-card{display:flex;align-items:center;gap:14px;padding:14px 16px;border:1px solid var(--line,rgba(0,0,0,.15));border-radius:6px;text-decoration:none;color:inherit}
a.ref-card:hover{border-color:var(--accent,currentColor)}
.ref-logo{width:56px;height:56px;object-fit:contain;border-radius:6px;background:#fff;flex:0 0 auto}
.ref-mark{width:56px;height:56px;display:grid;place-items:center;border-radius:6px;background:var(--accent,#d8f36a);color:#111;font-weight:800;flex:0 0 auto}
.ref-text{display:flex;flex-direction:column;gap:2px;min-width:0;flex:1}
.ref-text strong{font-size:15px}
.ref-text small{font-size:13px;opacity:.75}
.ref-cta{font-size:12px;font-weight:700;opacity:.8;white-space:nowrap}
`;
function networkLinks(snapshot) {
  const links = [];
  const li = safeHref(snapshot.linkedinUrl);
  const web = safeHref(snapshot.websiteUrl);
  if (li) {
    links.push(
      `<a class="network-link" href="${esc(li)}" target="_blank" rel="noopener noreferrer"><span class="network-mark">in</span><span><strong>LinkedIn</strong><small>Profil \xF6ffnen \u2197</small></span></a>`
    );
  }
  if (web) {
    links.push(
      `<a class="network-link" href="${esc(web)}" target="_blank" rel="noopener noreferrer"><span class="network-mark">\u2197</span><span><strong>Website</strong><small>Website \xF6ffnen \u2197</small></span></a>`
    );
  }
  return links.length ? `<div class="network-links">${links.join("")}</div>` : "";
}
function skillsChipsHtml(skills) {
  if (!skills || !skills.length) return "";
  return `<div class="skills-grid">${skills.map((s) => `<span class="skill-chip">${esc(s)}</span>`).join("")}</div>`;
}
function careerBadges(c) {
  const bits = [];
  if (c.kind === "education") bits.push("Bildung");
  if (c.kind === "project") bits.push("Projekt");
  if (c.kind === "job") bits.push("Beruf");
  if (c.featured) bits.push("Schwerpunkt");
  if (c.isHighestDegree) bits.push("H\xF6chster Abschluss");
  if (!bits.length) return "";
  return `<p class="career-badges">${bits.map((b) => `<span>${esc(b)}</span>`).join("")}</p>`;
}
function timeline(careers) {
  if (!careers.length) return `<p class="smallnote">Keine Eintr\xE4ge hinterlegt.</p>`;
  return `<div class="timeline-list">${careers.map((c) => {
    const period = fmtPeriod(c.startDate, c.endDate, c.isCurrent);
    const cls = [
      "entry",
      c.featured ? "is-featured" : "",
      c.isHighestDegree ? "is-degree" : ""
    ].filter(Boolean).join(" ");
    return `<article class="${cls}"><time>${esc(period || "\u2014")}</time><div>${careerBadges(c)}<h3>${esc(c.employer)}</h3><p class="role">${esc(c.position)}</p>${c.location ? `<p class="career-loc">${esc(c.location)}</p>` : ""}${c.description ? `<p>${nl2br(c.description)}</p>` : ""}</div></article>`;
  }).join("")}</div>`;
}
function renderOrdered(sections, blocks) {
  return enabledOrder(sections).map((id) => blocks[id] ?? "").filter(Boolean).join("\n");
}
var FONT_STACK_SANS = `'Inter','Segoe UI',system-ui,-apple-system,Roboto,Helvetica,Arial,sans-serif`;
var FONT_STACK_HEAD = `'Space Grotesk','Inter','Segoe UI',system-ui,-apple-system,sans-serif`;
var FONT_STACK_MONO = `ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace`;
function fontFaceCss() {
  const u = (file) => `/fonts/${file}`;
  return `
@font-face{font-family:'Inter';font-style:normal;font-weight:400;font-display:swap;src:url('${u("inter-400.woff2")}') format('woff2')}
@font-face{font-family:'Inter';font-style:normal;font-weight:600;font-display:swap;src:url('${u("inter-600.woff2")}') format('woff2')}
@font-face{font-family:'Inter';font-style:normal;font-weight:700;font-display:swap;src:url('${u("inter-700.woff2")}') format('woff2')}
@font-face{font-family:'Inter';font-style:normal;font-weight:800;font-display:swap;src:url('${u("inter-800.woff2")}') format('woff2')}
@font-face{font-family:'Space Grotesk';font-style:normal;font-weight:500;font-display:swap;src:url('${u("space-grotesk-500.woff2")}') format('woff2')}
@font-face{font-family:'Space Grotesk';font-style:normal;font-weight:600;font-display:swap;src:url('${u("space-grotesk-600.woff2")}') format('woff2')}
@font-face{font-family:'Space Grotesk';font-style:normal;font-weight:700;font-display:swap;src:url('${u("space-grotesk-700.woff2")}') format('woff2')}
@font-face{font-family:'Space Grotesk';font-style:normal;font-weight:800;font-display:swap;src:url('${u("space-grotesk-700.woff2")}') format('woff2')}
`;
}
function renderClassic(snapshot, token, appUrl, preview) {
  const { heroLead, heroIntro, bioBody, quote } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const city = snapshot.city?.trim() || "";
  const show = (id) => on(snapshot.sections, id);
  const embedPhoto = isHeroEmbeddedPhoto(snapshot.sections, snapshot.hasPhoto);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  let secNum = 0;
  const nextNo = (label) => `${String(++secNum).padStart(2, "0")} / ${label}`;
  const navItems = {
    bio: bioBody ? `<a href="#profil">Profil</a>` : "",
    skills: hasSkills ? `<a href="#kompetenzen">Kompetenzen</a>` : "",
    career: `<a href="#weg">Werdegang</a>`,
    references: (snapshot.references?.length ?? 0) > 0 ? `<a href="#referenzen">Referenzen</a>` : "",
    video: snapshot.hasVideo ? `<a href="#video">Video</a>` : "",
    documents: hasDocs ? `<a href="#dokumente">Unterlagen</a>` : "",
    contact: `<a href="#kontakt">Kontakt</a>`
  };
  const navBits = enabledOrder(snapshot.sections).map((id) => navItems[id] ?? "").filter(Boolean).join("");
  const blocks = {
    header: `<section class="hero" id="start">
  <div class="hero-grid${embedPhoto ? "" : " single"}">
    <div>
      <p class="eyebrow">BEWERBUNGSMAPPE${city ? ` \xB7 ${esc(city.toUpperCase())}` : ""}</p>
      <h1>${esc(snapshot.firstName)}<br/><em>${esc(snapshot.lastName)}</em><span class="dot">.</span></h1>
      ${heroLead ? `<p class="lead">${esc(heroLead)}</p>` : ""}
      ${heroIntro ? `<p class="intro">${nl2br(heroIntro)}</p>` : ""}
      <div class="actions no-print">
        ${show("documents") && hasDocs ? quickDocButtons(snapshot.documents) : ""}
        ${show("contact") ? `<a class="button secondary" href="#kontakt">Kontakt \u2193</a>` : ""}
        ${printButtonHtml("button secondary")}
      </div>
    </div>
    ${embedPhoto ? `<div class="hero-art">${photoHtml(snapshot, token, preview, "hero-photo")}</div>` : ""}
  </div>
  <div class="hero-foot"><span>${esc(city || name)}</span><span>${esc(snapshot.headline || "Digitale Bewerbungsmappe")}</span><span>${(/* @__PURE__ */ new Date()).getFullYear()}</span></div>
</section>`,
    photo: !embedPhoto && snapshot.hasPhoto ? `<section class="standalone-photo">${photoHtml(snapshot, token, preview, "hero-photo")}</section>` : "",
    bio: bioBody ? `<section class="section profile" id="profil"><div class="section-no">${nextNo("PROFIL")}</div><div class="section-content"><p class="eyebrow dark-eyebrow">\xDCBER MICH</p><h2>Profil &amp; <em>Ausrichtung</em></h2><p class="bodycopy">${nl2br(bioBody)}</p>${quote ? `<div class="quote">\u201E${esc(quote)}\u201C</div>` : ""}</div></section>` : "",
    skills: hasSkills ? `<section class="section" id="kompetenzen"><div class="section-no">${nextNo("KOMPETENZEN")}</div><div class="section-content"><p class="eyebrow dark-eyebrow">SCHWERPUNKTE</p><h2>Kompetenzen</h2>${skillsChipsHtml(snapshot.skills)}</div></section>` : "",
    career: `<section class="section timeline" id="weg"><div class="section-no">${nextNo("WERDEGANG")}</div><div class="section-content"><p class="eyebrow dark-eyebrow">STATIONEN</p><h2>Beruflicher <em>Werdegang</em></h2>${timeline(snapshot.careers)}</div></section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section class="section" id="referenzen"><div class="section-no">${nextNo("REFERENZEN")}</div><div class="section-content"><p class="eyebrow dark-eyebrow">EMPFEHLUNGEN</p><h2>Referenzen</h2>${referencesHtml(snapshot)}</div></section>` : "",
    video: snapshot.hasVideo ? `<section class="section video-band" id="video"><div class="section-no">${nextNo("VIDEO")}</div><div class="section-content"><p class="eyebrow dark-eyebrow">VORSTELLUNG</p><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</div></section>` : "",
    documents: hasDocs ? `<section class="section" id="dokumente"><div class="section-no">${nextNo("UNTERLAGEN")}</div><div class="section-content"><p class="eyebrow dark-eyebrow">DOKUMENTE</p><h2>Bewerbungsunterlagen</h2>${documentsListHtml(snapshot.documents, "button primary", "button outline-dark")}</div></section>` : "",
    contact: `<section class="contact" id="kontakt"><p class="eyebrow">KONTAKT</p><h2>Direkter Austausch<span class="dot">.</span></h2>
      ${contactDetailsHtml(snapshot, token, preview, "button primary")}
      <div class="contact-bottom"><span>${esc(name.toUpperCase())}</span>${city ? `<span>${esc(city.toUpperCase())}</span>` : ""}</div></section>`
  };
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--ink:#17202b;--paper:#f3f0e9;--muted:#4d555e;--lime:#d8f36a;--accent:#d8f36a;--orange:#ff7959;--line:rgba(23,32,43,.18)}
body{margin:0;background:var(--paper);color:var(--ink);font-family:${FONT_STACK_SANS}}
.topbar{min-height:70px;padding:12px 6vw;display:flex;flex-wrap:wrap;gap:12px 24px;align-items:center;justify-content:space-between;border-bottom:1px solid var(--line);position:sticky;top:0;background:rgba(243,240,233,.94);backdrop-filter:blur(10px);z-index:20}
.brand{font:800 24px ${FONT_STACK_HEAD}}.brand span,.dot{color:#d94c2c}
nav{display:flex;flex-wrap:wrap;gap:14px 24px;align-items:center;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase}
nav a:hover{color:#c94222}
.hero{padding:8vh 8vw 28px;background:#17202b;color:#f3f0e9;position:relative}
.hero-grid{display:grid;grid-template-columns:1.1fr .9fr;gap:40px;align-items:center;max-width:1240px;margin:auto;min-height:420px}
.hero-grid.single{grid-template-columns:1fr;min-height:320px}
.eyebrow,.section-no,.hero-foot,time,.contact-bottom,footer,.smallnote{font:500 11px ${FONT_STACK_MONO};letter-spacing:.12em;text-transform:uppercase}
.eyebrow{color:#c4d0da}
.dark-eyebrow{color:#525b64}
.hero h1{font:800 clamp(46px,7.5vw,96px)/.92 ${FONT_STACK_HEAD};margin:18px 0;letter-spacing:-.04em}
.hero h1 em,.section h2 em{font-family:Georgia,'Times New Roman',serif;font-weight:400;font-style:italic}
.lead{font:600 19px/1.4 ${FONT_STACK_HEAD};max-width:44ch;color:#eef2f5}
.intro{max-width:56ch;color:#cfd7de;line-height:1.75;font-size:15px;margin-top:16px}
.actions{display:flex;gap:12px;margin-top:28px;flex-wrap:wrap}
.button{display:inline-flex;align-items:center;padding:12px 18px;font-size:12px;font-weight:700;letter-spacing:.04em;border-radius:3px}
.primary{background:var(--lime);color:var(--ink)}
.secondary{border:1px solid #8ea0ae;color:#f3f0e9}
.outline-dark{border:1px solid var(--ink);color:var(--ink)}
.hero-photo{width:min(100%,360px);aspect-ratio:1;object-fit:cover;border-radius:8px;margin-left:auto;border:1px solid rgba(255,255,255,.18)}
.hero-foot{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;color:#b8c5d0;border-top:1px solid #46515c;padding-top:16px;margin-top:32px;max-width:1240px;margin-inline:auto}
.section{padding:84px 8vw;display:grid;grid-template-columns:190px 1fr;gap:40px;border-bottom:1px solid var(--line)}
.section-no{color:#525b64;padding-top:9px}
.section-content{max-width:960px}
.section h2{font:800 clamp(30px,4.5vw,56px)/1.05 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:14px 0 24px}
.bodycopy{max-width:68ch;color:#2f3840;font-size:17px;line-height:1.8}
.quote{margin-top:32px;border-left:4px solid var(--orange);padding:12px 22px;font:italic 21px/1.45 Georgia,serif;max-width:600px;color:#17202b}
.timeline-list{margin-top:28px;border-top:1px solid var(--line)}
.entry{display:grid;grid-template-columns:180px 1fr;gap:24px;padding:22px 0;border-bottom:1px solid var(--line)}
time{color:#525b64;padding-top:5px}
.entry h3{font:700 20px ${FONT_STACK_HEAD};margin:0 0 6px}
.entry .role{color:#2c353e;font-weight:600;margin:0 0 6px!important}
.entry p{color:#414b54;margin:0;font-size:15px;line-height:1.65}
.video-band video{margin-top:18px;border-radius:6px;background:#000;width:100%;max-width:860px}
.skill-chip{background:#e7e3da;color:#17202b}
.contact{background:#17202b;color:#f3f0e9;padding:84px 8vw 40px}
.contact h2{font:800 clamp(32px,5vw,62px)/1.05 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:18px 0}
.mail{font:600 clamp(18px,2.6vw,30px) ${FONT_STACK_HEAD};border-bottom:1px solid #8ea0ae;padding-bottom:6px;display:inline-block}
.phone-link{font:600 18px ${FONT_STACK_HEAD};color:#dce5ec;border-bottom:1px solid rgba(255,255,255,.3);padding-bottom:2px}
.network-links{display:flex;flex-wrap:wrap;gap:14px;margin:28px 0 16px}
.network-link{display:flex;align-items:center;gap:13px;min-width:200px;padding:14px 18px;border:1px solid rgba(255,255,255,.25);border-radius:4px;transition:transform .2s,border-color .2s}
.network-link:hover{transform:translateY(-2px);border-color:var(--lime)}
.network-mark{display:grid;place-items:center;width:34px;height:34px;border-radius:4px;background:var(--lime);color:#111;font-weight:800}
.network-link strong,.network-link small{display:block}
.network-link small{margin-top:3px;color:#c0ccd6;font-size:12px}
.contact-bottom{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;margin-top:56px;padding-top:18px;border-top:1px solid #46515c;color:#c0ccd6}
footer{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;padding:18px 8vw;color:#4f5860;font:500 11px ${FONT_STACK_MONO};letter-spacing:.05em}
@media(max-width:900px){
  .hero-grid,.section,.entry{grid-template-columns:1fr}
  .hero{padding:56px 6vw 24px}
  .hero-photo{margin-left:0}
  .section{padding:56px 6vw;gap:14px}
  .contact{padding:56px 6vw 30px}
}`;
  const topbar = show("header") && navBits ? `<header class="topbar no-print"><a class="brand" href="#start">${esc(snapshot.firstName.charAt(0))}${esc(snapshot.lastName.charAt(0))}<span>.</span></a><nav aria-label="Inhalt">${navBits}</nav></header>` : "";
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
${topbar}
<main>${renderOrdered(snapshot.sections, blocks)}</main>
${mappeFooterHtml(name, "Editorial", appUrl)}
`;
}
function renderModern(snapshot, token, appUrl, preview) {
  const { heroLead, heroIntro, bioBody } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const show = (id) => on(snapshot.sections, id);
  const embedPhoto = isHeroEmbeddedPhoto(snapshot.sections, snapshot.hasPhoto);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  const blocks = {
    header: `<section class="hero">
  <div class="hero-inner${embedPhoto ? "" : " single"}">
    <div>
      <p class="eyebrow">${esc((snapshot.city || "Bewerbungsmappe").toUpperCase())} \xB7 PROFIL</p>
      <h1>${esc(snapshot.firstName)} <em>${esc(snapshot.lastName)}</em></h1>
      ${heroLead ? `<p class="lead">${esc(heroLead)}</p>` : ""}
      ${heroIntro ? `<p class="copy" style="margin-top:14px">${nl2br(heroIntro)}</p>` : ""}
      <div class="actions no-print">
        ${show("documents") && hasDocs ? quickDocButtons(snapshot.documents, "btn") : ""}
        ${show("contact") ? `<a class="btn ghost" href="#kontakt">Kontakt</a>` : ""}
      </div>
    </div>
    ${embedPhoto ? `<div class="photo-wrap">${photoHtml(snapshot, token, preview, "photo")}</div>` : ""}
  </div>
</section>`,
    photo: !embedPhoto && snapshot.hasPhoto ? `<section class="block">${photoHtml(snapshot, token, preview, "photo photo-standalone")}</section>` : "",
    bio: bioBody ? `<section class="block"><p class="eyebrow">Profil</p><h2>\xDCber mich</h2><p class="copy">${nl2br(bioBody)}</p></section>` : "",
    skills: hasSkills ? `<section class="block"><p class="eyebrow">Schwerpunkte</p><h2>Kompetenzen</h2>${skillsChipsHtml(snapshot.skills)}</section>` : "",
    career: `<section class="skills-block"><div class="inner"><p class="eyebrow">Werdegang</p><h2>Stationen</h2><div class="cards">${snapshot.careers.map((c, i) => {
      const period = fmtPeriod(c.startDate, c.endDate, c.isCurrent);
      const cls = [
        "skill-card",
        c.featured ? "is-featured" : "",
        c.isHighestDegree ? "is-degree" : ""
      ].filter(Boolean).join(" ");
      return `<article class="${cls}"><div class="card-top"><span class="idx">${String(i + 1).padStart(2, "0")}</span>${period ? `<time>${esc(period)}</time>` : ""}</div>${careerBadges(c)}<h3>${esc(c.employer)}</h3><p class="role">${esc(c.position)}${c.location ? ` \xB7 ${esc(c.location)}` : ""}</p>${c.description ? `<p class="desc">${nl2br(c.description)}</p>` : ""}</article>`;
    }).join("")}</div></div></section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section class="block" id="referenzen"><p class="eyebrow">Empfehlungen</p><h2>Referenzen</h2>${referencesHtml(snapshot)}</section>` : "",
    video: snapshot.hasVideo ? `<section class="block video-band"><p class="eyebrow">Vorstellung</p><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</section>` : "",
    documents: hasDocs ? `<section class="block" id="dokumente"><p class="eyebrow">Unterlagen</p><h2>Dokumente</h2>${documentsListHtml(snapshot.documents, "btn", "btn ghost")}</section>` : "",
    contact: `<section class="contact-block" id="kontakt"><div class="inner"><p class="eyebrow light">Kontakt</p><h2>${esc(name)}</h2>${contactDetailsHtml(snapshot, token, preview, "btn")}</div></section>`
  };
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--ink:#17202b;--paper:#f3f0e9;--sand:#e8e5dd;--lime:#d8f36a;--accent:#d8f36a;--muted:#4a535c;--line:rgba(23,32,43,.18)}
body{margin:0;background:var(--paper);color:var(--ink);font-family:${FONT_STACK_SANS}}
.inner{max-width:1180px;margin:0 auto}
.hero{background:var(--sand);padding:68px 7vw 48px;border-bottom:1px solid var(--line)}
.hero-inner{max-width:1180px;margin:0 auto;display:grid;grid-template-columns:1.2fr .8fr;gap:40px;align-items:end}
.hero-inner.single{grid-template-columns:1fr}
.eyebrow{font:500 11px ${FONT_STACK_MONO};letter-spacing:.13em;text-transform:uppercase;color:var(--muted)}
.eyebrow.light{color:#c0ccd6}
h1{font:800 clamp(40px,6vw,80px)/.95 ${FONT_STACK_HEAD};letter-spacing:-.045em;margin:14px 0}
h1 em{font-family:Georgia,serif;font-style:italic;font-weight:400;color:#2f3b45}
.lead{font:600 18px/1.45 ${FONT_STACK_HEAD};max-width:44ch;color:#2b343c}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:24px}
.btn{display:inline-flex;align-items:center;padding:12px 16px;font:700 12px/1 ${FONT_STACK_HEAD};letter-spacing:.03em;background:var(--lime);color:var(--ink);border-radius:3px}
.btn.ghost{background:transparent;border:1px solid var(--ink);color:var(--ink)}
.photo{width:100%;max-width:340px;aspect-ratio:1;object-fit:cover;border-radius:4px;margin-left:auto}
.photo-standalone{margin-left:0}
.block{padding:72px 7vw;max-width:1180px;margin:0 auto;border-bottom:1px solid var(--line)}
h2{font:800 clamp(28px,3.8vw,48px)/1.05 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:10px 0 24px}
.copy{max-width:68ch;color:#2f3840;font-size:16px;line-height:1.8}
.skill-chip{background:#e8e5dd;color:var(--ink)}
.skills-block{background:var(--sand);padding:76px 7vw;border-bottom:1px solid var(--line)}
.cards{display:grid;grid-template-columns:repeat(2,1fr);gap:14px}
.skill-card{background:var(--ink);color:#f3f0e9;min-height:210px;padding:24px;display:flex;flex-direction:column;border-radius:4px;border:1px solid rgba(255,255,255,.08)}
.skill-card.is-featured{background:#1f2d3d;border-left:4px solid var(--lime)}
.card-top{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:14px}
.card-top .idx{font:600 11px ${FONT_STACK_MONO};color:var(--lime)}
.card-top time{font:500 11px ${FONT_STACK_MONO};color:#c6d1da;text-transform:uppercase;letter-spacing:.08em}
.skill-card .career-badges span{border-color:rgba(255,255,255,.28);color:#dce4eb}
.skill-card h3{font:700 21px/1.2 ${FONT_STACK_HEAD};margin:6px 0 6px;color:#fff}
.skill-card .role{color:#e2e8ee;font-size:14px;font-weight:600;margin:0 0 10px}
.skill-card .desc{color:#c4ced6;font-size:14px;line-height:1.65;margin:auto 0 0}
.video-band video{margin-top:16px;width:100%;max-width:860px;border-radius:4px;background:#000}
.contact-block{background:var(--ink);color:#f3f0e9;padding:84px 7vw}
.mail{font:600 clamp(20px,3vw,32px) ${FONT_STACK_HEAD};border-bottom:1px solid #8ea0ae;display:inline-block;padding-bottom:6px}
.phone-link{font:600 18px ${FONT_STACK_HEAD};color:#dce5ec;border-bottom:1px solid rgba(255,255,255,.3)}
.network-links{display:flex;flex-wrap:wrap;gap:12px;margin:24px 0}
.network-link{display:flex;gap:12px;align-items:center;padding:12px 16px;border:1px solid rgba(255,255,255,.25);border-radius:4px}
.network-mark{width:32px;height:32px;display:grid;place-items:center;background:var(--lime);color:#111;font-weight:800;border-radius:3px}
.network-link small{display:block;color:#c0ccd6;font-size:12px;margin-top:2px}
footer{padding:18px 7vw;display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;font:500 11px ${FONT_STACK_MONO};color:var(--muted);letter-spacing:.06em;max-width:1180px;margin:0 auto}
@media(max-width:860px){.hero-inner,.cards{grid-template-columns:1fr}.photo{margin-left:0}.block,.hero,.contact-block,.skills-block{padding-left:6vw;padding-right:6vw}}`;
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
<main>${renderOrdered(snapshot.sections, blocks)}</main>
${mappeFooterHtml(name, "Studio", appUrl)}
`;
}
function renderDark(snapshot, token, appUrl, preview) {
  const { heroLead, heroIntro, bioBody } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const city = snapshot.city?.trim() || "";
  const show = (id) => on(snapshot.sections, id);
  const embedPhoto = isHeroEmbeddedPhoto(snapshot.sections, snapshot.hasPhoto);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  let secNum = 0;
  const nextNo = (label) => `${String(++secNum).padStart(2, "0")} / ${label}`;
  const blocks = {
    header: `<section class="hero"><div class="inner">
  <p class="eyebrow">${city ? `${esc(city.toUpperCase())} \xB7 ` : ""}BEWERBUNGSMAPPE</p>
  <div class="hero-row${embedPhoto ? "" : " single"}">
    <div>
      <h1>${esc(snapshot.firstName)}<br/><span>${esc(snapshot.lastName)}</span></h1>
      ${heroLead ? `<p class="lead">${esc(heroLead)}</p>` : ""}
      ${heroIntro ? `<p class="copy" style="margin-top:14px">${nl2br(heroIntro)}</p>` : ""}
      <div class="actions no-print">
        ${show("documents") && hasDocs ? quickDocButtons(snapshot.documents, "btn") : ""}
        ${show("contact") ? `<a class="btn ghost" href="#kontakt">Kontakt \u2193</a>` : ""}
        ${printButtonHtml("btn ghost")}
      </div>
    </div>
    ${embedPhoto ? photoHtml(snapshot, token, preview, "photo") : ""}
  </div>
</div></section>`,
    photo: !embedPhoto && snapshot.hasPhoto ? `<section class="section"><div class="inner">${photoHtml(snapshot, token, preview, "photo photo-left")}</div></section>` : "",
    bio: bioBody ? `<section class="section" id="profil"><div class="inner"><p class="eyebrow">${nextNo("Profil")}</p><h2>\xDCber mich</h2><p class="copy">${nl2br(bioBody)}</p></div></section>` : "",
    skills: hasSkills ? `<section class="section" id="kompetenzen"><div class="inner"><p class="eyebrow">${nextNo("Kompetenzen")}</p><h2>Schwerpunkte</h2>${skillsChipsHtml(snapshot.skills)}</div></section>` : "",
    career: `<section class="section" id="weg"><div class="inner"><p class="eyebrow">${nextNo("Werdegang")}</p><h2>Stationen</h2>${timeline(snapshot.careers)}</div></section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section class="section" id="referenzen"><div class="inner"><p class="eyebrow">${nextNo("Referenzen")}</p><h2>Empfehlungen</h2>${referencesHtml(snapshot)}</div></section>` : "",
    video: snapshot.hasVideo ? `<section class="section video-band" id="video"><div class="inner"><p class="eyebrow">${nextNo("Video")}</p><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</div></section>` : "",
    documents: hasDocs ? `<section class="section" id="dokumente"><div class="inner"><p class="eyebrow">${nextNo("Unterlagen")}</p><h2>Dokumente</h2>${documentsListHtml(snapshot.documents, "btn", "btn ghost")}</div></section>` : "",
    contact: `<section class="contact" id="kontakt"><div class="inner"><p class="eyebrow">Kontakt</p><h2>Schreiben Sie mir<span class="dot">.</span></h2>${contactDetailsHtml(snapshot, token, preview, "btn")}</div></section>`
  };
  const navBits = anchorNavHtml(snapshot, { bioBody, hasSkills, hasDocs });
  const topbar = show("header") && navBits ? `<header class="topbar no-print"><a class="brand" href="#start">${esc(snapshot.firstName.charAt(0))}${esc(snapshot.lastName.charAt(0))}</a><nav aria-label="Inhalt">${navBits}</nav></header>` : "";
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--bg:#121820;--ink:#17202b;--fg:#f3f0e9;--muted:#b2c0cc;--lime:#d8f36a;--accent:#d8f36a;--orange:#ff7959;--line:#35414d}
body{margin:0;background:var(--bg);color:var(--fg);font-family:${FONT_STACK_SANS}}
.inner{max-width:1120px;margin:0 auto}
.topbar{position:sticky;top:0;z-index:20;display:flex;justify-content:space-between;gap:16px;align-items:center;padding:14px 8vw;background:rgba(18,24,32,.92);backdrop-filter:blur(8px);border-bottom:1px solid var(--line)}
.topbar .brand{font:800 18px ${FONT_STACK_HEAD};color:var(--lime);letter-spacing:.04em}
.topbar nav{display:flex;flex-wrap:wrap;gap:14px 20px;font:700 11px ${FONT_STACK_HEAD};letter-spacing:.08em;text-transform:uppercase}
.topbar nav a:hover{color:var(--lime)}
.hero{padding:84px 8vw 68px;border-bottom:1px solid var(--line);background:radial-gradient(900px 500px at 90% 10%,rgba(216,243,106,.12),transparent 55%),var(--ink)}
.eyebrow{font:500 11px ${FONT_STACK_MONO};letter-spacing:.13em;text-transform:uppercase;color:var(--muted)}
.hero-row{display:grid;grid-template-columns:1.1fr .9fr;gap:48px;align-items:center;margin-top:24px}
.hero-row.single{grid-template-columns:1fr}
h1{font:800 clamp(44px,7vw,92px)/.92 ${FONT_STACK_HEAD};letter-spacing:-.045em;margin:0}
h1 span{color:var(--lime)}
.lead{margin-top:20px;max-width:42ch;color:#dce4eb;font:600 18px/1.5 ${FONT_STACK_HEAD}}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:28px}
.btn{display:inline-flex;align-items:center;padding:12px 18px;background:var(--lime);color:var(--ink);font:700 12px ${FONT_STACK_HEAD};letter-spacing:.03em;border-radius:3px}
.btn.ghost{background:transparent;border:1px solid #8798a6;color:var(--fg)}
.photo{width:100%;max-width:360px;aspect-ratio:1;object-fit:cover;border-radius:8px;justify-self:end;border:1px solid var(--line)}
.photo-left{justify-self:start}
.section{padding:76px 8vw;border-bottom:1px solid var(--line)}
h2{font:800 clamp(28px,4vw,48px)/1.05 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:12px 0 24px}
.copy{color:#d3dde5;font-size:16px;line-height:1.8;max-width:68ch}
.skill-chip{background:#1b2430;color:#eef3f7;border-color:#3a4856}
.timeline-list{border-top:1px solid var(--line)}
.entry{display:grid;grid-template-columns:170px 1fr;gap:22px;padding:22px 0;border-bottom:1px solid var(--line)}
time{color:#aebcc8;font:500 11px ${FONT_STACK_MONO};letter-spacing:.08em;text-transform:uppercase;padding-top:5px}
.entry h3{font:700 19px ${FONT_STACK_HEAD};margin:0 0 6px}
.entry .role{color:#e7edf2;margin:0 0 6px!important;font-size:15px;font-weight:600}
.entry p{margin:0;color:#bdcad5;font-size:14px;line-height:1.65}
.video-band video{margin-top:18px;width:100%;max-width:860px;border-radius:6px;background:#000}
.contact{padding:84px 8vw;background:#0d1218}
.dot{color:var(--orange)}
.mail{font:600 clamp(20px,3vw,32px) ${FONT_STACK_HEAD};border-bottom:1px solid #8798a6;display:inline-block;padding-bottom:6px}
.phone-link{font:600 18px ${FONT_STACK_HEAD};color:#dce5ec;border-bottom:1px solid rgba(255,255,255,.3)}
.network-links{display:flex;flex-wrap:wrap;gap:12px;margin:26px 0}
.network-link{display:flex;gap:12px;align-items:center;padding:12px 16px;border:1px solid rgba(255,255,255,.22);border-radius:4px}
.network-mark{width:32px;height:32px;display:grid;place-items:center;background:var(--lime);color:#111;font-weight:800;border-radius:3px}
.network-link small{display:block;color:#b8c6d2;font-size:12px;margin-top:2px}
footer{padding:18px 8vw;display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;color:#9eb0be;font:500 11px ${FONT_STACK_MONO};letter-spacing:.06em;border-top:1px solid var(--line)}
@media(max-width:860px){.hero-row,.entry{grid-template-columns:1fr}.hero,.section,.contact{padding-left:6vw;padding-right:6vw}.photo{justify-self:start}}`;
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
${topbar}
<main id="start">${renderOrdered(snapshot.sections, blocks)}</main>
${mappeFooterHtml(name, "Signal", appUrl)}
`;
}
function renderFolio(snapshot, token, appUrl, preview) {
  const { heroLead, bioBody } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const show = (id) => on(snapshot.sections, id);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  const side = `<aside class="side">
  ${show("photo") && snapshot.hasPhoto ? photoHtml(snapshot, token, preview, "photo") : `<div class="mark">${esc(snapshot.firstName.charAt(0))}${esc(snapshot.lastName.charAt(0))}</div>`}
  ${show("header") ? `<h1>${esc(snapshot.firstName)}<br/><em>${esc(snapshot.lastName)}</em></h1>${heroLead ? `<p class="side-lead">${esc(heroLead)}</p>` : ""}` : ""}
  ${show("contact") ? `<div class="side-contact">
          ${snapshot.city ? `<p class="meta">${esc(snapshot.city)}</p>` : ""}
          <p class="meta"><a class="mail" href="mailto:${esc(snapshot.email)}">${esc(snapshot.email)}</a></p>
          ${snapshot.phone ? `<p class="meta"><a class="phone-link" href="${esc(phoneHref(snapshot.phone))}">${esc(snapshot.phone)}</a></p>` : ""}
          <div style="margin-top:12px">${vcardButtonHtml(token, preview, "btn")}</div>
          ${networkLinks(snapshot)}
        </div>` : ""}
</aside>`;
  const mainBlocks = {
    bio: bioBody ? `<section><p class="eyebrow">Profil</p><h2>\xDCberblick</h2><p class="copy">${nl2br(bioBody)}</p></section>` : "",
    skills: hasSkills ? `<section><p class="eyebrow">Schwerpunkte</p><h2>Kompetenzen</h2>${skillsChipsHtml(snapshot.skills)}</section>` : "",
    career: `<section><p class="eyebrow">Werdegang</p><h2>Stationen</h2>${timeline(snapshot.careers)}</section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section id="referenzen"><p class="eyebrow">Empfehlungen</p><h2>Referenzen</h2>${referencesHtml(snapshot)}</section>` : "",
    video: snapshot.hasVideo ? `<section class="video-band"><p class="eyebrow">Vorstellung</p><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</section>` : "",
    documents: hasDocs ? `<section><p class="eyebrow">Unterlagen</p><h2>Dokumente</h2>${documentsListHtml(snapshot.documents, "btn", "btn outline")}</section>` : ""
  };
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--ink:#17202b;--paper:#f7f4ee;--lime:#d8f36a;--accent:#17202b;--muted:#4e5760;--line:rgba(23,32,43,.16)}
body{margin:0;background:var(--paper);color:var(--ink);font-family:${FONT_STACK_SANS}}
.shell{display:grid;grid-template-columns:minmax(280px,350px) 1fr;min-height:100vh}
.side{position:sticky;top:0;align-self:start;min-height:100vh;padding:44px 32px;background:var(--ink);color:#f3f0e9;display:flex;flex-direction:column;gap:20px}
.mark{width:80px;height:80px;display:grid;place-items:center;background:var(--lime);color:var(--ink);font:800 26px ${FONT_STACK_HEAD};border-radius:4px}
.photo{width:100%;aspect-ratio:1;object-fit:cover;border-radius:6px}
.side h1{font:800 clamp(32px,3.6vw,48px)/.95 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:0}
.side h1 em{font-family:Georgia,serif;font-style:italic;font-weight:400;color:var(--lime)}
.side-lead{margin:0;font-size:14px;line-height:1.55;color:#d0dae2}
.meta{font-size:14px;line-height:1.65;color:#cfd9e1;margin:4px 0}
.meta a{border-bottom:1px solid #8ea0ae}
.btn{display:inline-flex;align-items:center;padding:11px 14px;background:var(--lime);color:var(--ink);font:700 12px ${FONT_STACK_HEAD};letter-spacing:.03em;border-radius:3px}
.btn.outline{background:transparent;border:1px solid var(--ink);color:var(--ink)}
.network-links{display:flex;flex-direction:column;gap:10px;margin-top:16px}
.network-link{display:flex;gap:10px;align-items:center;padding:10px 12px;border:1px solid rgba(255,255,255,.22);border-radius:4px}
.network-mark{width:28px;height:28px;display:grid;place-items:center;background:var(--lime);color:#111;font-weight:800;font-size:12px;border-radius:3px}
.network-link small{display:block;color:#c0ccd6;font-size:11px}
.main{padding:56px 6vw 72px}
.eyebrow{font:500 11px ${FONT_STACK_MONO};letter-spacing:.13em;text-transform:uppercase;color:var(--muted)}
.main h2{font:800 clamp(26px,3.4vw,42px)/1.08 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:10px 0 22px}
.copy{max-width:65ch;color:#2f3840;font-size:16px;line-height:1.8}
.skill-chip{background:#ece8de;color:var(--ink)}
.main section{padding:0 0 48px;border-bottom:1px solid var(--line);margin-bottom:48px}
.main section:last-child{border-bottom:0;margin-bottom:0}
.timeline-list{border-top:1px solid var(--line)}
.entry{display:grid;grid-template-columns:150px 1fr;gap:20px;padding:20px 0;border-bottom:1px solid var(--line)}
time{color:#525b64;font:500 11px ${FONT_STACK_MONO};letter-spacing:.08em;text-transform:uppercase;padding-top:5px}
.entry h3{font:700 18px ${FONT_STACK_HEAD};margin:0 0 6px}
.entry .role{margin:0 0 6px!important;font-weight:600;color:#2d3640}
.entry p{margin:0;color:#46505a;font-size:14px;line-height:1.65}
.video-band video{margin-top:16px;width:100%;max-width:820px;border-radius:4px;background:#000}
footer{padding:16px 6vw;border-top:1px solid var(--line);display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;color:var(--muted);font:500 11px ${FONT_STACK_MONO}}
@media(max-width:900px){.shell{grid-template-columns:1fr}.side{position:relative;min-height:0}.entry{grid-template-columns:1fr}}`;
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
<div class="shell">${side}<main class="main">${renderOrdered(snapshot.sections, mainBlocks)}</main></div>
${mappeFooterHtml(name, "Folio", appUrl)}
`;
}
function renderStage(snapshot, token, appUrl, preview) {
  const { heroLead, heroIntro, bioBody } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const city = snapshot.city?.trim() || "";
  const show = (id) => on(snapshot.sections, id);
  const embedPhoto = isHeroEmbeddedPhoto(snapshot.sections, snapshot.hasPhoto);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  let secNum = 0;
  const nextNo = (label) => `${String(++secNum).padStart(2, "0")} \xB7 ${label}`;
  const blocks = {
    header: `<section class="hero">
  <div class="spot" aria-hidden="true"></div>
  <div class="inner hero-grid${embedPhoto ? "" : " single"}">
    <div>
      <p class="eyebrow">BEWERBUNGSMAPPE${city ? ` \xB7 ${esc(city.toUpperCase())}` : ""}</p>
      <h1>${esc(snapshot.firstName)} <em>${esc(snapshot.lastName)}</em></h1>
      ${snapshot.headline ? `<p class="tag">${esc(snapshot.headline)}</p>` : ""}
      ${heroLead && heroLead !== snapshot.headline ? `<p class="lead">${esc(heroLead)}</p>` : ""}
      ${heroIntro ? `<p class="copy" style="margin-top:14px">${nl2br(heroIntro)}</p>` : ""}
      <div class="actions no-print">
        ${show("documents") && hasDocs ? quickDocButtons(snapshot.documents, "btn") : ""}
        ${show("contact") ? `<a class="btn ghost" href="#kontakt">Kontakt</a>` : ""}
        ${printButtonHtml("btn ghost")}
      </div>
    </div>
    ${embedPhoto ? `<div class="hero-photo-wrap">${photoHtml(snapshot, token, preview, "photo")}</div>` : ""}
  </div>
</section>`,
    photo: !embedPhoto && snapshot.hasPhoto ? `<section class="block"><div class="inner">${photoHtml(snapshot, token, preview, "photo")}</div></section>` : "",
    bio: bioBody ? `<section class="block" id="profil"><div class="inner"><p class="eyebrow">${nextNo("Profil")}</p><h2>\xDCber mich</h2><p class="copy">${nl2br(bioBody)}</p></div></section>` : "",
    skills: hasSkills ? `<section class="block" id="kompetenzen"><div class="inner"><p class="eyebrow">${nextNo("Kompetenzen")}</p><h2>Schwerpunkte</h2>${skillsChipsHtml(snapshot.skills)}</div></section>` : "",
    career: `<section class="block dark" id="weg"><div class="inner"><p class="eyebrow">${nextNo("Werdegang")}</p><h2>Stationen</h2><div class="acts">${snapshot.careers.map((c, i) => {
      const cls = [
        "act",
        c.featured ? "is-featured" : "",
        c.isHighestDegree ? "is-degree" : ""
      ].filter(Boolean).join(" ");
      return `<article class="${cls}"><span class="num">${String(i + 1).padStart(2, "0")}</span><div><time>${esc(fmtPeriod(c.startDate, c.endDate, c.isCurrent) || "\u2014")}</time>${careerBadges(c)}<h3>${esc(c.employer)}</h3><p class="role">${esc(c.position)}${c.location ? ` \xB7 ${esc(c.location)}` : ""}</p>${c.description ? `<p>${nl2br(c.description)}</p>` : ""}</div></article>`;
    }).join("")}</div></div></section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section class="block" id="referenzen"><div class="inner"><p class="eyebrow">${nextNo("Referenzen")}</p><h2>Empfehlungen</h2>${referencesHtml(snapshot)}</div></section>` : "",
    video: snapshot.hasVideo ? `<section class="block video-band" id="video"><div class="inner"><p class="eyebrow">${nextNo("Video")}</p><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</div></section>` : "",
    documents: hasDocs ? `<section class="block" id="dokumente"><div class="inner"><p class="eyebrow">${nextNo("Unterlagen")}</p><h2>Dokumente</h2>${documentsListHtml(snapshot.documents, "btn", "btn ghost")}</div></section>` : "",
    contact: `<section class="contact" id="kontakt"><div class="inner"><p class="eyebrow">Kontakt</p><h2>N\xE4chster Schritt<span class="dot">.</span></h2>${contactDetailsHtml(snapshot, token, preview, "btn")}</div></section>`
  };
  const navBits = anchorNavHtml(snapshot, { bioBody, hasSkills, hasDocs });
  const topbar = show("header") && navBits ? `<header class="topbar no-print"><a class="brand" href="#start">${esc(snapshot.firstName.charAt(0))}${esc(snapshot.lastName.charAt(0))}</a><nav aria-label="Inhalt">${navBits}</nav></header>` : "";
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--bg:#140f12;--fg:#f6efe8;--orange:#ff7959;--accent:#ff7959;--lime:#d8f36a;--muted:#c4b6bc;--line:#3e3338}
body{margin:0;background:var(--bg);color:var(--fg);font-family:${FONT_STACK_SANS}}
.inner{max-width:1120px;margin:0 auto}
.topbar{position:sticky;top:0;z-index:20;display:flex;justify-content:space-between;gap:16px;align-items:center;padding:14px 8vw;background:rgba(20,15,18,.92);backdrop-filter:blur(8px);border-bottom:1px solid var(--line)}
.topbar .brand{font:800 18px ${FONT_STACK_HEAD};color:var(--orange)}
.topbar nav{display:flex;flex-wrap:wrap;gap:14px 20px;font:700 11px ${FONT_STACK_HEAD};letter-spacing:.08em;text-transform:uppercase}
.topbar nav a:hover{color:var(--lime)}
.hero{position:relative;padding:88px 8vw 64px;overflow:hidden;border-bottom:1px solid var(--line)}
.hero-grid{display:grid;grid-template-columns:1.15fr .85fr;gap:40px;align-items:center}
.hero-grid.single{grid-template-columns:1fr}
.spot{position:absolute;width:520px;height:520px;right:-80px;top:-120px;background:radial-gradient(circle,rgba(255,121,89,.38),transparent 68%);pointer-events:none}
.eyebrow{font:500 11px ${FONT_STACK_MONO};letter-spacing:.14em;text-transform:uppercase;color:var(--muted);position:relative}
h1{position:relative;font:800 clamp(44px,7.5vw,96px)/.92 ${FONT_STACK_HEAD};letter-spacing:-.045em;margin:16px 0 10px}
h1 em{font-family:Georgia,serif;font-style:italic;font-weight:400;color:var(--orange)}
.tag{position:relative;font:600 14px ${FONT_STACK_HEAD};letter-spacing:.06em;text-transform:uppercase;color:var(--lime);margin:8px 0 0}
.lead{position:relative;max-width:44ch;margin-top:18px;color:#e6dbd5;font:600 18px/1.45 ${FONT_STACK_HEAD}}
.actions{position:relative;display:flex;flex-wrap:wrap;gap:10px;margin-top:26px}
.btn{display:inline-flex;align-items:center;padding:12px 18px;background:var(--orange);color:#160d0f;font:700 12px ${FONT_STACK_HEAD};letter-spacing:.03em;border-radius:3px}
.btn.ghost{background:transparent;border:1px solid #96858c;color:var(--fg)}
.hero-photo-wrap{position:relative}
.photo{width:100%;max-width:340px;aspect-ratio:1;object-fit:cover;border:1px solid var(--line);border-radius:6px;margin-left:auto}
.block{padding:76px 8vw;border-bottom:1px solid var(--line)}
.block.dark{background:#0e0a0c}
.block h2{font:800 clamp(30px,4.2vw,52px)/1.05 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:12px 0 28px}
.copy{max-width:68ch;color:#ddd2cc;font-size:16px;line-height:1.8}
.skill-chip{background:#21191e;color:#f6efe8;border-color:#4b3d43}
.acts{display:grid}
.act{display:grid;grid-template-columns:64px 1fr;gap:18px;padding:24px 0;border-bottom:1px solid var(--line)}
.num{font:800 22px ${FONT_STACK_HEAD};color:var(--orange)}
.act time{display:block;font:500 11px ${FONT_STACK_MONO};letter-spacing:.1em;text-transform:uppercase;color:var(--muted);margin-bottom:8px}
.act h3{font:700 20px ${FONT_STACK_HEAD};margin:0 0 6px}
.act .role{margin:0 0 6px!important;color:#f2e7e1;font-weight:600}
.act p{margin:0;color:#cabec3;font-size:14px;line-height:1.65}
.video-band video{margin-top:18px;width:100%;max-width:860px;border-radius:6px;background:#000}
.contact{padding:84px 8vw;background:linear-gradient(180deg,#1a1215,#0e0a0c)}
.dot{color:var(--lime)}
.mail{font:600 clamp(20px,3vw,32px) ${FONT_STACK_HEAD};border-bottom:1px solid #96858c;display:inline-block;padding-bottom:6px}
.phone-link{font:600 18px ${FONT_STACK_HEAD};color:#efe4de;border-bottom:1px solid rgba(255,255,255,.3)}
.network-links{display:flex;flex-wrap:wrap;gap:12px;margin:26px 0}
.network-link{display:flex;gap:12px;align-items:center;padding:12px 16px;border:1px solid rgba(255,255,255,.2);border-radius:4px}
.network-mark{width:32px;height:32px;display:grid;place-items:center;background:var(--lime);color:#111;font-weight:800;border-radius:3px}
.network-link small{display:block;color:#cabec3;font-size:12px;margin-top:2px}
footer{padding:18px 8vw;display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;color:#b2a4aa;font:500 11px ${FONT_STACK_MONO};letter-spacing:.06em;border-top:1px solid var(--line)}
@media(max-width:860px){.hero-grid,.act{grid-template-columns:1fr}.photo{margin-left:0}.hero,.block,.contact{padding-left:6vw;padding-right:6vw}}`;
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
${topbar}
<main id="start">${renderOrdered(snapshot.sections, blocks)}</main>
${mappeFooterHtml(name, "Stage", appUrl)}
`;
}
function renderNord(snapshot, token, appUrl, preview) {
  const { heroLead, heroIntro, bioBody } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const city = snapshot.city?.trim() || "";
  const show = (id) => on(snapshot.sections, id);
  const embedPhoto = isHeroEmbeddedPhoto(snapshot.sections, snapshot.hasPhoto);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  let secNum = 0;
  const nextNo = () => String(++secNum).padStart(2, "0");
  const navBits = anchorNavHtml(snapshot, { bioBody, hasSkills, hasDocs });
  const topHeader = show("header") ? `<header class="top no-print"><div class="brand"><a href="#start">${esc(snapshot.firstName.charAt(0))}${esc(snapshot.lastName.charAt(0))}</a></div>${navBits ? `<nav aria-label="Inhalt">${navBits}</nav>` : ""}<div class="top-meta">${[city, show("contact") ? `<a href="mailto:${esc(snapshot.email)}">${esc(snapshot.email)}</a>` : ""].filter(Boolean).join(" \xB7 ")}</div></header>` : "";
  const blocks = {
    header: `<section class="hero${embedPhoto ? "" : " single"}" id="start">
  <div>
    <p class="eyebrow">Bewerbungsmappe</p>
    <h1>${esc(snapshot.firstName)} ${esc(snapshot.lastName)}</h1>
    ${heroLead ? `<p class="lead">${esc(heroLead)}</p>` : ""}
    ${heroIntro ? `<p class="copy" style="margin-top:12px">${nl2br(heroIntro)}</p>` : ""}
    <div class="actions no-print">
      ${show("documents") && hasDocs ? quickDocButtons(snapshot.documents, "btn") : ""}
      ${show("contact") ? `<a class="btn ghost" href="#kontakt">Kontakt</a>` : ""}
      ${printButtonHtml("btn ghost")}
    </div>
  </div>
  ${embedPhoto ? photoHtml(snapshot, token, preview, "photo") : ""}
</section>`,
    photo: !embedPhoto && snapshot.hasPhoto ? `<section class="grid-sec"><div class="label">Foto</div><div>${photoHtml(snapshot, token, preview, "photo photo-left")}</div></section>` : "",
    bio: bioBody ? `<section class="grid-sec" id="profil"><div class="label">${nextNo()}</div><div><h2>Profil</h2><p class="copy">${nl2br(bioBody)}</p></div></section>` : "",
    skills: hasSkills ? `<section class="grid-sec" id="kompetenzen"><div class="label">${nextNo()}</div><div><h2>Kompetenzen</h2>${skillsChipsHtml(snapshot.skills)}</div></section>` : "",
    career: `<section class="grid-sec" id="weg"><div class="label">${nextNo()}</div><div><h2>Werdegang</h2>${timeline(snapshot.careers)}</div></section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section class="grid-sec" id="referenzen"><div class="label">${nextNo()}</div><div><h2>Referenzen</h2>${referencesHtml(snapshot)}</div></section>` : "",
    video: snapshot.hasVideo ? `<section class="grid-sec video-band" id="video"><div class="label">${nextNo()}</div><div><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</div></section>` : "",
    documents: hasDocs ? `<section class="grid-sec" id="dokumente"><div class="label">${nextNo()}</div><div><h2>Unterlagen</h2>${documentsListHtml(snapshot.documents, "btn", "btn ghost")}</div></section>` : "",
    contact: `<section class="contact" id="kontakt"><div class="label">Kontakt</div><div><h2>${esc(name)}</h2>${contactDetailsHtml(snapshot, token, preview, "btn")}</div></section>`
  };
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--bg:#f5f7f8;--ink:#142033;--navy:#1e3a5f;--accent:#2f6fed;--muted:#465564;--line:#cfd8e2}
body{margin:0;background:var(--bg);color:var(--ink);font-family:${FONT_STACK_SANS}}
.top{display:flex;flex-wrap:wrap;gap:12px 20px;justify-content:space-between;align-items:center;padding:20px 7vw;border-bottom:1px solid var(--line);position:sticky;top:0;z-index:20;background:rgba(245,247,248,.94);backdrop-filter:blur(8px)}
.brand{width:42px;height:42px;display:grid;place-items:center;border:1px solid var(--ink);font:700 14px ${FONT_STACK_HEAD}}
.brand a{color:inherit}
.top nav{display:flex;flex-wrap:wrap;gap:12px 18px;font:700 11px ${FONT_STACK_HEAD};letter-spacing:.08em;text-transform:uppercase}
.top nav a:hover{color:var(--accent)}
.top-meta{font-size:13px;color:var(--muted)}
.top-meta a{border-bottom:1px solid var(--line)}
.hero{display:grid;grid-template-columns:1.2fr .8fr;gap:48px;align-items:end;padding:64px 7vw 52px;border-bottom:1px solid var(--line);max-width:1200px;margin:0 auto}
.hero.single{grid-template-columns:1fr}
.eyebrow{font:500 11px ${FONT_STACK_MONO};letter-spacing:.13em;text-transform:uppercase;color:var(--muted)}
h1{font:800 clamp(38px,5.5vw,68px)/1 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:14px 0;color:var(--navy)}
.lead{max-width:44ch;font:600 18px/1.45 ${FONT_STACK_HEAD};color:#2d3d4d}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:24px}
.btn{display:inline-flex;align-items:center;padding:12px 16px;background:var(--navy);color:#fff;font:700 12px ${FONT_STACK_HEAD};letter-spacing:.03em;border-radius:3px}
.btn.ghost{background:transparent;border:1px solid var(--navy);color:var(--navy)}
.photo{width:100%;max-width:300px;aspect-ratio:4/5;object-fit:cover;justify-self:end;border:1px solid var(--line);border-radius:4px}
.photo-left{justify-self:start}
.grid-sec{display:grid;grid-template-columns:120px 1fr;gap:28px;padding:56px 7vw;border-bottom:1px solid var(--line);max-width:1200px;margin:0 auto}
.label{font:500 11px ${FONT_STACK_MONO};letter-spacing:.13em;text-transform:uppercase;color:var(--muted);padding-top:8px}
h2{font:700 clamp(24px,3vw,36px)/1.1 ${FONT_STACK_HEAD};margin:0 0 20px;color:var(--navy)}
.copy{max-width:68ch;color:#334250;font-size:16px;line-height:1.8}
.skill-chip{background:#e7edf3;color:var(--navy);border-color:#c6d2df}
.timeline-list{border-top:1px solid var(--line)}
.entry{display:grid;grid-template-columns:160px 1fr;gap:20px;padding:20px 0;border-bottom:1px solid var(--line)}
time{color:var(--muted);font:500 11px ${FONT_STACK_MONO};letter-spacing:.08em;text-transform:uppercase;padding-top:5px}
.entry h3{font:700 18px ${FONT_STACK_HEAD};margin:0 0 6px}
.entry .role{margin:0 0 6px!important;color:#1e3044;font-weight:600}
.entry p{margin:0;color:#465564;font-size:14px;line-height:1.65}
.video-band video{margin-top:14px;width:100%;max-width:860px;border-radius:4px;background:#000}
.contact{display:grid;grid-template-columns:120px 1fr;gap:28px;padding:72px 7vw;max-width:1200px;margin:0 auto}
.mail{font:600 clamp(18px,2.5vw,28px) ${FONT_STACK_HEAD};color:var(--navy);border-bottom:2px solid var(--accent);display:inline-block;padding-bottom:4px}
.phone-link{font:600 18px ${FONT_STACK_HEAD};color:var(--navy);border-bottom:1px solid var(--line)}
.network-links{display:flex;flex-wrap:wrap;gap:12px;margin:24px 0}
.network-link{display:flex;gap:12px;align-items:center;padding:12px 14px;border:1px solid var(--line);background:#fff;border-radius:4px}
.network-mark{width:30px;height:30px;display:grid;place-items:center;background:var(--navy);color:#fff;font-weight:800;font-size:12px;border-radius:3px}
.network-link small{display:block;color:var(--muted);font-size:12px;margin-top:2px}
footer{padding:18px 7vw;display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;border-top:1px solid var(--line);color:var(--muted);font:500 11px ${FONT_STACK_MONO};letter-spacing:.06em;max-width:1200px;margin:0 auto}
@media(max-width:860px){.hero,.grid-sec,.contact,.entry{grid-template-columns:1fr}.photo{justify-self:start}}`;
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
${topHeader}
<main>${renderOrdered(snapshot.sections, blocks)}</main>
${mappeFooterHtml(name, "Nord", appUrl)}
`;
}
function renderMono(snapshot, token, appUrl, preview) {
  const { heroLead, heroIntro, bioBody } = bioParts(snapshot);
  const name = `${snapshot.firstName} ${snapshot.lastName}`.trim();
  const city = snapshot.city?.trim() || "";
  const show = (id) => on(snapshot.sections, id);
  const embedPhoto = isHeroEmbeddedPhoto(snapshot.sections, snapshot.hasPhoto);
  const hasSkills = Boolean(snapshot.skills?.length);
  const hasDocs = snapshot.documents.length > 0;
  let secNum = 0;
  const nextNo = (label) => `${String(++secNum).padStart(2, "0")}_${label}`;
  const blocks = {
    header: `<section class="hero"><div class="inner hero-grid${embedPhoto ? "" : " single"}">
  <div>
    <p class="eyebrow">// ${esc(city || "bewerbungsmappe")}</p>
    <h1>${esc(snapshot.firstName)} <span>${esc(snapshot.lastName)}</span></h1>
    ${heroLead ? `<p class="lead">${esc(heroLead)}</p>` : ""}
    ${heroIntro ? `<p class="copy" style="margin-top:12px">${nl2br(heroIntro)}</p>` : ""}
    <div class="actions no-print">
      ${show("documents") && hasDocs ? quickDocButtons(snapshot.documents, "btn") : ""}
      ${show("contact") ? `<a class="btn ghost" href="#kontakt">Kontakt</a>` : ""}
    </div>
  </div>
  ${embedPhoto ? photoHtml(snapshot, token, preview, "photo") : ""}
</div></section>`,
    photo: !embedPhoto && snapshot.hasPhoto ? `<section class="sec"><div class="inner">${photoHtml(snapshot, token, preview, "photo")}</div></section>` : "",
    bio: bioBody ? `<section class="sec"><div class="inner"><p class="eyebrow">${nextNo("profil")}</p><h2>\xDCber mich</h2><p class="copy">${nl2br(bioBody)}</p></div></section>` : "",
    skills: hasSkills ? `<section class="sec"><div class="inner"><p class="eyebrow">${nextNo("kompetenzen")}</p><h2>Kompetenzen</h2>${skillsChipsHtml(snapshot.skills)}</div></section>` : "",
    career: `<section class="sec"><div class="inner"><p class="eyebrow">${nextNo("werdegang")}</p><h2>Stationen</h2><div class="log">${snapshot.careers.map((c) => {
      const cls = [
        "row",
        c.featured ? "is-featured" : "",
        c.isHighestDegree ? "is-degree" : ""
      ].filter(Boolean).join(" ");
      return `<article class="${cls}"><div class="when">${esc(fmtPeriod(c.startDate, c.endDate, c.isCurrent) || "\u2014")}</div><div>${careerBadges(c)}<h3>${esc(c.employer)}</h3><p class="role">${esc(c.position)}${c.location ? ` \xB7 ${esc(c.location)}` : ""}</p>${c.description ? `<p>${nl2br(c.description)}</p>` : ""}</div></article>`;
    }).join("")}</div></div></section>`,
    references: show("references") && (snapshot.references?.length ?? 0) ? `<section class="sec" id="referenzen"><div class="inner"><p class="eyebrow">${nextNo("referenzen")}</p><h2>Referenzen</h2>${referencesHtml(snapshot)}</div></section>` : "",
    video: snapshot.hasVideo ? `<section class="sec video-band"><div class="inner"><p class="eyebrow">${nextNo("video")}</p><h2>Video-Bewerbung</h2>${videoHtml(snapshot, token, preview)}</div></section>` : "",
    documents: hasDocs ? `<section class="sec" id="dokumente"><div class="inner"><p class="eyebrow">${nextNo("unterlagen")}</p><h2>Dokumente</h2>${documentsListHtml(snapshot.documents, "btn", "btn ghost")}</div></section>` : "",
    contact: `<section class="sec contact" id="kontakt"><div class="inner"><p class="eyebrow">${nextNo("kontakt")}</p><h2>Kontakt</h2>${contactDetailsHtml(snapshot, token, preview, "btn")}</div></section>`
  };
  const css = `${fontFaceCss()}${SHARED_BASE}${REF_CSS}${CRT_CSS}
:root{--bg:#0a0c0b;--fg:#e8f0e4;--lime:#d8f36a;--accent:#d8f36a;--dim:#9eab98;--line:#2a382a}
body{margin:0;background:var(--bg);color:var(--fg);font-family:${FONT_STACK_MONO}}
.inner{max-width:1100px;margin:0 auto}
.hero{padding:68px 6vw 48px;border-bottom:1px solid var(--line)}
.hero-grid{display:grid;grid-template-columns:1.15fr .85fr;gap:36px;align-items:center}
.hero-grid.single{grid-template-columns:1fr}
.eyebrow{font-size:12px;letter-spacing:.08em;color:var(--dim)}
h1{font:800 clamp(36px,6vw,68px)/1 ${FONT_STACK_HEAD};letter-spacing:-.04em;margin:14px 0}
h1 span{color:var(--lime)}
.lead{max-width:52ch;color:#cddac8;font-size:15px;line-height:1.7;font-family:${FONT_STACK_SANS}}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:26px}
.btn{display:inline-flex;align-items:center;padding:11px 15px;border:1px solid var(--lime);background:var(--lime);color:#0b0f0c;font:700 12px ${FONT_STACK_MONO};border-radius:3px}
.btn.ghost{background:transparent;color:var(--lime)}
.photo{width:min(100%,280px);aspect-ratio:1;object-fit:cover;border:1px solid var(--line);border-radius:4px;margin-left:auto}
.sec{padding:56px 6vw;border-bottom:1px solid var(--line)}
h2{font:700 24px ${FONT_STACK_HEAD};margin:10px 0 22px;color:var(--lime)}
.copy{max-width:70ch;color:#cddac8;font-size:15px;line-height:1.75;font-family:${FONT_STACK_SANS}}
.skill-chip{background:#131a15;color:#e8f0e4;border-color:#354735}
.log{display:grid}
.row{display:grid;grid-template-columns:180px 1fr;gap:18px;padding:18px 0;border-top:1px dashed var(--line)}
.when{color:var(--dim);font-size:12px;padding-top:3px}
.row h3{font:700 17px ${FONT_STACK_HEAD};margin:0 0 6px;color:var(--fg)}
.row .role{margin:0 0 6px!important;color:var(--lime);font-size:13px}
.row p{margin:0;color:#b4c2af;font-size:14px;line-height:1.6;font-family:${FONT_STACK_SANS}}
.video-band video{margin-top:14px;width:100%;max-width:860px;border:1px solid var(--line);background:#000}
.mail{font:600 22px ${FONT_STACK_HEAD};color:var(--lime);border-bottom:1px solid var(--lime);display:inline-block;padding-bottom:4px}
.phone-link{font:600 16px ${FONT_STACK_MONO};color:#e8f0e4;border-bottom:1px dashed var(--dim)}
.network-links{display:flex;flex-wrap:wrap;gap:10px;margin:22px 0}
.network-link{display:flex;gap:10px;align-items:center;padding:10px 14px;border:1px dashed var(--line);border-radius:4px}
.network-mark{width:28px;height:28px;display:grid;place-items:center;background:var(--lime);color:#111;font-weight:800;font-size:11px;border-radius:2px}
.network-link small{display:block;color:var(--dim);font-size:11px;margin-top:2px}
footer{padding:16px 6vw;display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;color:var(--dim);font-size:11px;letter-spacing:.08em}
@media(max-width:760px){.hero-grid,.row{grid-template-columns:1fr}.photo{margin-left:0}}`;
  return `<!DOCTYPE html>
<html lang="de"><head>
${headMeta(snapshot, token, appUrl, preview)}
<style>${css}</style>
</head><body>
<main>${renderOrdered(snapshot.sections, blocks)}</main>
${mappeFooterHtml(name, "Mono", appUrl)}
`;
}
var TEMPLATE_RENDERERS = {
  classic: renderClassic,
  modern: renderModern,
  dark: renderDark,
  folio: renderFolio,
  stage: renderStage,
  nord: renderNord,
  mono: renderMono
};
function renderMappeHtml(snapshot, publicationToken, appUrl, opts = {}) {
  const preview = Boolean(opts.preview);
  const template = isPublishTemplate(snapshot.template) ? snapshot.template : "classic";
  const body = TEMPLATE_RENDERERS[template](snapshot, publicationToken, appUrl, preview);
  const includeCrt = Boolean(snapshot.hasVideo && snapshot.videoCrt !== false);
  return `${body}${clientScripts(publicationToken, preview, includeCrt)}</body></html>`;
}
var SECTION_LABELS = {
  header: "Name / Kopf",
  photo: "Foto",
  bio: "Kurzbio",
  skills: "Kompetenzen / Skills",
  career: "Berufserfahrung",
  references: "Referenzen",
  video: "Video",
  documents: "Dokumente",
  contact: "Kontakt"
};
var TEMPLATE_LABELS = {
  classic: "Editorial",
  modern: "Studio",
  dark: "Signal",
  folio: "Folio",
  stage: "Stage",
  nord: "Nord",
  mono: "Mono"
};
var TEMPLATE_HINTS = {
  classic: "Editorial-Papier mit Ink-Hero, Zeitleiste & Lime-Akzent",
  modern: "Kompetenz-Karten auf Sandton im klaren 2-Spalten-Raster",
  dark: "Dunkles Portfolio mit Signal-Akzenten",
  folio: "Split-Layout: sticky Sidebar + scrollbarer Inhalt",
  stage: "Warm-dunkel mit Orange-Spotlight & nummerierten Stationen",
  nord: "Hell, Navy, ruhiges skandinavisches Raster",
  mono: "Tech/Brutalist, Monospace, Lime auf Schwarz"
};
export {
  DEFAULT_SECTIONS,
  PUBLISH_TEMPLATES,
  SECTION_IDS,
  SECTION_LABELS,
  TEMPLATE_HINTS,
  TEMPLATE_LABELS,
  isPublishTemplate,
  normalizeSections,
  parseSectionsJson,
  renderMappeHtml
};
