"use strict";
(()=>{
let S=null,lang=null,view="home",sel=0,extra=null,home=null,LST=null,farmAt={id:0,area:0},spotOff=new Set(),query="",hits=null,folderErr="",timer=0;
let insts=null,inst=null,instKey=null,lo="",gearAt=0,chr=null,shownVersion=null,wasHere="",quick=null,bis=null,bisAsk={cls:0,build:"",phase:0};
const $=s=>document.querySelector(s);
const t=(k,v)=>{let s=I18N[lang][k];if(s===undefined)return k;if(v&&typeof s==="string")for(const a in v)s=s.replaceAll("{"+a+"}",v[a]);return s};
const N=n=>n?(n[lang]||n.en):"";
const nf=(x,d=0)=>x.toLocaleString(lang==="de"?"de-DE":"en-GB",{maximumFractionDigits:d});
const pc=p=>nf(p,p<1?2:1)+(lang==="de"?" %":"%");
function h(tag,a,...kids){
  const [name,...cls]=tag.split("."),e=document.createElement(name||"div");
  if(cls.length)e.className=cls.join(" ");
  for(const k in a||{}){const v=a[k];if(k.startsWith("aria-")){e.setAttribute(k,String(v));continue}if(v==null||v===false)continue;if(k.startsWith("on"))e.addEventListener(k.slice(2),v);else if(k==="class")e.className+=" "+v;else if(k==="data-w"){e.style.width=v+"%"}else if(k==="value")e.value=v;else e.setAttribute(k,v===true?"":v)}
  for(const c of kids.flat(9))if(c!=null&&c!==false&&c!=="")e.append(c.nodeType?c:String(c));
  return e;
}
const api=(p,b)=>fetch("/api/"+p,b===undefined?{}:{method:"POST",headers:{"Content-Type":"application/json","X-GearCompass":"1"},body:JSON.stringify(b)}).then(r=>r.json());
function toast(m){const e=$("#toast");e.textContent=m;e.className="on";clearTimeout(e.t);e.t=setTimeout(()=>e.className="",3200)}
const errText=e=>I18N[lang]["e_"+e]||t("e_other",{x:e});
const money=c=>[[Math.floor(c/1e4),lang==="de"?"G":"g"],[Math.floor(c/100)%100,lang==="de"?"S":"s"],[c%100,lang==="de"?"K":"c"]].filter(x=>x[0]).map(x=>nf(x[0])+" "+x[1]).join(" ")||"0";
const where=p=>p?N(p.zone)+(p.x?` (${nf(p.x,1)} / ${nf(p.y,1)})`:""):"";

const pin=(name,p)=>p&&p.area&&p.x?h("button.linkish.pin",{title:t("mp_show"),onclick(){mapOpen(name,p)}},t("mp_btn")):null;

/* ---------------------------------------------------------------- items: picture, name, tooltip */
const GLYPH={head:"M5 14a7 7 0 0114 0v5h-4v-4H9v4H5z",neck:"M5 4c0 9 4 11 7 12 3-1 7-3 7-12M12 16v4",shoulder:"M3 16c0-6 4-9 9-9s9 3 9 9c-4-3-14-3-18 0z",back:"M7 4h10l3 16-8-3-8 3z",chest:"M6 5l4 2h4l4-2 2 5-3 2v8H7v-8l-3-2z",wrist:"M7 5h10l1 14H6zM7 10h10",hands:"M7 20v-8l-2-3 2-1 2 3V4h2v6h1V3h2v7h1V5h2v9l-2 6z",waist:"M3 9h18v6H3zM10 9h4v6h-4z",legs:"M7 4h10l1 16h-4l-2-10-2 10H6z",feet:"M8 4h5v9l6 4v3H8z",finger:"M12 8a6 6 0 100 12 6 6 0 000-12zM9 4h6l-3 4z",trinket:"M12 3l3 6 6 1-4 5 1 6-6-3-6 3 1-6-4-5 6-1z",weapon:"M19 3L9 13l2 2L21 5zM6 13l5 5M4 20l4-4",ranged:"M6 3c10 3 10 15 0 18M6 3v18M4 12h16M17 9l3 3-3 3",any:"M4 8l8-4 8 4v8l-8 4-8-4zM4 8l8 4 8-4M12 12v8"};
const GROUP={1:"head",2:"neck",3:"shoulder",16:"back",5:"chest",20:"chest",9:"wrist",10:"hands",6:"waist",7:"legs",8:"feet",11:"finger",12:"trinket",13:"weapon",14:"weapon",17:"weapon",21:"weapon",22:"weapon",23:"weapon",15:"ranged",25:"ranged",26:"ranged",28:"ranged"};
function glyph(k){const v=document.createElementNS("http://www.w3.org/2000/svg","svg"),q=document.createElementNS(v.namespaceURI,"path");v.setAttribute("viewBox","0 0 24 24");v.setAttribute("aria-hidden","true");q.setAttribute("d",GLYPH[k]||GLYPH.any);v.append(q);return v}
// the empty slots of the character window; until Wowhead's pictures are there, drawn ones stand in
const SLOTPIC={head:"head",neck:"neck",shoulder:"shoulder",back:"chest",chest:"chest",wrist:"wrists",hands:"hands",waist:"waist",legs:"legs",feet:"feet",finger:"finger",trinket:"trinket",weapon:"mainhand",ranged:"ranged"};
const slotPic=k=>[glyph(k),k==="back"?null:h("img",{src:"/slot/"+SLOTPIC[k],alt:"",onload(){this.classList.add("in")},onerror(){this.remove()}})];
const real=()=>S.chars.length>0; // a character from the game, not just the app's own lists
function ico(id,q,slot,size){
  const e=h("span.ico",{class:"q"+q+" "+(size||"")},glyph(GROUP[slot]||slot));
  if(id)e.append(h("img",{src:"/icon/"+id,alt:"",loading:"lazy",onload(){this.classList.add("in")},onerror(){this.remove()}}));
  return e;
}
/* ---------------------------------------------------------------- scenery, crests, bars */
const SCENE={389:"fire",3065:"cave",2999:"crypt",43:"forest",36:"cave",33:"keep",48:"sea",34:"keep",2998:"desert",2959:"arcane",90:"cave",47:"camp",189:"keep",2970:"sea",129:"camp",3039:"camp",70:"desert",209:"desert",349:"forest",2994:"sea",109:"forest",230:"fire",429:"ruins",2974:"forest",229:"fire",289:"crypt",329:"crypt",3001:"arcane",2981:"snow",249:"fire",3052:"ruins",409:"fire",469:"fire",309:"forest",509:"desert",531:"desert",533:"crypt"};
const RISE=new Set(["fire","camp"]);
// heading over a painted landscape; every page starts with one
function hero(scene,left,right){
  return h("header.hero",{class:RISE.has(scene)?"rise":""},h("img.art",{src:`art/${scene}.jpg`,alt:""}),h("span.motes",{"aria-hidden":"true"},Array.from({length:9},()=>h("i"))),backBtn(),
    h("div.herotext",null,h("div",null,left),right));
}
const CREST={1:"M17 13l5 1 19 25-3 3-21-24zM47 13l-5 1-19 25 3 3 21-24zM14 40l9 9M50 40l-9 9M17 50l4-4M47 50l-4-4",2:"M20 14h24v13H20zM29 27h6v25h-6zM16 17v7M48 17v7M27 47h10",3:"M22 11c22 5 22 37 0 42M22 11v42M14 32h34M41 25l9 7-9 7M14 27v10",4:"M20 12l5 6v19h-7V18zM15 38h13M21 38v12M44 12l-5 6v19h7V18zM36 38h13M42 38v12",5:"M32 9l5.500 17.500L55 32l-17.500 5.500L32 55l-5.500-17.500L9 32l17.500-5.500zM17 17l5 5M47 17l-5 5M17 47l5-5M47 47l-5-5",7:"M36 9L19 35h12l-5 20 19-28H33z",8:"M32 10l5 10 11 2-8 8 2 12-10-6-10 6 2-12-8-8 11-2zM32 40v14M25 50h14",9:"M32 9c4 9 14 14 14 27a14 14 0 01-28 0c0-7 5-9 6-16 4 3 4 6 4 9 3-5 5-11 4-20zM32 37a6 6 0 010 12 6 6 0 010-12",11:"M32 33c8 0 13 7 13 13 0 7-7 7-13 5-6 2-13 2-13-5 0-6 5-13 13-13zM17 23a4 6 0 010 12 4 6 0 010-12zM27 13a4 7 0 010 14 4 7 0 010-14zM38 13a4 7 0 010 14 4 7 0 010-14zM47 23a4 6 0 010 12 4 6 0 010-12z"};
const CCOL={1:"#c79c6e",2:"#f58cba",3:"#abd473",4:"#fff569",5:"#f4f4f4",7:"#2f8bff",8:"#69ccf0",9:"#a794e0",11:"#ff8a24"};
function crest(cls,size){
  const ns="http://www.w3.org/2000/svg",v=document.createElementNS(ns,"svg"),add=(d,c)=>{const q=document.createElementNS(ns,"path");q.setAttribute("d",d);q.setAttribute("class",c);v.append(q)};
  v.setAttribute("viewBox","-6 -6 76 82");v.setAttribute("aria-hidden","true");v.setAttribute("class","crest "+(size||""));v.style.setProperty("--c",CCOL[cls]||"#c9973e");
  add("M32-3l31 9v28c0 19-13 31-31 39C14 65 1 53 1 34V6z","rim");add("M32 3l25 7v24c0 15-10 25-25 32C17 59 7 49 7 34V10z","field");add("M32 3l25 7v24c0 15-10 25-25 32z","shade");add(CREST[cls]||CREST[8],"sign");
  return v;
}
// a bar like the ones for experience and skills in the game
const meter=(a,n,text,kind)=>h("div.meter",{class:kind||"",role:"progressbar","aria-valuemin":0,"aria-valuemax":n,"aria-valuenow":a},h("i",{style:null,"data-w":n?Math.max(0,Math.min(100,100*a/n)):0}),h("span",null,text));
const MARK={boss:"M12 3c5 0 8 3.500 8 8 0 3-1 4.500-3 5.500V20h-3v-2h-1v2h-2v-2h-1v2H7v-3.500C5 15.500 4 14 4 11c0-4.500 3-8 8-8zM8.500 10a1.800 2 0 000 4 1.800 2 0 000-4zM15.500 10a1.800 2 0 000 4 1.800 2 0 000-4z",rare:"M12 2l2.500 6.500L21 11l-6.500 2.500L12 20l-2.500-6.500L3 11l6.500-2.500z",trash:"M5 4l14 14M19 4L5 18M3 16l4 4M21 16l-4 4",shared:"M8 4a3 3 0 010 6 3 3 0 010-6zM16 4a3 3 0 010 6 3 3 0 010-6zM3 19c0-5 3-7 5-7s5 2 5 7M12 13c1-1 2.500-1 4-1 2 0 5 2 5 7",chest:"M3 10c0-4 3-5 5-5h8c2 0 5 1 5 5v9H3zM3 11h18M10 9h4v5h-4z",quest:"M10 3h4l-1 11h-2zM12 17a2 2 0 010 4 2 2 0 010-4z",place:"M12 21c-5-6-7-9-7-12a7 7 0 0114 0c0 3-2 6-7 12zM12 6.500a2.500 2.500 0 010 5 2.500 2.500 0 010-5z"};
function mark(k){const v=glyph("any");v.firstChild.setAttribute("d",MARK[k]||MARK.boss);v.setAttribute("class","mark "+k);return v}
const hover=id=>({onmouseenter(e){tipShow(id,e.currentTarget)},onmouseleave:tipHide,onfocus(e){tipShow(id,e.currentTarget)},onblur:tipHide});
// picture and name of an item; everything that shows an item uses this
function named(x,extra,size){
  return h("div.named",null,h("button.linkish",{"aria-label":N(x.name),tabindex:-1,...hover(x.id),onclick(){open(x.id)}},ico(x.id,x.q,x.slot,size)),
    h("div",null,h("button.linkish",{class:"q"+x.q,...hover(x.id),onclick(){open(x.id)}},N(x.name)),extra));
}
const tips=new Map();let tipFor=null;
const OK=new Set(["TABLE","TBODY","TR","TD","TH","B","SPAN","DIV","BR","SMALL","I","UL","LI","P"]);
// Wowhead sends HTML. Only plain layout tags and known color classes get through, nothing else.
function clean(html){
  const out=document.createDocumentFragment();
  (function walk(from,to){for(const n of from.childNodes){
    if(n.nodeType===3){to.append(n.nodeValue);continue}
    if(n.nodeType!==1||["SCRIPT","STYLE","IFRAME","OBJECT","SVG","TEMPLATE"].includes(n.nodeName.toUpperCase()))continue;
    const e=document.createElement(OK.has(n.nodeName)?n.nodeName:"span");
    const c=[...n.classList].filter(x=>/^(q\d?|indent|money(gold|silver|copper)|whtt-[\w-]+)$/.test(x));
    if(c.length)e.className=c.join(" ");
    walk(n,e);to.append(e);
  }})(new DOMParser().parseFromString(html,"text/html").body,out);
  return out;
}
function ownTip(d){ // until Wowhead answers, or without a network
  const kind=d.class===2?t("wep")[d.sub]:d.class===4&&d.sub>=1&&d.sub<=4&&d.slot!==16?t("arm")[d.sub]:"";
  return [h("div.tn",{class:"q"+d.q},N(d.name)),d.il?h("div.y",null,t("ilvl",{n:d.il})):null,d.bind&&d.bind<4?h("div",null,cap(t("bind"+d.bind))):null,
    d.slot?h("table",null,h("tbody",null,h("tr",null,h("td",null,t("slot")[d.slot]||""),h("th",null,kind?cap(kind):"")))):null,statLines(d).map(x=>h("div",null,x)),d.rl>1?h("div",null,t("t_req",{n:d.rl})):null,
    (d.fx||[]).map(f=>h("div.q2",null,t("fx_"+f.t)+(f[lang]||f.en))),d.set?h("div.y",null,t("set",{x:N(d.set)})):null];
}
const cap=s=>s?s[0].toUpperCase()+s.slice(1):s;
function statLines(i){
  const l=[];
  if(i.dmg)l.push(t("dmg",{a:nf(i.dmg[0]),b:nf(i.dmg[1]),s:nf(i.dmg[2],1),d:nf(i.dmg[3],1)}));
  if(i.armor)l.push(nf(i.armor)+" "+t("armor"));
  for(const k in i.stats||{}){const s=t("stat")[k];if(s&&typeof i.stats[k]==="number")l.push("+"+nf(i.stats[k],2)+(s[0]==="%"?(lang==="de"?"\u00a0":""):" ")+s)}
  return l;
}
function tipDraw(id,at,d){
  const e=$("#tip"),me=[];
  if(d.owned)me.push(h("div",null,t("have_it")));
  for(const g of d.gain||[])me.push(h("div",null,t("t_you",{n:nf(g.v,1),u:unit(g.unit)})+" ",h("i",null,"("+N(g.spec)+")"),g.beaten?h("div",null,h("i",null,cap(t("i_beaten",{x:N(g.beaten)})))):null));
  e.replaceChildren(h("div",null,d.wowhead?clean(d.wowhead):ownTip(d),me.length?h("div.me",null,me):null,d.wowhead?h("div.by",null,"Tooltip: Wowhead"):null));
  e.className="on";
  const r=at.getBoundingClientRect(),w=e.offsetWidth,hh=e.offsetHeight;
  let x=r.right+12,y=r.top-6;
  if(x+w>innerWidth-8)x=r.left-w-12;
  if(x<8){x=Math.max(8,Math.min(r.left,innerWidth-w-8));y=r.bottom+8}
  e.style.left=x+"px";e.style.top=Math.max(8,Math.min(y,innerHeight-hh-8))+"px";
}
let tipMute=0; // the item just opened: its row is still under the mouse, and its page says it all
async function tipShow(id,at){
  if(id===tipMute&&at.closest(".side"))return;tipMute=0;
  tipFor=id;const k=lang+id+"|"+S.char;
  if(tips.has(k))return tipDraw(id,at,tips.get(k));
  await new Promise(r=>setTimeout(r,90)); // passing over a list should not load every item
  if(tipFor!==id)return;
  const d=await api(`tip?id=${id}&lang=${lang}&${cq()}`);
  if(d.wowhead||tips.size<400)tips.set(k,d);
  if(tipFor===id&&at.isConnected)tipDraw(id,at,d);
}
function tipHide(){tipFor=null;$("#tip").className=""}

/* ---------------------------------------------------------------- filters: one bar for all lists, and it is remembered */
let F={slots:[],kinds:[],min:0,armor:false,byD:"",byQ:"",goal:""};
try{F={...F,...JSON.parse(localStorage.gcFilter||"{}")}}catch{}
function setF(v){Object.assign(F,v);try{localStorage.gcFilter=JSON.stringify(F)}catch{}draw()}
const passes=(x,kind)=>(!F.slots.length||F.slots.includes(GROUP[x.slot]))&&(!F.kinds.length||!kind||F.kinds.includes(kind))&&(!F.min||x.gain&&x.gain.v>=F.min||x.goal)&&(!F.armor||!x.low);
const active=()=>F.slots.length||F.kinds.length||F.min||F.armor;
function slotBar(){const tog=k=>F.slots.includes(k)?F.slots.filter(x=>x!==k):[...F.slots,k];
  return h("div.slots",{role:"group","aria-label":t("f_slots")},Object.keys(GLYPH).filter(k=>k!=="any").map(k=>h("button",{"aria-pressed":F.slots.includes(k),title:t("grp")[k],"aria-label":t("grp")[k],onclick(){setF({slots:tog(k)})}},slotPic(k))))}
function pickList(label,opts,cur,on){return h("select",{"aria-label":label,onchange(e){on(e.target.value)}},opts.map(([v,n])=>{const o=h("option",{value:v},n);o.selected=String(cur)===String(v);return o}))}
function filterBar(kinds,orders,order,setOrder){
  const tog=k=>F.kinds.includes(k)?F.kinds.filter(x=>x!==k):[...F.kinds,k];
  return h("div.bar",null,slotBar(),kinds.map(k=>h("button.btn",{"aria-pressed":F.kinds.includes(k),onclick(){setF({kinds:tog(k)})}},t("f_"+k))),
    pickList(t("f_min"),[[0,t("f_min0")],[5,t("f_minn",{n:5})],[10,t("f_minn",{n:10})],[25,t("f_minn",{n:25})]],F.min,v=>setF({min:+v})),
    h("button.btn",{"aria-pressed":F.armor,title:t("f_armorS"),onclick(){setF({armor:!F.armor})}},t("f_armor")),
    active()?h("button.btn.bare2",{onclick(){setF({slots:[],kinds:[],min:0,armor:false})}},t("f_clear")):null,
    orders?h("span.end",null,pickList(t("f_order"),orders.map(o=>[o,t("o_"+o)]),order,setOrder)):null);
}

let loads=0;
const loOf=c=>{try{return JSON.parse(localStorage.gcLo||"{}")[c]||""}catch{return""}};
async function load(){
  const my=++loads,c=S?S.char:"",n=await api("state?char="+encodeURIComponent(c)+"&lo="+encodeURIComponent(lo));
  if(my!==loads)return; // a newer one is on its way
  if(n.char!==c){ // another character: back to the gear chosen for it
    const k=loOf(n.char);
    if(k!==lo){lo=k;if(n.los.length){S=n;return load()}}
  }
  S=n;tips.clear();if(!S.los.some(l=>l.key===lo))lo="";
  if(shownVersion&&shownVersion!==S.version)return location.reload();
  shownVersion=S.version;
  if(!lang){lang=S.lang||(navigator.language.startsWith("de")?"de":"en");if(!S.lang)api("settings",{lang})}
  document.documentElement.lang=lang;document.documentElement.dataset.theme=S.theme||"stone";
  const id=sel,x=id?await api(`item?id=${id}&char=${encodeURIComponent(S.char)}`):null;
  if(id===sel)extra=x; // another item may have been opened meanwhile
  if(LST&&!S.lists.includes(LST))LST=null;
  if(query)await find();
  await fetchView();
  draw();
}
const cq=()=>"char="+encodeURIComponent(S.char)+"&lo="+encodeURIComponent(lo);
let turn=0; // answers to an older click must not replace those to a newer one
async function fetchView(){
  const my=++turn,late=()=>my!==turn;
  if(view==="home"){const r=real()?await api("home?"+cq()):null;if(late())return;home=r}
  if(view==="dungeons"){
    const l=await api("instances?"+cq());if(late())return;insts=l;
    if(instKey&&!instKey.startsWith("@")&&!insts.list.some(i=>i.key===instKey))instKey=null;
    if(!instKey)instKey=S.here||"@quick";
    const q=instKey==="@quick"?await api(`quick?${cq()}`):null;if(late())return;quick=q;
    const i=instKey&&!instKey.startsWith("@")?await api(`instance?key=${encodeURIComponent(instKey)}&${cq()}`):null;if(late())return;inst=i;
  }
  if(view==="character"){const r=await api(`character?slot=${gearAt}&${cq()}`);if(late())return;chr=r}
  if(view==="bis"){const r=await api(`bis?class=${bisAsk.cls||""}&build=${bisAsk.build}&phase=${bisAsk.phase}&${cq()}`);if(late())return;bis=r}
}
/* where you came from: every page keeps its place, the back button of the mouse and Alt+Left work too */
let H=[],at=0;
const sig=()=>[view,view==="goals"?sel||"L"+LST:"",view==="dungeons"?instKey:""].join("|");
const opened=()=>[...document.querySelectorAll(".main details")].map(d=>d.open);
const reopen=o=>{const l=document.querySelectorAll(".main details");if(o.length===l.length)l.forEach((d,k)=>{d.open=o[k]})};
const snap=()=>({view,sel,LST,instKey,gearAt,query,bis:{...bisAsk},farm:{...farmAt},top:$(".main")?.scrollTop||0,side:$(".scroll")?.scrollTop||0,open:opened(),
  name:view==="goals"&&sel&&extra?extra.name:view==="dungeons"&&instKey&&instKey[0]!=="@"&&inst?inst.name:null});
function step(s,was){if(sig()===was)return;H[at]=s;H.length=++at;history.pushState({i:at},"")}
const placeOf=s=>s.name?N(s.name):s.view==="goals"?listName(s.LST):s.view==="dungeons"?t(s.instKey==="@places"?"places":"quick"):t(s.view);
const backBtn=()=>at>0&&H[at-1]&&(view==="goals"&&sel||view==="dungeons"&&H[at-1].view!=="dungeons")?h("button.btn.back",{onclick(){history.back()}},"‹ "+t("back",{x:placeOf(H[at-1])})):null;
addEventListener("popstate",async e=>{
  document.querySelectorAll("dialog").forEach(d=>d.close());
  const i=e.state?.i,s=H[i];H[at]=snap();at=i||0;
  if(!s){view="home";sel=0;await fetchView();draw();return}
  ({view,sel,LST,instKey,gearAt,query}=s);Object.assign(bisAsk,s.bis);farmAt=s.farm;tipMute=0;
  if(LST&&!S.lists.includes(LST))LST=null;
  if(query)await find();else hits=null;
  opening++;const id=sel,x=id?await api(`item?id=${id}&${cq()}`):null;if(id===sel)extra=x;
  await fetchView();if(at!==i)return;draw();reopen(s.open);$(".main").scrollTop=s.top;if($(".scroll"))$(".scroll").scrollTop=s.side;
});
async function go(v,key,list){const s=snap(),was=sig();opening++;if(v==="goals"||v==="home"){query="";hits=null}if(v==="goals"){sel=0;if(list!==undefined)LST=list}view=v;if(key)instKey=key;await fetchView();step(s,was);draw();$(".main").scrollTop=0}
async function find(){const q=query;const r=await api(`search?q=${encodeURIComponent(q)}&char=${encodeURIComponent(S.char)}`);if(q===query)hits=r}
let opening=0;
async function open(id){mapClose();tipMute=id;const s=snap(),was=sig(),my=++opening,x=await api(`item?id=${id}&char=${encodeURIComponent(S.char)}`);if(my!==opening)return;view="goals";sel=id;extra=x;step(s,was);draw();$(".main").scrollTop=0}
async function change(op,items,list=LST||"",n=0){
  const r=await api("op",{char:S.char,items,op,list:list||"",n});
  if(r.error)return toast(errText(r.error));
  toast(op==="add"?t("to_add",{x:listName(list||"")}):t("to_rem"));await load();
}
/* ---------------------------------------------------------------- lists: "" is the first one, null means all of them */
const listName=l=>l===null?t("l_all"):l===""?t("goals"):l;
const onLst=i=>LST===null||(i.list||"")===LST;
async function listOp(op,list,to){const r=await api("op",{char:S.char,op,list,to});if(r.error)toast(errText(r.error));return!r.error}
function ask(title,value,label,done){ // a small window with one field
  const inp=h("input",{type:"text",value:value||"",maxlength:30,"aria-label":title});
  const d=h("dialog.ask",{onclose(){d.remove()}},h("form",{async onsubmit(e){e.preventDefault();if(await done(inp.value.trim()))d.close()}},h("h2",null,title),inp,h("div.acts",null,h("button.btn.prime",null,label),h("button.btn",{type:"button",onclick(){d.close()}},t("cancel")))));
  document.body.append(d);d.showModal();inp.select();
}
const newList=then=>ask(t("l_new"),"",t("l_create"),async n=>{if(!n||!await listOp("newlist",n))return false;n=n.split(/\s+/).join(" ");LST=n;await load();if(then)then(n);return true});
const lists=()=>["",...S.lists];
// one place to put an item on a list, move it and say how many
function listBox(i){
  const NEW="\n",cur=i.onList?i.list||"":LST||"",n=i.need||0;
  const l=h("select",{"aria-label":t("l_on"),onchange(e){const v=e.target.value;if(v===NEW){e.target.value=cur;newList(x=>change("add",[i.id],x,i.need||0));return}if(i.onList)change("add",[i.id],v,n)}},[...lists().map(x=>{const o=h("option",{value:x},listName(x));o.selected=x===cur;return o}),h("option",{value:NEW},t("l_newdots"))]);
  const num=i.mat?h("input.num",{type:"number",min:1,max:99999,value:n||"",placeholder:t("l_n"),"aria-label":t("l_n"),onchange(e){if(i.onList)change("add",[i.id],cur,Math.max(0,+e.target.value||0))}}):null;
  return h("div.listbox",null,h("span",null,t(i.onList?"l_is":"l_to")),l,num,i.onList?h("button.btn",{onclick(){change("remove",[i.id])}},t("onlist")):h("button.btn.prime",{onclick(){change("add",[i.id],l.value===NEW?"":l.value,num?Math.max(0,+num.value||0):0)}},t("add")));
}
const GROUPS=["ready","missing","unsure","closed","blocked","unknown","owned"];
const order=l=>GROUPS.flatMap(g=>l.filter(i=>i.state===g).sort((a,b)=>N(a.name).localeCompare(N(b.name),lang)));

function draw(){
  tipHide();
  const keep=$(".find input")&&$(".find input")===document.activeElement?[$(".find input").selectionStart,$(".find input").selectionEnd]:null;
  const st=$(".scroll")?.scrollTop||0,mt=$(".main")?.scrollTop||0;
  $("#app").replaceChildren(top(),side(),h("main.main",{tabindex:-1},page()));
  if($(".scroll"))$(".scroll").scrollTop=st;$(".main").scrollTop=mt;
  if(keep&&$(".find input")){const i=$(".find input");i.focus();i.setSelectionRange(...keep)}
}
const stand=c=>t("sync",{t:new Date(c.updated*1000).toLocaleString(lang==="de"?"de-DE":"en-GB",{day:"2-digit",month:"2-digit",hour:"2-digit",minute:"2-digit"})});
const GEAR="M10.300 3h3.400l.5 2.600 1.800 1 2.500-.9 1.700 3-2 1.700v2.100l2 1.700-1.700 3-2.500-.9-1.800 1-.5 2.700h-3.400l-.5-2.700-1.800-1-2.500.9-1.700-3 2-1.700v-2.100l-2-1.700 1.700-3 2.500.9 1.800-1zM12 9a3 3 0 100 6 3 3 0 000-6z";
function top(){
  const c=S.chars.find(x=>x.key===S.char);
  return h("header.top",null,
    h("button.brand",{onclick(){go("home")}},h("img",{src:"icon.svg",alt:""}),"GearCompass"),
    h("nav.tabs",{"aria-label":"GearCompass"},["home","goals","dungeons","bis","character"].map(v=>h("button",{"aria-current":view===v,onclick(){go(v)}},t(v)))),
    S.update&&!S.updating?h("button.btn.prime",{onclick(){api("update",{})}},t("upd_btn",{v:S.update.version})):null,
    S.updating?h("span.st.note",{role:"status"},t("upd_run")):null,
    S.chars.length?h("select",{"aria-label":t("character"),onchange(e){S.char=e.target.value;sel=0;lo=loOf(S.char);gearAt=0;load()}},S.chars.map(x=>{const o=h("option",{value:x.key},`${x.name}, ${t("cls")[x.class]||""} ${x.level}`);o.selected=x.key===S.char;return o})):null,
    c?h("span.st.note.when",{title:c.realm},stand(c)):null,
    h("div.lang",null,["de","en"].map(l=>h("button",{"aria-pressed":lang===l,title:l==="de"?"Deutsch":"English",async onclick(){lang=l;document.documentElement.lang=l;draw();await api("settings",{lang:l});load()}},l.toUpperCase()))),
    h("button.btn.bare.gear",{"aria-current":view==="settings",title:t("settings"),"aria-label":t("settings"),onclick(){go("settings")}},(()=>{const v=glyph("any");v.firstChild.setAttribute("d",GEAR);return v})()));
}
function side(){
  if(view==="dungeons")return h("aside.side",null,h("div.scroll",null,instSide()));
  if(view!=="goals"&&view!=="home")return h("aside.side.none",null,h("div.scroll"));
  let list;
  if(query&&hits){
    const links=hits.total>1&&/item[=:/]\d|^[\d\s,;]+$/.test(query);
    list=[h("div.group",null,t(hits.total>60?"hitsmore":"hits",{n:nf(hits.total)})),
      links&&S.char?h("div.find",null,h("button.btn",{onclick(){change("add",hits.hits.map(x=>x.id))}},t("addall",{n:hits.hits.length}))):null,
      hits.hits.length?hits.hits.map(x=>h("div.hit",null,h("button.row",{"aria-current":sel===x.id,...hover(x.id),onclick(){open(x.id)}},ico(x.id,x.q,x.slot,"s"),h("span.nm",{class:"q"+x.q},N(x.name)),h("span"),h("small",null,[x.kind?t("k_"+x.kind):t("slot")[x.slot],x.rl?t("lv",{x:x.rl}):""].filter(Boolean).join(", "))),
        S.char?plus(x.id,x.on,N(x.name)):null)):h("p.group",null,t("nohits"))];
  }else{
    const mine=S.items.filter(i=>onLst(i)&&(!F.goal||GROUP[i.slot]===F.goal));
    list=[h("div.lists",null,[null,...lists()].map(l=>{const n=S.items.filter(i=>l===null||(i.list||"")===l).length;return h("button",{"aria-pressed":view==="goals"&&!sel&&LST===l,onclick(){go("goals",null,l)}},h("span",null,listName(l)),h("b",null,n))}),h("button.new",{onclick(){newList(()=>go("goals"))}},t("l_newdots"))),
      GROUPS.map(g=>{const l=order(mine).filter(i=>i.state===g);
        return l.length?[h("div.group",null,h("span",null,t(!real()&&(g==="ready"||g==="missing"||g==="unsure")?"g_saved":"g_"+g)),h("span",null,l.length)),l.map(i=>h("button.row",{"aria-current":view==="goals"&&sel===i.id,...hover(i.id),onclick(){open(i.id)}},ico(i.id,i.q,i.slot,"s"),h("span.nm",{class:"q"+i.q},N(i.name)),real()?h("span.dot."+g):null,h("small",null,way(i))))]:null})];
  }
  return h("aside.side",null,h("div.find",null,h("input",{type:"search",placeholder:t("find"),"aria-label":t("find"),value:query,oninput(e){query=e.target.value;clearTimeout(timer);if(query.trim().length<2){hits=null;draw();return}timer=setTimeout(async()=>{await find();draw()},160)}}),view==="goals"&&!query&&S.items.length>5?pickList(t("f_slots"),[["",t("f_all")],...Object.keys(GLYPH).filter(k=>k!=="any").map(k=>[k,t("grp")[k]])],F.goal,v=>setF({goal:v})):null),h("div.scroll",null,list));
}
const plus=(id,on,name)=>h("button.btn.plus",{"aria-label":t(on?"onlist":"add")+": "+name,title:t(on?"onlist":"add"),"aria-pressed":!!on,onclick(){change(on?"remove":"add",[id])}},(()=>{const v=glyph("any");v.firstChild.setAttribute("d","M12 2.500l2.900 6.200 6.800.8-5 4.700 1.300 6.700-6-3.300-6 3.300 1.300-6.700-5-4.700 6.800-.8z");return v})());
// what to say about an item in a list
const toDo=w=>w?(w.quests||[]).filter(q=>q.s==="open"||q.s==="log").length:0;
const way=i=>{const n=i.need>0?nf(i.owned)+" / "+nf(i.need):"";return [n,i.mat&&i.vendor?t("m_vendor",{x:money(i.vendor)}):i.mat&&i.zones?i.zones.map(N).join(", "):i.how?t("hs_"+i.how):i.ways.length&&i.state!=="owned"?line(i.ways[0]):t("slot")[i.slot]||"",!i.mat&&i.state!=="owned"&&toDo(i.ways[0])>1?t("qk_left",{n:toDo(i.ways[0])}):""].filter(Boolean).join(", ")};
// one line: what and where
function line(w){
  const at=w.dungeon?N(w.dungeon.name):w.place?N(w.place.zone):"";
  let a=N(w.name);
  if(w.t==="trade")return t("t_trade");
  if(w.t==="pvp")return w.rank?t("pvp",{n:w.rank}):t("pvpv");
  if(w.t==="craft")a=N(w.prof)+": "+a;
  if(w.t==="quest")a=t("q",{x:a});
  if(w.t==="drop"){if(w.kind==="world")a=t("world");if(w.kind==="trash")a=t("trash");if(w.kind==="shared")a=t("shared")}
  if(w.reals)a+=", "+t("realsS",{n:w.reals});
  if((w.reqs||[]).some(r=>r.k==="recipe"&&r.s==="miss"))a+=", "+t("r_miss");
  return a+(at&&at!==a?", "+at:"")+(w.chance?` (${pc(w.chance)})`:"");
}
function page(){
  const n=[];
  if(S.loading)n.push(h("p.notice",null,t("loading")));
  if(S.svErr)n.push(h("p.notice",null,t("sverr")));
  if(S.restart)n.push(h("p.notice",null,t("restart")));
  if(S.pending)n.push(h("p.notice",null,t(S.pending===1?"pending1":"pendingn",{n:S.pending})));
  const c=S.chars.find(x=>x.key===S.char);
  if(c&&!c.scanned&&view==="goals"&&S.items.some(i=>i.ways.some(w=>w.t==="craft"&&!w.order)))n.push(h("p.notice",null,t("prof")));
  let b;
  if(view==="settings")b=settings();
  else if(view==="home")b=homePage();
  else if(view==="goals")b=!sel?listPage():extra&&extra.id===sel?item(extra):null;
  else if(view==="bis")b=bis&&!bis.error?bisPage():null;
  else if(!real())b=setup();
  else if(view==="dungeons")b=!insts?null:instKey==="@places"?places():instKey==="@quick"?quick&&quickPage():inst&&!inst.error?dungeon():null;
  else if(view==="character")b=chr&&chr.slots?character():null;
  if(!b)b=hero("snow",h("h1",null,t("loading")));
  return h("div.page",null,n,b);
}
function folder(){
  const inp=h("input",{type:"text",value:S.wowDir,"aria-label":t("s1"),placeholder:"C:\\Program Files (x86)\\World of Warcraft"});
  const take=async p=>{const r=await api("settings",{wowDir:p});folderErr=r.error?errText(r.error):"";await load()};
  const choose=async e=>{const b=e.currentTarget;b.disabled=true;const r=await api("pick",{});b.disabled=false;if(r.error)toast(errText(r.error));else if(r.path)await take(r.path)};
  return h("div",null,h("div.acts",null,h("button.btn",{class:S.wowDir?"":"prime",onclick:choose},t("s1pick"))),
    h("details.byhand",null,h("summary",null,t("s1hand")),h("form.field",{async onsubmit(e){e.preventDefault();if(inp.value.trim())await take(inp.value)}},inp,h("button.btn",null,t("s1btn")))));
}
async function install(){const r=await api("install",{});if(r.error)toast(errText(r.error));else toast(t("to_inst"));load()}
function setup(){
  return h("div",null,hero("snow",[h("h1",null,t("hello")),h("p.sub",null,t("helloS"))]),setupSteps());
}
function setupSteps(){
  const has=!!S.wowDir;
  return h("div.panel",null,h("ol.route",null,
    h("li.stop",{class:has?"ok":"miss"},h("h3",null,t("s1")),h("p",null,has?t("s1ok",{x:S.wowDir}):t("s1no")),has?null:folder(),folderErr?h("p.err",{role:"alert"},folderErr):null),
    h("li.stop",{class:S.addon?"ok":has?"miss":""},h("h3",null,t("s2")),S.addon?h("p",null,t("s2ok")):h("div.field",null,h("button.btn.prime",{disabled:!has,onclick:install},t("s2btn")))),
    h("li.stop",null,h("h3",null,t("s3")),h("p",null,t("s3S"))),
    h("li.stop.goal",null,h("h3",null,t("s4")),h("p",null,t("s4S")))));
}
function settings(){
  const repo=h("input",{type:"text",value:S.repo,"aria-label":t("set_repo"),placeholder:"github.com/name/GearCompass"});
  const st=S.updating?t("upd_run"):S.update?t("upd_new",{v:S.update.version}):S.updErr?t("upd_err"):S.repo?t("upd_ok",{v:S.version}):t("upd_norepo",{v:S.version});
  return h("div.setup",null,hero("cave",h("h1",null,t("settings"))),
    h("h2.sec",null,t("set_upd")),h("p.lead",null,st),S.update&&N(S.update.notes)?h("p.lead",null,h("b",null,t("upd_notes"))," ",N(S.update.notes)):null,
    h("div.acts",null,S.update?h("button.btn.prime",{disabled:S.updating,onclick(){api("update",{})}},t("upd_btn",{v:S.update.version})):S.repo?h("button.btn",{async onclick(){await api("check",{})}},t("upd_check")):null),
    S.repo&&!S.updErr?null:h("form.field",{async onsubmit(e){e.preventDefault();const r=await api("settings",{repo:repo.value});if(r.error)toast(errText(r.error));await load()}},repo,h("button.btn",null,t("set_save"))),
    h("h2.sec",null,t("set_data")),h("p.lead",null,t("set_dataS",{n:nf(S.count),b:S.build,d:new Date(S.dataDate*1000).toLocaleDateString(lang==="de"?"de-DE":"en-GB")})),S.dataErr?h("p.lead",null,t("to_datafail")):null,
    h("div.acts",null,h("button.btn",{disabled:S.loading,async onclick(){await api("refresh",{})}},t("set_ref"))),
    h("h2.sec",null,t("set_look")),h("div.looks",null,["stone","folio"].map(k=>h("button",{class:k,"aria-pressed":(S.theme||"stone")===k,async onclick(){S.theme=k;document.documentElement.dataset.theme=k;draw();await api("settings",{theme:k})}},t("look_"+k)))),
    h("h2.sec",null,t("set_live")),h("p.lead",null,t("set_liveS")),
    h("label.check",null,(()=>{const b=h("input",{type:"checkbox",async onchange(e){await api("settings",{log:e.target.checked});load()}});b.checked=S.log;return b})(),t("set_liveL")),
    S.logSize>1e6?h("p.lead",null,t("set_logsize",{n:nf(S.logSize/1048576)})):null,
    h("h2.sec",null,t("set_folder")),folder(),folderErr?h("p.err",{role:"alert"},folderErr):null,
    h("div.acts",null,h("button.btn",{disabled:!S.wowDir,onclick:install},t(S.addon?"set_addon":"s2btn"))),
    h("p.foot",null,"GearCompass "+S.version+". "+t("credits")));
}

/* ---------------------------------------------------------------- one item */
function item(i){
  const kind=i.class===2?t("wep")[i.sub]:i.class===4&&i.sub>=1&&i.sub<=4&&i.slot!==16?t("arm")[i.sub]:"";
  const best=i.ways[0],usable=best&&!best.block;
  const need=usable?(best.missing+i.reqs.filter(r=>r.s==="miss"&&!best.reqs.some(b=>b.k===r.k&&b.s==="miss"&&b.n>=r.n)).length):0;
  let head,lead="";
  if(i.state==="owned")head=t("ownedS");
  else if(i.state==="unknown"||i.how&&!best){head=i.mat?t(i.how?"how_"+i.how:"how_none"):t("unknownS");lead=t(i.mat?i.how==="enchant"?"how_enchantL":"how_L":"unknownL")}
  else if(i.state==="closed")head=t("closedS",{x:N(best.closed)});
  else if(i.state==="blocked")head=t("blockedS");
  else if(!real())head=t("nochar");
  else if(need===0&&toDo(best)>1)head=t("questsleft",{n:toDo(best)});
  else if(need===0&&best&&best.t==="trade")head=t("tradehead");
  else if(need===0&&best&&best.open)head=best.open===1?t("unsure1"):t("unsuren",{n:best.open});
  else head=need===0?t("ready"):need===1?t("miss1"):t("missn",{n:need});
  if(usable&&i.state!=="owned")lead=t("best",{x:line(best)});
  const farmed=i.mat&&i.farm; // materials: the map comes first, and the drops are on it
  if(farmed){head=i.need&&i.state!=="owned"?t("mt_need",{a:nf(i.owned),b:nf(i.need)}):real()&&i.owned?t("mt_have",{n:nf(i.owned)}):t("mt_head");lead=i.farm.zones.length&&i.farm.zones.every(z=>z.spots.every(s=>s.kind==="skin"))?t("mt_skin"):i.farm.zones.length>1?t("mt_lead"):""}
  const ways=farmed?i.ways.filter(w=>w.t!=="drop"&&w.t!=="vendor"&&w.t!=="trade"):i.ways,rest=farmed?ways:ways.slice(usable?1:0);
  const sc=best&&best.dungeon?SCENE[best.dungeon.map]:({vendor:"camp",craft:"fire",quest:"forest",pvp:"keep"}[best&&best.t])||"ruins";
  return [hero(sc||"ruins",[h("div",null,h("div.who",null,h("span",{...hover(i.id),tabindex:0},ico(i.id,i.q,i.slot,"l")),h("div",null,h("h1",{class:"q"+i.q},N(i.name)),
        h("p.sub",null,[i.kind?t("k_"+i.kind):t("slot")[i.slot],kind===t("slot")[i.slot]?"":kind,i.il?t("ilvl",{n:i.il}):"",i.rl>1?t("lv",{x:i.rl}):"",i.bind&&i.bind<4?t("bind"+i.bind):""].filter(Boolean).join(", ")))),
        h("div.acts",null,listBox(i),h("a",{href:`https://www.wowhead.com/${lang==="de"?"forever/de":"forever"}/item=${i.id}`,target:"_blank",rel:"noreferrer"},t("wowhead"))))]),
    h("h2.sum",null,head),lead?h("p.lead",null,lead):null,
    farmed?farm(i):null,
    usable&&!farmed?h("div.panel",null,route(best,i)):null,
    !farmed&&i.farm&&i.farm.zones.length&&i.ways.some(w=>w.t==="drop"&&!w.dungeon&&!w.block)?[h("h2.sec",null,t("mp_sec")),farm(i)]:null,
    rest.length?h("h2.sec",null,t("other")):null,
    rest.map(w=>h("details.way",null,h("summary",null,h("b",null,t("t_"+w.t)),h("span",null,w.t==="trade"?"":line(w)),h("span",null,w.block?t("b_"+w.block):"")),h("div.in",null,route(w,i))))];
}
const stop=(s,title,note,...body)=>h("li.stop",{class:s==="group"||s==="note"?"":s},h("h3",null,title," ",note?h("span.st",{class:s},note):null),body);

function route(w,i){
  const out=[];
  for(const r of i?[...i.reqs.filter(r=>r.k==="class"||r.s==="miss"&&!w.reqs.some(b=>b.k===r.k&&b.n>=r.n)),...w.reqs]:w.reqs)out.push(req(r,w));
  if(w.quests)out.push(...chain(w.quests));
  if(w.t==="craft"){
    if(w.order)out.push(stop("note",t("order",{x:N(w.prof)}),"",h("p",null,t("orderS")),h("details",null,h("summary",null,t("r_self",{x:N(w.prof)})),recipe(w))));
    if(w.mats)out.push(mats(w.mats,w,i));
  }
  if(w.t!=="quest"&&!(w.t==="craft"&&w.order))out.push(goal(w,i));
  else if(w.quests&&out.length){out[out.length-1].classList.add("goal");if(w.t05)out[out.length-1].append(h("p",null,t("t05")));if(w.choice)out[out.length-1].append(h("p",null,h("b",null,t("q_choice"))))}
  return h("ol.route",null,out);
}
function req(r,w){
  const s=r.s,x=N(r.name);
  if(r.k==="level")return stop(s,t("level",{n:r.n}),[r.h?t("lvl_have",{h:r.h}):"",t("l_"+r.note)].filter(Boolean).join(", "));
  if(r.k==="class")return stop(s,t("class",{x:Object.entries(t("cls")).filter(([k])=>r.mask&(1<<(k-1))).map(e=>e[1]).join(", ")}));
  if(r.k==="skill")return stop(s,t("skill",{x,n:r.n}),s==="unknown"?"":r.h?t("skill_have",{h:r.h}):t("skill_none"));
  if(r.k==="pvp")return stop(s,t("pvp",{n:r.n}),t("pvpS"));
  if(r.k==="rep")return stop(s,t("rep",{r:t("st")[r.n-1],x}),s==="ok"?"":s==="miss"?t("rep_have",{n:nf(r.mask-(r.h||0))}):t("rep_unknown"),s==="miss"&&(r.h||0)>=0&&r.mask>0?meter(r.h||0,r.mask,`${nf(r.h||0)} / ${nf(r.mask)}`,"rep"):null,
    r.repq?h("div",null,h("p",null,t("repq")),h("ul.sublist",null,r.repq.map(q=>h("li",null,h("b",null,N(q.name))," +"+nf(q.amount)+", "+t("q_from",{n:q.min||1})+(q.place?", "+where(q.place):"")))),h("p",null,t("repkill"))):null);
  if(r.k==="key")return stop(s,t("key",{x}),"",s==="ok"?null:h("p",null,t("k_"+r.note)),
    s!=="ok"&&r.from?h("p",null,t("keyfrom",{x:r.from.map(brief).join("; ")})):null,
    s!=="ok"&&r.quests?h("details",null,h("summary",null,`${t("keyquests")} (${r.quests.filter(q=>q.s==="done").length}/${r.quests.length})`),h("ol.route",null,chain(r.quests))):null);
  if(r.k==="recipe"){
    if(s==="ok"&&!r.note)return stop("ok",t("r_done"));
    const have=(w.pats||[]).find(p=>p.have);
    return stop(have?"miss":s,t("recipe"),s==="unknown"?t(real()?"r_unknown":"r_unknown0"):"",have?h("p",null,h("b",null,t("r_have",{x:N(have.name)}))):recipe(w));
  }
  return stop(s,r.k);
}
function recipe(w){
  const o=[];
  if(w.kind==="auto")o.push(h("p",null,t("r_auto")));
  if(w.train)o.push(h("p",null,t("r_trainer")+": "+w.train.map(brief).join("; ")));
  else if(w.kind==="trainer")o.push(h("p",null,t("r_trainer")));
  for(const p of w.pats||[]){
    o.push(h("p",null,h("b",null,t("r_pattern",{x:N(p.name)}))));
    if(p.ways&&p.ways.length)o.push(h("ul.sublist",null,p.ways.map(x=>h("li",null,h("b",null,t("t_"+x.t))," "+line(x)+(x.price?", "+money(x.price):""),
      x.block?" – "+t("b_"+x.block):"",(x.reqs||[]).filter(r=>r.s!=="ok"&&(r.k==="rep"||r.k==="key"&&r.s==="miss")).map(r=>r.k==="rep"?", "+t("rep",{r:t("st")[r.n-1],x:N(r.name)}):", "+t("key",{x:N(r.name)})),
      x.conf==="classic"||x.kind==="old"?" – "+t(x.kind==="old"?"old":"classic"):""))));
  }
  if(w.kind!=="auto"&&w.kind!=="trainer"&&!(w.pats||[]).some(p=>p.ways&&p.ways.length))o.push(h("p",null,t("r_none")));
  return o;
}
const brief=b=>N(b.name)+(b.place?", "+where(b.place):"")+(b.chance?` (${pc(b.chance)})`:"");
const itemText=m=>h("button.linkish",{...hover(m.id),onclick(){open(m.id)}},ico(m.id,1,"any"),N(m.name));
async function matsOp(op,w,i){
  const list=$(".listbox select")?.value,l=i.onList?i.list||"":list&&lists().includes(list)?list:LST||"";
  const r=await api("op",{char:S.char,op,spell:w.id,list:l});
  if(r.error)return toast(errText(r.error));
  toast(op==="mats"?t("mats_added",{x:listName(l)}):t("mats_gone"));const o=opened();await load();reopen(o);
}
function mats(l,w,i){
  const ok=l.every(m=>m.have>=m.need);
  return stop(real()?(ok?"ok":"miss"):"unknown",ok?t("matsok"):t("mats"),"",table(l),i?S.mats.includes(w.id)?h("div.acts",null,h("span.st.ok",null,t("mats_on")),h("button.btn",{onclick(){matsOp("unmats",w,i)}},t("mats_off"))):h("div.acts",null,h("button.btn",{onclick(){matsOp("mats",w,i)}},t("mats_put"))):null);
}
function table(l){
  return h("table",null,h("thead",null,h("tr",null,h("th",{scope:"col"},t("m_item")),h("th",{scope:"col"},t(real()?"m_have":"m_need")),h("th",{scope:"col"},t("m_from")))),h("tbody",null,l.map(m=>h("tr",null,h("td",null,itemText(m)),h("td.n",{class:real()?(m.have>=m.need?"enough":"short"):""},(real()?nf(m.have)+" / ":"")+nf(m.need)),
    h("td",null,m.vendor?t("m_vendor",{x:money(m.vendor)}):m.zones?m.zones.map(N).join(", "):m.craft?t("m_craft",{x:N(m.craft)}):m.from?brief(m.from):t("m_ah"))))));
}
function chain(qs){
  const done=qs.filter(q=>q.s==="done"),out=[];
  if(done.length>2)out.push(h("li.stop.ok",null,h("details.done",null,h("summary",null,t("q_doneN",{n:done.length})),h("ul",null,done.map(q=>h("li",null,N(q.name)))))));
  for(const q of qs){
    if(q.s==="done"&&done.length>2)continue;
    const st=q.s==="done"?"ok":q.s==="unknown"?"unknown":"miss";
    const v={item:"o_get",npc:"o_kill",talk:"o_talk",object:"o_use"};
    const kind=I18N[lang]["q_kind"+q.kind];
    out.push(stop(st,t("q",{x:N(q.name)}),[t("q_"+q.s),q.s!=="done"&&q.min>1?t("q_from",{n:q.min}):"",kind||"",q.alt?t("q_alt"):""].filter(Boolean).join(", "),
      q.s==="done"?null:h("ul",null,
        q.start?h("li",null,(q.start[0].kind==="item"?t("q_startitem"):t("q_start"))+" ",h("b",null,N(q.start[0].name)),q.start[0].place?", "+where(q.start[0].place):""," ",pin(q.start[0].name,q.start[0].place)):null,
        (q.objs||[]).map(o=>h("li",null,t(v[o.kind])+" ",h("b",null,o.n>1?o.n+"× ":"",o.kind==="item"?h("button.linkish",{...hover(o.id),onclick(){open(o.id)}},N(o.name)):N(o.name)),o.from?(o.kind==="item"?`${t("from")} `+o.from.map(brief).join(", "):", "+where(o.from[0].place)):"")),
        q.end?h("li",null,t("q_end")+" ",h("b",null,N(q.end[0].name)),q.end[0].place?", "+where(q.end[0].place):""," ",pin(q.end[0].name,q.end[0].place)):null)));
  }
  return out;
}
function goal(w,i){
  const p=[],d=w.dungeon,x=N(w.t==="craft"&&i?i.name:w.name);
  let title;
  if(w.t==="vendor"){title=t("buy",{x});if(w.place)p.push([where(w.place)," ",pin(w.name,w.place)]);p.push(w.reals?t("reals",{n:w.reals}):w.price?t("price",{x:money(w.price)}):t("noprice"))}
  else if(w.t==="craft")title=t("craft",{x});
  else if(w.t==="pvp")title=t("pvpget");
  else if(w.t==="trade"){title=t("trade");p.push(t(w.kind==="maybe"?"tradeM":"tradeS"))}
  else{
    title=w.kind==="world"?t("world"):w.kind==="trash"?t("trash"):w.kind==="shared"?t("shared"):w.kind==="cont"?t("container",{x}):w.kind==="obj"||w.name.en==="The Vault"?t("loot",{x}):t("kill",{x});
    if(w.kind==="world"){if(w.lo)p.push(t("worldL",{a:w.lo,b:w.hi}));p.push(t("worldS"))}
    else{
      if(d)p.push([N(d.name),d.pos?t("boss",{a:d.pos,b:d.of}):""].filter(Boolean).join(", "));
      else if(w.place)p.push([where(w.place)," ",pin(w.name,w.place)]);else if(w.kind!=="cont")p.push(t("where_none"));
      if(d)p.push(d.raid?t("raid",{n:d.size.join("/")}):t("dlevel",{a:d.min,b:d.max}));
      else if(w.lo)p.push(t("lv",{x:w.hi>w.lo?w.lo+"–"+w.hi:w.lo}));
      if(w.rank===4||w.rank===2)p.push(t("rare"));
      if(w.kind==="old")p.push(t("old"));
      else if(w.conf==="token")p.push(t("token"));
      else if(w.chance)p.push([t("chance",{p:pc(w.chance)}),t("tries",{n:nf(Math.ceil(100/w.chance))}),w.conf==="classic"?t("classic"):w.seen?t("seen",{n:nf(w.seen)}):""].filter(Boolean).join(", "));
      else if(w.kind!=="cont")p.push(t("listed"));
    }
  }
  return h("li.stop.goal",null,h("h3",null,title),p.map(s=>h("p",null,typeof s==="string"?s[0].toUpperCase()+s.slice(1):s)));
}

/* ---------------------------------------------------------------- where to farm */
const HUE=["#ff5a4d","#4db8ff","#7be05a","#ffb02e","#d57bff","#3fe0c5","#ff8fc7","#f2f2f2"];
// a zone map of the game with the places on it; without the picture the places still show on a grid
function zoneMap(area,name,l){
  const e=h("div.zmap",{role:"img","aria-label":t("mp_alt",{x:N(name)})},h("img",{src:`/map/${area}?${lang}`,alt:"",onerror(){this.remove();e.classList.add("bare")}}));
  for(const [k,s] of [...l.entries()].reverse())for(let i=0;i+1<(s.pts||[]).length;i+=2){
    const d=h("i",{class:s.kind==="vendor"||s.one?"one":"","data-k":k,title:N(s.name)});d.style.left=s.pts[i]/10+"%";d.style.top=s.pts[i+1]/10+"%";d.style.setProperty("--c",HUE[k%HUE.length]);e.append(d);
  }
  return e;
}
function mapClose(){const d=$("dialog.map");if(d)d.close()}
function mapOpen(name,p){
  const d=h("dialog.map",{onclose(){d.remove()},onclick(e){if(e.target===d)d.close()}},h("div",null,h("h2",null,N(name)),h("p.sub",null,where(p)),zoneMap(p.area,p.zone,[{name,one:true,pts:[p.x*10,p.y*10]}]),h("div.acts",null,h("button.btn",{onclick(){d.close()}},t("close")))));
  document.body.append(d);d.showModal();
}
function farm(i){
  const f=i.farm,z=f.zones.find(x=>farmAt.id===i.id&&x.area===farmAt.area)||f.zones[0],out=[];
  if(z){
    const lv=s=>s.lo?t("lv",{x:s.hi>s.lo?s.lo+"–"+s.hi:s.lo}):"";
    const sh=s=>spotOff.has(z.area+s.kind+s.id);
    const map=zoneMap(z.area,z.name,z.spots.map(s=>sh(s)?{...s,pts:[]}:s));
    const focus=k=>map.setAttribute("data-f",k);
    out.push(h("div.panel.farm",null,
      f.zones.length>1?h("div.seg.zones",{role:"group","aria-label":t("mp_zones")},f.zones.map(x=>h("button",{"aria-pressed":x===z,onclick(){farmAt={id:i.id,area:x.area};const m=$(".main").scrollTop;draw();$(".main").scrollTop=m}},N(x.name)))):h("h3.zn",null,N(z.name)),
      h("div.fm",null,map,h("ul.legend",null,z.spots.map((s,k)=>{const li=h("li",{class:sh(s)?"off":"",onmouseenter(){focus(k);map.querySelectorAll("i").forEach(d=>d.classList.toggle("dimmed",+d.dataset.k!==k))},onmouseleave(){map.querySelectorAll("i").forEach(d=>d.classList.remove("dimmed"))}},
        h("button",{"aria-pressed":!sh(s),title:t("mp_hide"),onclick(){const x=z.area+s.kind+s.id;spotOff.has(x)?spotOff.delete(x):spotOff.add(x);const m=$(".main").scrollTop;draw();$(".main").scrollTop=m}},(()=>{const d=h("i",{class:s.kind==="vendor"?"one":""});d.style.setProperty("--c",HUE[k%HUE.length]);return d})(),h("b",null,N(s.name))),
        h("small",null,[t("fk_"+s.kind),s.kind==="vendor"?(s.price?money(s.price):""):lv(s),s.rank>0&&s.rank<4?t("elite"):s.rank===4?t("rare"):"",s.kind==="vendor"||s.kind==="node"&&s.chance>=99?"":s.chance?t("chance",{p:pc(s.chance)}):t("mp_nochance"),s.n>1?t("mp_n",{n:s.n}):""].filter(Boolean).join(", ")));return li})))));
  }
  if(f.inst.length)out.push(h("h2.sec",null,t("mp_inst")),h("ul.sublist",null,f.inst.map(x=>h("li",null,h("b",null,N(x.name)),": ",x.spots.map(s=>N(s.name)+(s.chance?` (${pc(s.chance)})`:"")).join(", ")))));
  if(f.vendors)out.push(h("p.lead.gap",null,t("mp_vendors",{n:f.vendors})));
  if(z||f.inst.length)out.push(h("p.foot",null,t("mp_foot")));
  return out;
}

/* ---------------------------------------------------------------- whole list */
const openItems=()=>S.items.filter(i=>["ready","missing","unsure"].includes(i.state)&&(view!=="goals"||onLst(i)));
function places(){
  const m=new Map();
  for(const i of openItems()){
    const w=i.ways[0];if(i.mat||w.dungeon)continue;
    const n=w.t==="craft"||w.t==="trade"||w.t==="pvp"?t("p_other"):w.dungeon?N(w.dungeon.name):w.place?N(w.place.zone):t("p_other");
    if(!m.has(n))m.set(n,{n,d:w.dungeon,l:[]});m.get(n).l.push([i,w]);
  }
  const l=[...m.values()].sort((a,b)=>(a.n===t("p_other"))-(b.n===t("p_other"))||b.l.length-a.l.length||a.n.localeCompare(b.n));
  if(!l.length)return h("div.setup",null,h("h1",null,t("places")),h("p.lead",null,t("p_empty")));
  return [hero("snow",[h("h1",null,t("places")),h("p.sub",null,t("p_sub"))]),h("div.panel",null,l.map(g=>h("section.place",null,h("h2",null,mark("place"),g.n),
    h("p",null,[t(g.l.length===1?"count1":"countn",{n:g.l.length}),g.d?(g.d.raid?t("raid",{n:g.d.size.join("/")}):t("dlevel",{a:g.d.min,b:g.d.max})):""].filter(Boolean).join(", ")),
    h("ul",null,g.l.sort((a,b)=>(a[1].dungeon?.pos||99)-(b[1].dungeon?.pos||99)).map(([i,w])=>h("li",null,named(i,null,"s"),h("span",null,w.dungeon||w.place?(w.t==="quest"?t("q",{x:N(w.name)}):w.kind==="trash"?t("trash"):w.kind==="shared"?t("shared"):N(w.name))+(w.chance?` (${pc(w.chance)})`:""):line(w))))))))];
}
function listPage(){
  const l=S.items.filter(onLst),own=LST&&LST!=="",have=l.filter(i=>i.state==="owned").length;
  const head=hero("ruins",[h("h1",null,listName(LST)),h("p.sub",null,l.length?[t(l.length===1?"count1":"l_count",{n:l.length}),have?t("l_have",{n:have}):""].filter(Boolean).join(", "):t("l_empty"))],
    own?h("div.acts",null,h("button.btn",{onclick(){ask(t("l_rename"),LST,t("set_save"),async n=>{if(n===LST)return true;if(!n||!await listOp("rename",LST,n))return false;LST=n.split(/\s+/).join(" ");await load();return true})}},t("l_rename")),
      h("button.btn",{async onclick(e){const b=e.currentTarget;if(!b.sure){b.sure=1;b.textContent=t(l.length?"l_sure":"l_sure0",{x:t("goals")});return}if(await listOp("dellist",LST)){LST=null;await load()}}},t("l_del"))):null);
  if(!l.length)return [head,h("p.lead.gap",null,t("emptyS"))];
  const mt=l.filter(i=>i.mat);
  return [head,h("div.panel",null,h("ul",null,order(l).map(i=>h("li.loot.lst",{class:"g"+i.q+(i.state==="owned"?" dim":"")},named(i,h("small",null,way(i))),h("span.st",{class:i.state==="ready"?"ok":i.state==="missing"?"miss":"note"},i.mat&&i.state!=="owned"||!real()&&["ready","missing","unsure"].includes(i.state)?"":t("gs_"+i.state)),plus(i.id,true,N(i.name)))))),
    todo(mt)];
}
function homePage(){
  const c=S.chars.find(x=>x.key===S.char),open=S.items.filter(i=>i.state!=="owned"),now=order(open.filter(i=>i.state==="ready"||i.mat)).slice(0,6);
  const head=c?hero(c.faction==="Horde"?"camp":"keep",h("div.who",null,crest(c.class,"m"),h("div",null,h("h1",null,c.name),h("p.sub",null,`${t("cls")[c.class]}, ${t("lv",{x:c.level})}, ${c.realm}. ${stand(c)}`),home&&home.here?h("p.big",null,t("h_here",{x:N(home.here)})):null)))
    :hero("snow",[h("h1",null,"GearCompass"),h("p.sub",null,t("h_sub"))]);
  const sec=(k,go2,label)=>h("h2.sec.more",null,h("span",null,t(k)),go2?h("button.linkish",{onclick:go2},label):null);
  const out=[head];
  if(c&&S.local)out.push(h("p.notice.gap",null,t(S.local===1?"h_import1":"h_import",{n:S.local})," ",h("button.btn",{async onclick(){const r=await api("op",{char:S.char,op:"import"});if(r.error)toast(errText(r.error));await load()}},t("h_importB",{x:c.name}))));
  out.push(sec("goals",S.items.length?()=>go("goals",null,null):null,t("h_all",{n:S.items.length})));
  if(!S.items.length)out.push(h("p.lead",null,t("h_none")));
  else if(!now.length)out.push(h("p.lead",null,t(open.length?"h_nonow":"h_done")));
  else out.push(c?h("p.lead",null,t("h_now")):null,h("div.panel",null,h("ul",null,now.map(i=>h("li.loot.lst",{class:"g"+i.q},named(i,h("small",null,way(i))),h("span.st.note",null,S.lists.length?listName(i.list||""):""),plus(i.id,true,N(i.name)))))));
  if(c&&home){
    if(!home.gear)out.push(h("p.notice.gap",null,t("nogear")));
    if(S.los.length>1)out.push(h("div.forgear",null,h("span",null,t("lo_for")),loSeg()));
    if(home.quick&&home.quick.length)out.push(sec("quick",()=>go("dungeons","@quick"),t("h_more")),h("div.panel",null,h("ul",null,home.quick.map(x=>loot(x,home.unit,null,quickNote(x))))));
    if(home.inst&&home.inst.length)out.push(sec("h_inst",()=>go("dungeons"),t("h_more")),h("div.tiles",null,home.inst.map(i=>h("button",{onclick(){go("dungeons",i.key)}},h("img",{src:`art/${SCENE[i.map]||"keep"}_s.jpg`,alt:""}),h("b",null,N(i.name)),
      h("span",null,[i.ups?t(i.ups===1?"i_ups1":"i_ups",{n:i.ups}):"",i.goals?t(i.goals===1?"i_goal":"i_goals",{n:i.goals}):""].filter(Boolean).join(", "))))));
  }
  if(!c)out.push(h("h2.sec",null,t("hello")),h("p.lead",null,t("h_connect")),setupSteps());
  return out;
}
function todo(mt){
  const reqs=new Map(),keys=new Map(),rec=[],mat=new Map(),qs=new Map();let more=false;
  for(const i of mt)if(i.state!=="owned")mat.set(i.id,{id:i.id,name:i.name,have:i.owned,need:i.need||1,zones:i.zones,vendor:i.vendor||0});
  for(const i of openItems()){
    if(i.mat)continue;
    const w=i.ways[0],nm=N(i.name);
    for(const r of [...i.reqs,...w.reqs]){
      if(r.s!=="miss"&&!(r.k==="recipe"&&(r.s==="unknown"||r.note))&&!(r.k==="key"&&r.s!=="ok"))continue;
      if(r.k==="recipe"){rec.push([i,w,r]);continue}
      const m=r.k==="key"?keys:reqs,id=r.k+(r.id||0),o=m.get(id);
      if(!o)m.set(id,{r,w,f:new Set([nm])});else{o.f.add(nm);if(r.n>(o.r.n||0))o.r=r}
    }
    if(!S.mats.includes(w.id))for(const x of w.mats||[]){more=true;const o=mat.get(x.id);if(o)o.need+=x.need;else mat.set(x.id,{...x})}
    for(const q of w.quests||[])if(q.s!=="done"){const o=qs.get(q.id);if(o)o.f.add(nm);else qs.set(q.id,{q,f:new Set([nm])})}
  }
  const fr=(e,f)=>{e.append(h("p",null,t("t_for",{x:[...f].join(", ")})));return e};
  const sec=(k,l)=>l.length?[h("h2.sec",null,t(k)),h("div.panel",null,h("ol.route",null,l))]:null;
  const ml=more?[...mat.values()].filter(m=>m.have<m.need):[]; // the list itself already shows the rest
  if(!reqs.size&&!keys.size&&!rec.length&&!ml.length&&!qs.size)return null;
  return [
    sec("t_char",[...reqs.values()].map(o=>fr(req(o.r,o.w),o.f))),
    sec("t_keys",[...keys.values()].map(o=>fr(req(o.r,o.w),o.f))),
    sec("t_rec",rec.map(([i,w,r])=>{const e=req(r,w);e.querySelector("h3").prepend(N(w.name)+": ");return e})),
    ml.length?[h("h2.sec",null,t("t_mats")),h("div.panel",null,table(ml.sort((a,b)=>N(a.name).localeCompare(N(b.name)))))]:null,
    sec("t_quests",[...qs.values()].map(o=>fr(chain([o.q])[0],o.f)))];
}

/* ---------------------------------------------------------------- dungeons and raids */
function instGroups(){
  const l=insts.list,has=i=>i.ups||i.goals,by=(a,b)=>b.ups-a.ups||b.min-a.min;
  return [["i_raid",l.filter(i=>i.raid&&i.fit!==2)],["i_fit",l.filter(i=>!i.raid&&i.fit===0).sort(by)],["i_low",l.filter(i=>!i.raid&&i.fit===1).sort((a,b)=>b.min-a.min)],["i_high",l.filter(i=>i.fit===2)]]
    .sort((a,b)=>(a[0]==="i_raid"&&!a[1].some(has))-(b[0]==="i_raid"&&!b[1].some(has))).filter(g=>g[1].length).map(([k,l])=>({k,l}));
}
function instSide(){
  if(!insts)return null;
  const other=openItems().filter(i=>!i.mat&&!i.ways[0].dungeon).length;
  return [h("button.row.over",{"aria-current":instKey==="@quick",onclick(){go("dungeons","@quick")}},h("span.thumb",null,h("img",{src:"art/camp_s.jpg",alt:""})),h("span.nm",null,t("quick")),h("span"),h("small",null,t("quickS"))),instGroups().map(g=>[h("div.group",null,h("span",null,t(g.k))),g.l.map(i=>h("button.row",{"aria-current":instKey===i.key,onclick(){go("dungeons",i.key)}},
      h("span.thumb",{class:S.here===i.key?"here":""},h("img",{src:`art/${SCENE[i.map]||"keep"}_s.jpg`,alt:"",loading:"lazy"})),h("span.nm",null,N(i.name)),i.ups?h("span.count",{title:t("i_ups",{n:i.ups})},"+"+i.ups):h("span"),
      h("small",null,[S.here===i.key?t("i_here"):"",i.min===i.max?t("lv",{x:i.min}):t("lvrange",{a:i.min,b:i.max}),i.goals?t(i.goals===1?"i_goal":"i_goals",{n:i.goals}):""].filter(Boolean).join(", "))))]),
    other?[h("div.group",null,t("i_other")),h("button.row",{"aria-current":instKey==="@places",onclick(){go("dungeons","@places")}},h("span.thumb",null,h("img",{src:"art/snow_s.jpg",alt:""})),h("span.nm",null,t("places")),h("span.count",null,other))]:null];
}
const unit=u=>t("u_"+u);
function dungeon(){
  const i=inst,c=S.chars.find(x=>x.key===S.char);
  const facts=[i.raid?t("raid",{n:i.size.join("/")}):t("dlevel",{a:i.min,b:i.max}),S.here===i.key?t("i_here"):""].filter(Boolean).join(", ");
  const reqs=i.reqs.filter(r=>r.s!=="ok"),out=[hero(SCENE[i.map]||"keep",[h("h1",null,N(i.name)),h("p.sub",null,facts[0].toUpperCase()+facts.slice(1)),c?h("p.big",null,i.total?t(i.total===1?"i_total1":"i_total",{n:i.total}):c.level<i.min?t("i_later",{n:i.min}):t("i_none")):null],
    c?loSeg():null)];
  if(!c)return [out,h("p.lead",null,t("i_nochar"))];
  if(!insts.gear)out.push(h("p.notice",{class:"gap"},t("nogear")));
  if(reqs.length)out.push(h("ol.route",null,reqs.map(r=>req(r,{}))));
  const ord=["boss","gain","chance"].includes(F.byD)?F.byD:"boss";
  out.push(filterBar(["bossk","questk"],["boss","gain","chance"],ord,v=>setF({byD:v})));
  const bosses=i.bosses.map(b=>({b,l:b.items.filter(x=>passes(x,"bossk"))})).filter(x=>x.l.length),qs=i.quests.map(q=>({q,l:q.items.filter(x=>passes(x,"questk"))})).filter(x=>x.l.length);
  const bn=b=>b.kind==="trash"?t("trashname"):b.kind==="shared"?t("shared"):N(b.name);
  let body;
  if(ord==="boss")body=[bosses.map(({b,l})=>h("section.boss",null,h("h2",null,mark(b.kind),bn(b),b.kind==="rare"?h("span.st.note",null,t("rare")):null),h("ul",null,l.map(x=>loot(x,i.unit))))),
    qs.length?h("h2.sec",null,t("i_quests")):null,qs.map(({q,l})=>h("section.boss",null,h("h2",null,mark("quest"),N(q.step.name)),
      h("p.sub",null,[t("q_"+q.step.s),q.step.start?t("q_start")+" "+brief(q.step.start[0]):"",q.left?t(q.left===1?"i_left1":"i_left",{n:q.left}):""].filter(Boolean).join(", ")),h("ul",null,l.map(x=>loot(x,i.unit)))))];
  else{
    const v=x=>x.beaten?-1:ord==="gain"?x.gain?x.gain.v:0:x.chance||0;
    const all=[...bosses.flatMap(({b,l})=>l.map(x=>[x,bn(b)])),...qs.flatMap(({q,l})=>l.map(x=>[x,t("q",{x:N(q.step.name)})]))].sort((a,b)=>v(b[0])-v(a[0]));
    body=h("ul",null,all.map(([x,from])=>loot(x,i.unit,from)));
  }
  const any=bosses.length||qs.length;
  if(any||i.total)out.push(h("div.panel",null,any?body:h("p.lead",null,t("f_none"))));
  out.push(h("p.foot",null,t(c.level<60?"rate_low":"rate_max")));
  return out;
}
function loot(x,u,from,note){
  return h("li.loot",{class:(x.beaten?"dim ":"")+"g"+x.q},
    named(x,[x.goal?h("span.flag",null,t("i_isgoal")):null,h("small",null,from?h("span",null,from,", "):null,[t("slot")[x.slot],x.beaten?t("i_beaten",{x:N(x.beaten)}):x.gain?(x.over?t("i_over",{x:N(x.over)}):t("i_empty")):"",x.token?t("i_token"):"",x.gain&&x.gain.extra?t("i_extra"):""].filter(Boolean).join(", ")),note]),
    h("span.gain",null,x.gain&&!x.beaten?["+"+nf(x.gain.v,1)," ",h("small",null,unit(u))]:""),
    h("span.ch",null,x.chance?pc(x.chance):""),
    plus(x.id,S.items.some(s=>s.id===x.id),N(x.name)));
}
// for which gear upgrades are shown: worn, or one of the saved sets
const loName=l=>l.key===""&&S.los.some(x=>x.set)?t("lo_worn"):N(l.name);
const loSeg=()=>S.los.length<2?h("div.seg",null,h("button",{"aria-pressed":true},loName(S.los[0])),h("button.ghost",{onclick(){go("character")}},t("lo_more"))):S.los.length<4?h("div.seg",{role:"group","aria-label":t("lo_for")},S.los.map(l=>h("button",{"aria-pressed":S.lo===l.key,title:N(l.spn),onclick(){pickLo(l.on?"":l.key)}},loName(l)))):
  h("label.lopick",null,h("span",null,t("lo_for")),pickList(t("lo_for"),S.los.map(l=>[l.key,loName(l)]),S.lo,k=>pickLo((S.los.find(l=>l.key===k)||{}).on?"":k)));
const quickNote=x=>h("small",null,h("span.src",null,t("f_"+x.t)),x.t==="quest"?[t("q",{x:N(x.src)}),", ",x.left>1?t("qk_left",{n:x.left}):t("qk_one"),x.log?", "+t("q_log"):"",x.dungeon?", "+N(x.dungeon):x.place?", "+where(x.place):""]
    :x.t==="vendor"?[N(x.src),", ",where(x.place),", ",money(x.price)]:[N(x.src),", ",x.lack?t(x.lack===1?"qk_lack1":"qk_lack",{n:x.lack}):t("matsok")]);
function quickPage(){
  const o=["fast","gain","ratio"].includes(F.byQ)?F.byQ:"fast",by={fast:(a,b)=>a.effort-b.effort||b.gain.v-a.gain.v,gain:(a,b)=>b.gain.v-a.gain.v,ratio:(a,b)=>b.gain.v/b.effort-a.gain.v/a.effort}[o];
  const l=quick.items.filter(x=>passes(x,x.t)).sort(by);
  const note=quickNote;
  return [hero("camp",[h("h1",null,t("quick")),h("p.sub",null,t("quickL")),h("p.big",null,t("i_ups",{n:nf(quick.items.length)}))],loSeg()),
    insts.gear?null:h("p.notice",{class:"gap"},t("nogear")),
    filterBar(["quest","vendor","craft"],["fast","gain","ratio"],o,v=>setF({byQ:v})),
    l.length?h("div.panel",null,h("ul",null,l.slice(0,120).map(x=>loot(x,quick.unit,null,note(x))))):h("p.sum",null,t(quick.items.length?"f_none":"qk_none")),
    l.length>120?h("p.foot",null,t("qk_more",{n:120,m:l.length})):null,
    h("p.foot",null,t("qk_foot")+(quick.scanned?"":" "+t("prof")))];
}

/* ---------------------------------------------------------------- best in slot */
function bisPage(){
  const b=bis,cls=b.all.find(x=>x.class===b.class),sl=b.slots.filter(s=>!F.slots.length||F.slots.includes(s.slot==="offhand"?"weapon":s.slot));
  const ask=v=>{Object.assign(bisAsk,v);go("bis")};
  const want=b.slots.flatMap(s=>s.items.filter(i=>i.pick&&i.state!=="owned"&&!i.goal).map(i=>i.id));
  const got=b.slots.reduce((n,s)=>n+s.items.filter(i=>i.pick&&i.state==="owned").length,0),all=b.slots.reduce((n,s)=>n+s.items.filter(i=>i.pick).length,0);
  const how=x=>x.state==="owned"?h("span.have",null,t("have_it")):x.way?(x.way.block?t("b_"+x.way.block):line(x.way)):t("g_unknown");
  return [hero("arcane",h("div.who",null,crest(b.class,"m"),h("div",null,h("h1",null,t("bis")),h("p.sub",null,t("b_sub")))),
      h("div.seg",{role:"group","aria-label":t("b_phase")},[0,1].map(p=>h("button",{"aria-pressed":bisAsk.phase===p,onclick(){ask({phase:p})}},t("b_p"+p))))),
    h("div.bar",null,pickList(t("b_class"),b.all.map(x=>[x.class,t("cls")[x.class]]),b.class,v=>ask({cls:+v,build:""})),pickList(t("c_spec"),cls.builds.map(x=>[x.id,N(x.name)]),b.build,v=>ask({cls:b.class,build:v})),slotBar(),
      F.slots.length?h("button.btn",{onclick(){setF({slots:[]})}},t("f_clear")):null,
      b.mine&&want.length?h("span.end",null,h("button.btn.prime",{onclick(){change("add",want)}},t(want.length===1?"b_goal1":"b_goal",{n:want.length}))):null),
    b.mine?meter(got,all,t("b_have",{a:got,n:all}),"xp"):null,
    h("div.panel",null,sl.map(s=>{const p=s.items.filter(i=>i.pick),a=s.items.filter(i=>!i.pick);
      return h("section.bis",null,h("b",null,t("grp")[s.slot]),h("div",null,p.map(x=>h("div.pick",{class:"g"+x.q},named(x,h("small",null,how(x))),plus(x.id,S.items.some(i=>i.id===x.id),N(x.name)))),
        a.length?h("details.alts",{open:!p.length},h("summary",null,t(a.length===1?"b_alt1":"b_alt",{n:a.length})),a.map(x=>h("div.pick",null,named(x,h("small",null,how(x)),"s"),plus(x.id,S.items.some(i=>i.id===x.id),N(x.name))))):null))})),
    h("p.foot",null,t("b_foot"))];
}

/* ---------------------------------------------------------------- character */
/* like the character window of the game: slots around the hero, saved sets on the right; a click on a slot shows what is better */
const SLOTG={1:"head",2:"neck",3:"shoulder",15:"back",5:"chest",4:"chest",19:"back",9:"wrist",10:"hands",6:"waist",7:"legs",8:"feet",11:"finger",12:"finger",13:"trinket",14:"trinket",16:"weapon",17:"weapon",18:"ranged"};
const slotOf=n=>n===12?11:n===14?13:n; // two rings share one list
const picIco=(n,g,size)=>{const e=h("span.ico",{class:size||""},glyph(g));if(n)e.append(h("img",{src:"/pic/"+n,alt:"",onload(){this.classList.add("in")},onerror(){this.remove()}}));return e};
async function pickLo(k){lo=k;gearAt=0;try{localStorage.gcLo=JSON.stringify({...JSON.parse(localStorage.gcLo||"{}"),[S.char]:k})}catch{}
  const m=$(".main").scrollTop;await load();$(".main").scrollTop=m}
async function pickSlot(n){gearAt=gearAt===n?0:n;const m=$(".main").scrollTop;await fetchView();draw();$(".main").scrollTop=m}
function gearSlot(n){
  const x=chr.slots.find(y=>y.slot===n),k=slotOf(n),plain=n===4||n===19,g=SLOTG[n],name=t("eq")[n];
  const pic=x.id?(x.pic?picIco(x.pic,g,"q"+x.q):ico(x.id,x.q,g)):h("span.ico.none",null,glyph(g));
  return h("div.eq",{class:gearAt===k?"at":""},plain?h("span.slotb",{title:name},pic):h("button.slotb",{"aria-pressed":gearAt===k,"aria-label":t("c_ups",{x:name}),...(x.id?hover(x.id):{title:t("c_ups",{x:name})}),onclick(){pickSlot(k)}},pic,x.better?h("i.arrow",{"aria-hidden":"true"}):null),
    h("div",null,h("span.sl",null,name+(x.il?", "+x.il:"")),x.id?(x.pic?h("span",{class:"q"+x.q},N(x.name)):h("button.linkish",{class:"q"+x.q,...hover(x.id),onclick(){open(x.id)}},N(x.name))):h("span.st.note",null,t("c_empty")),
      x.better?h("span.up",null,t(x.better.bank?"c_bank":"c_bag")+" ",h("button.linkish",{class:"q"+x.better.q,...hover(x.better.id),onclick(){open(x.better.id)}},N(x.better.name)),` +${nf(x.better.v,1)}`):null));
}
function setList(){
  const sets=S.los.filter(l=>l.set),row=l=>h("button.gset",{"aria-pressed":S.lo===l.key,onclick(){pickLo(l.on?"":l.key)}},l.set?picIco(l.icon,"chest"):crest(S.chars.find(x=>x.key===S.char).class,"xs"),
    h("span",null,h("b",null,l.set||!sets.length?N(l.name):l.key===""?t("lo_worn"):N(l.name)),h("small",null,[l.key==="2"?t("c_second"):l.set||sets.length?N(l.spn):t("lo_worn"),l.gone?t(l.gone===1?"lo_gone1":"lo_gone",{n:l.gone}):""].filter(Boolean).join(", "))),l.on?h("i.check",{title:t("lo_on"),role:"img","aria-label":t("lo_on")}):null);
  return h("div.sets",null,h("h2",null,t("lo_sets")),S.los.map(row),sets.length?null:h("p",null,t(chr.asked?"lo_none":"lo_ask")));
}
function character(){
  const c=S.chars.find(x=>x.key===S.char),l=chr.slots,cur=S.los.find(x=>x.key===S.lo)||S.los[0],sets=S.los.some(x=>x.set);
  const opts=(auto,now,on,label)=>h("select",{"aria-label":label,async onchange(e){await on(e.target.value);await load()}},h("option",{value:""},auto),chr.builds.map(b=>{const o=h("option",{value:b.id},N(b.name));o.selected=now===b.id;return o}));
  const two=chr.chosen||["",""],save=(n,v)=>{const x=[...two];x[n]=v;return api("settings",{char:S.char,specs:x})};
  const talents=chr.tree?t("c_auto",{x:N(chr.main)}):t("c_noauto",{x:N(chr.main)});
  const rate=cur.set?opts(t("c_noauto",{x:N(cur.guess)}),cur.auto?"":cur.spec,v=>api("settings",{char:S.char,set:N(cur.name),spec:v}),t("c_rate")):cur.key==="2"?opts(t("c_none"),two[1],v=>save(1,v),t("c_rate")):opts(talents,two[0],v=>save(0,v),t("c_rate"));
  const better=l.filter(x=>x.better),il=l.filter(x=>x.il&&x.slot!==4&&x.slot!==19),avg=il.length?il.reduce((n,x)=>n+x.il,0)/il.length:0;
  const who=cur.set?N(cur.name):cur.key==="2"?N(cur.name):t("lo_worn");
  return [hero(c.faction==="Horde"?"camp":"keep",h("div.who",null,crest(c.class,"m"),h("div",null,h("h1",null,c.name),h("p.sub",null,`${t("cls")[c.class]}, ${t("lv",{x:c.level})}, ${c.realm}. ${stand(c)}`)))),
    chr.gear?null:h("p.notice",{class:"gap"},t("nogear")),
    h("div.gearwin",{class:c.faction==="Horde"?"horde":""},h("div.doll",null,
      h("div.col",null,[1,2,3,15,5,4,19,9].map(gearSlot)),
      h("div.mid",null,h("h2",null,who),avg?h("p.avg",null,t("c_avg",{n:nf(avg,0)})):null,h("div.rays",null,crest(c.class,"l")),
        h("p",null,better.length?t(better.length===1?"c_better1":"c_better",{n:better.length}):t(cur.on?"c_best":"c_bestset")),h("label",null,h("span",null,t("c_rate")),rate),
        sets?null:h("label",null,h("span",null,t("c_second")),opts(t("c_none"),two[1],v=>save(1,v),t("c_second")))),
      h("div.col.r",null,[10,6,7,8,11,12,13,14].map(gearSlot)),h("div.arms",null,[16,17,18].map(gearSlot))),setList()),
    h("p.foot",null,t("c_live")),
    h("h2.sec.more",null,h("span",null,gearAt?t("c_ups",{x:t("eq1")[gearAt]||t("eq")[gearAt]}):t("c_upsall")),gearAt?h("button.linkish",{onclick(){pickSlot(gearAt)}},t("f_all")):h("button.linkish",{onclick(){go("dungeons")}},t("c_where"))),
    chr.ups.length?h("div.panel",null,h("ul",null,chr.ups.map(x=>loot(x,chr.unit,null,h("small",null,h("span.src",null,t("t_"+x.way.t)),x.way.t==="trade"?"":line(x.way),x.state==="missing"&&!(x.way.reqs||[]).some(r=>r.k==="recipe"&&r.s==="miss")?[", ",h("span.st.miss",null,t("gs_missing"))]:x.state==="unsure"?[", ",h("span.st.note",null,t("gs_unsure"))]:null))))):h("p.lead",null,t("c_noups")),
    h("h2.sec",null,t("c_prof")),c.skills.length?h("div.profs",null,c.skills.map(p=>meter(p.n,300,`${N(p.name)} ${p.n} / 300`,"skill"))):h("p.lead",null,t("skill_none")),
    h("p.foot",null,t(chr.low?"rate_low":"rate_max")+(chr.bank?"":" "+t("c_nobank")))];
}
const es=new EventSource("/api/events");
let was=false,namesT=0;
es.onmessage=async e=>{
  if(e.data==="hello"){if(was)load();was=true;return}
  if(e.data==="here"){
    S=await api("state?"+cq());
    if(S.here&&S.here!==wasHere&&document.activeElement?.tagName!=="INPUT"){wasHere=S.here;const s=snap(),was=sig();instKey=S.here;view="dungeons";step(s,was)}
    if(!S.here)wasHere="";
    await fetchView();draw();return;
  }
  if(e.data==="names"){ // German names came in: show them when nobody is in the middle of something
    clearTimeout(namesT);
    let n=0;
    const calm=async()=>{
      const f=document.activeElement,typing=f?.tagName==="INPUT"&&!f.closest(".find"),choosing=f?.tagName==="SELECT"&&n<8,reading=tipFor&&n<2;n++;
      if(typing||choosing||reading){namesT=setTimeout(calm,1500);return}
      const was=opened();await load();reopen(was);
    };
    return calm();
  }
  await load();
  if(e.data==="game")toast(t("to_game"));
  if(e.data==="data")toast(t(S.dataErr?"to_datafail":"to_data"));
};
load();
})();
