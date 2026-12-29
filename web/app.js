"use strict";
(()=>{
const solo=location.pathname==="/live"||/[?&]live/.test(location.search); // the popout: nothing but the live map
let S=null,lang=null,view=solo?"live":"home",sel=0,extra=null,home=null,LST=null,farmAt={id:0,area:0},spotOff=new Set(),query="",hits=null,folderErr="",timer=0;
let insts=null,runs=null,inst=null,instKey=null,lo="",gearAt=0,chr=null,shownVersion=null,wasHere="",quick=null,quest=null,questAt={id:0,goal:0},bis=null,bisAsk={cls:0,build:"",phase:0};
const QA0={q:"",reg:"",s:"",kind:"",lv:"",gear:"",sort:"",all:false,max:100};
let qs=null,qsAsk={...QA0},qsTurn=0,who=null,whoKey="";
const $=s=>document.querySelector(s);
const t=(k,v)=>{let s=I18N[lang][k];if(s===undefined)return k;if(v&&typeof s==="string")for(const a in v)s=s.replaceAll("{"+a+"}",v[a]);return s};
const N=n=>{const s=n?(n[lang]||n.en):"";return s&&s[0]==="#"&&/^#\d+$/.test(s)?t("noname"):s};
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
// d: a dungeon; then the picture the game shows while loading it covers the painted one
const real2=d=>d&&d.art?h("img.art.real",{src:"/game/load/"+d.map,alt:"",onload(){this.classList.add("in")},onerror(){this.remove()}}):null;
const view2=d=>[h("img.art",{src:`art/${SCENE[d.map]||"keep"}.jpg`,alt:"",loading:"lazy"}),real2(d)];
function hero(scene,left,right,d){
  return h("header.hero",{class:RISE.has(scene)?"rise":""},h("img.art",{src:`art/${scene}.jpg`,alt:""}),real2(d),h("span.motes",{"aria-hidden":"true"},Array.from({length:9},()=>h("i"))),backBtn(),
    h("div.herotext",null,h("div",null,left),right));
}
// a creature: round portrait, or the whole figure
const npcImg=(look,round)=>look?h("img",{src:"/npc/"+look,alt:"",loading:"lazy",onload(){if(round)aim(this,look);this.classList.add("in");this.parentNode.classList.add("has")},onerror(){this.remove()}}):null;
// The pictures show the whole creature. The portrait goes for the head: near the top of the figure, in the middle of what is there.
const aims=new Map();
function aim(img,look){
  let a=aims.get(look);
  if(!a){
    const n=60,c=document.createElement("canvas");c.width=c.height=n;const g=c.getContext("2d",{willReadFrequently:true});g.drawImage(img,0,0,n,n);
    let d;try{d=g.getImageData(0,0,n,n).data}catch{return}
    const on=(x,y)=>d[(y*n+x)*4+3]>90;let all=0,mx=0,low=0,first=n,left=n,right=0;
    for(let y=0;y<n;y++)for(let x=0;x<n;x++)if(on(x,y)){all++;mx+=x;low=y;first=Math.min(first,y);left=Math.min(left,x);right=Math.max(right,x)}
    if(all<40)return;
    mx/=all; // the head is above the middle of the body; wings and shoulder spikes may rise higher
    let top=low;for(let y=0;y<low&&top===low;y++){let k=0;for(let x=0;x<n;x++)k+=Math.abs(x-mx)<n*.15&&on(x,y);if(k>=2)top=y}
    const h=low-top+1,whole=low-first+1,wide=(right-left+1)/whole>.95&&h>whole*.8,y=top+h*(wide?.42:.16); /* beasts carry the head in front of the body */
    let sum=0,k=0;for(let yy=top;yy<top+h*.3;yy++)for(let x=0;x<n;x++)if(Math.abs(x-mx)<n*.2&&on(x,yy)){sum+=x;k++}
    a=[k?sum/k/n:.5,y/n,Math.max(1.35,Math.min(3,n/(h*(wide?.72:.42))))];aims.set(look,a);
  }
  img.style.width=img.style.height=a[2]*100+"%";img.style.transform=`translate(${-a[0]*100}%,${-a[1]*100}%)`;
}
const face=(look,kind,size)=>h("span.face",{class:size||"","aria-hidden":"true"},mark(kind||"boss"),npcImg(look,true));
const figure=(look,kind,alive)=>h("div.figure",{class:alive?"alive":"","aria-hidden":"true"},h("i"),alive?h("u"):null,mark(kind||"boss"),npcImg(look),alive?h("span.motes",null,Array.from({length:9},()=>h("i"))):null);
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
const hover=(id,over)=>({onmouseenter(e){tipShow(id,e.currentTarget,over)},onmouseleave:tipHide,onfocus(e){tipShow(id,e.currentTarget,over)},onblur:tipHide});
// picture and name of an item; everything that shows an item uses this
function named(x,extra,size){
  return h("div.named",null,h("button.linkish",{"aria-label":N(x.name),tabindex:-1,...hover(x.id,x.gain&&x.gain.over),onclick(){open(x.id)}},ico(x.id,x.q,x.slot,size)),
    h("div",null,h("button.linkish",{class:"q"+x.q,...hover(x.id,x.gain&&x.gain.over),onclick(){open(x.id)}},N(x.name)),extra));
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
function ownTip(d,bare){ // until Wowhead answers, or without a network
  const kind=d.class===2?t("wep")[d.sub]:d.class===4&&d.sub>=1&&d.sub<=4&&d.slot!==16?t("arm")[d.sub]:"";
  return [bare?null:h("div.tn",{class:"q"+d.q},N(d.name)),d.il?h("div.y",null,t("ilvl",{n:d.il})):null,d.bind&&d.bind<4?h("div",null,cap(t("bind"+d.bind))):null,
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
const vals=d=>{const o={...(d.stats||{})};for(const k in d.extra||{})o[k]=(o[k]||0)+d.extra[k];if(d.armor)o.armor=d.armor;if(d.dmg)o.dps=d.dmg[3];return o};
const ownLines=d=>Object.entries(d.extra||{}).filter(([k,v])=>t("stat")[k]&&v).map(([k,v])=>h("div.q2",null,"+"+nf(v,1)+" "+t("stat")[k]));
// what changes when one item takes the place of another, as the game says it
function changes(d,o){
  const a=vals(d),b=vals(o),out=[];
  for(const k of new Set(["armor","dps",...Object.keys(t("stat")),...Object.keys(a)])){
    const n=(typeof a[k]==="number"?a[k]:0)-(typeof b[k]==="number"?b[k]:0),s=k==="armor"?t("armor"):k==="dps"?"DPS":t("stat")[k];
    if(s&&Math.abs(n)>=.05)out.push(h("div",{class:n>0?"up":"down"},(n>0?"+":"−")+nf(Math.abs(n),1)+(s[0]==="%"?(lang==="de"?"\u00a0":""):" ")+s));
  }
  return out;
}
const tipCard=(d,worn)=>h("div.card.tipc",{class:"b"+d.q+(worn?" worn":"")},worn?h("div.cap",null,t("tip_worn")):null,d.wowhead&&!d.own?clean(d.wowhead):[d.own?h("div.tn",{class:"q"+d.q},N(d.own)):null,ownTip(d,!!d.own)],ownLines(d));
function tipDraw(id,at,d,o){
  const e=$("#tip"),me=[];
  if(d.owned)me.push(h("div",null,t("have_it")));
  for(const g of d.gain||[])me.push(h("div",null,t("t_you",{n:nf(g.v,1),u:unit(g.unit)})+" ",h("i",null,"("+N(g.spec)+")"),g.beaten?h("div",null,h("i",null,cap(t("i_beaten",{x:N(g.beaten)})))):null));
  const c=tipCard(d),df=o?changes(d,o):[];
  if(me.length)c.append(h("div.me",null,me));
  if(df.length)c.append(h("div.vs",null,h("div.cap",null,t("tip_vs")),df));
  if(d.wowhead)c.append(h("div.by",null,"Tooltip: Wowhead"));
  e.replaceChildren(c,...(o?[tipCard(o,true)]:[]));
  tipPlace(e,at);
}
// a small note in the style of the tooltips
function note(at,title,lines){
  tipFor=null;const e=$("#tip");e.replaceChildren(h("div.card.tipc.note",null,h("b",null,title),lines));tipPlace(e,at);
}
const noted=(title,lines)=>({onmouseenter(e){note(e.currentTarget,title,typeof lines==="function"?lines():lines)},onmouseleave:tipHide});
function tipPlace(e,at){
  e.className="on";
  const r=at.getBoundingClientRect(),w=e.offsetWidth,hh=e.offsetHeight;
  let x=r.right+12,y=r.top-6;
  if(x+w>innerWidth-8)x=r.left-w-12;
  if(x<8){x=Math.max(8,Math.min(r.left,innerWidth-w-8));y=r.bottom+8;if(y+hh>innerHeight-8&&r.top-hh-8>8)y=r.top-hh-8}
  e.style.left=x+"px";e.style.top=Math.max(8,Math.min(y,innerHeight-hh-8))+"px";
}
let tipMute=0; // the item just opened: its row is still under the mouse, and its page says it all
async function tipOf(id){
  const k=lang+id+"|"+S.char+"|"+lo;
  if(tips.has(k))return tips.get(k);
  const d=await api(`tip?id=${id}&lang=${lang}&${cq()}`);
  if(d.wowhead||tips.size<400)tips.set(k,d);
  return d;
}
async function tipShow(id,at,over){
  if(id===tipMute&&at.closest(".side"))return;tipMute=0;
  tipFor=id;const seen=tips.has(lang+id+"|"+S.char+"|"+lo),ok=()=>tipFor===id&&at.isConnected;
  if(!seen){await new Promise(r=>setTimeout(r,90));if(tipFor!==id)return} // passing over a list should not load every item
  const d=await tipOf(id),v=over||d.over;
  if(!ok())return;
  if(v&&v!==id){const o=await tipOf(v);if(ok())tipDraw(id,at,d,o)}else tipDraw(id,at,d);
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

let loads=0,seen=0; // seen: the last login or reload in the game this window knows of
try{bisAsk.phase=localStorage.gcPhase==="1"?1:0}catch{} // before raids or with them, the same on every page
const loOf=c=>{try{return JSON.parse(localStorage.gcLo||"{}")[c]||""}catch{return""}};
async function load(){
  const my=++loads,c=S?S.char:"",n=await api("state?char="+encodeURIComponent(c)+"&lo="+encodeURIComponent(lo)+"&seen="+seen);
  if(my!==loads)return; // a newer one is on its way
  seen=n.turn;
  if(n.char!==c){ // another character: back to the gear chosen for it
    const k=loOf(n.char),to=n.chars.find(x=>x.key===n.char);
    if(S&&S.chars.length&&to){turnAway();document.querySelectorAll("dialog.ask").forEach(d=>d.close());hail=t("to_char",{x:to.name})}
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
  if(hail){toast(hail);hail="";return true}
}
let hail=""; // who has just come into the game
// what was open for the character so far: the slot, and the list of the own class
function turnAway(){gearAt=0;if(!bisAsk.cls||bisAsk.cls===me()?.class)Object.assign(bisAsk,{cls:0,build:""})}
const cq=()=>"char="+encodeURIComponent(S.char)+"&lo="+encodeURIComponent(lo);
let turn=0; // answers to an older click must not replace those to a newer one
async function fetchView(){
  const my=++turn,late=()=>my!==turn;
  if(view==="home"){const r=real()?await api("home?"+cq()):null;if(late())return;home=r}
  if(view==="dungeons"){
    const l=await api("instances?"+cq());if(late())return;insts=l;
    if(instKey&&!instKey.startsWith("@")&&!insts.list.some(i=>i.key===instKey))instKey=null;
    if(!instKey||instKey==="@quick0")instKey="@all";
    const rn=instKey.startsWith("@runs")?await api("runs?key="+enc(instKey.slice(6))):null;if(late())return;runs=rn;
    const q=instKey==="@quick"?await api(`quick?${cq()}`):null;if(late())return;quick=q;
    const i=instKey&&!instKey.startsWith("@")?await api(`instance?key=${encodeURIComponent(instKey)}&${cq()}`):null;if(late())return;inst=i;
  }
  if(view==="quest"){const r=await api(`quest?id=${questAt.id}&goal=${questAt.goal||0}&${cq()}`);if(late())return;quest=r}
  if(view==="quests"){const r=await api(qsUrl());if(late())return;qs=r;qsTurn++}
  if(view==="who"){const r=await api(`who?key=${enc(whoKey)}&${cq()}`);if(late())return;who=r}
  if(view==="live")await liveFetch(late);
  if(view==="character"){const r=await api(`character?slot=${gearAt}&phase=${bisAsk.phase}&${cq()}`);if(late())return;chr=r}
  if(view==="bis"){const r=await api(`bis?class=${bisAsk.cls||""}&build=${bisAsk.build}&phase=${bisAsk.phase}&${cq()}`);if(late())return;bis=r}
}
/* where you came from: every page keeps its place, the back button of the mouse and Alt+Left work too */
let H=[],at=0;
const sig=()=>[view,view==="goals"?sel||"L"+LST:"",view==="dungeons"?instKey:"",view==="quest"?questAt.id:"",view==="live"?liveKey:"",view==="quests"?qsAsk.reg:"",view==="who"?whoKey:""].join("|");
const opened=()=>[...document.querySelectorAll(".main details")].map(d=>d.open);
const reopen=o=>{const l=document.querySelectorAll(".main details");if(o.length===l.length)l.forEach((d,k)=>{d.open=o[k]})};
const snap=()=>({view,sel,LST,instKey,gearAt,query,bis:{...bisAsk},quest:{...questAt},qs:{...qsAsk},whoKey,liveKey,farm:{...farmAt},top:$(".main")?.scrollTop||0,side:$(".scroll")?.scrollTop||0,open:opened(),
  name:view==="goals"&&sel&&extra?extra.name:view==="quest"&&quest&&quest.name?quest.name:view==="dungeons"&&instKey&&instKey[0]!=="@"&&inst?inst.name:view==="who"&&who&&who.name?who.name:view==="quests"&&qsAsk.reg&&qs&&qs.cur?qs.cur.name:null});
function step(s,was){if(sig()===was)return;H[at]=s;H.length=++at;history.pushState({i:at},"")}
const placeOf=s=>s.name?N(s.name):s.view==="goals"?listName(s.LST):s.view==="dungeons"?t(s.instKey==="@places"?"places":s.instKey==="@quick"?"quick":(s.instKey||"").startsWith("@runs")?"runs":"i_all"):t(s.view);
const backBtn=()=>at>0&&H[at-1]&&(view==="goals"&&sel||view==="quest"||view==="who"||view==="quests"&&qsAsk.reg||view==="dungeons"&&instKey[0]!=="@")?h("button.btn.back",{onclick(){history.back()}},"‹ "+t("back",{x:placeOf(H[at-1])})):null;
addEventListener("popstate",async e=>{
  document.querySelectorAll("dialog").forEach(d=>d.close());
  const i=e.state?.i,s=H[i];H[at]=snap();at=i||0;
  if(!s){view="home";sel=0;await fetchView();draw();return}
  ({view,sel,LST,instKey,gearAt,query}=s);Object.assign(bisAsk,s.bis);questAt=s.quest;qsAsk={...s.qs};whoKey=s.whoKey;liveKey=s.liveKey;farmAt=s.farm;tipMute=0;
  if(LST&&!S.lists.includes(LST))LST=null;
  if(query)await find();else hits=null;
  opening++;const id=sel,x=id?await api(`item?id=${id}&${cq()}`):null;if(id===sel)extra=x;
  await fetchView();if(at!==i)return;draw();reopen(s.open);$(".main").scrollTop=s.top;if($(".scroll"))$(".scroll").scrollTop=s.side;
});
async function go(v,key,list){const s=snap(),was=sig();opening++;if(v==="goals"||v==="home"){query="";hits=null}if(v==="goals"){sel=0;if(list!==undefined)LST=list}view=v;if(key)instKey=key;await fetchView();step(s,was);draw();$(".main").scrollTop=0}
async function openQuest(id,goal){mapClose();const s=snap(),was=sig(),my=++opening;const q={id,goal:goal&&goal!==id?goal:0};questAt=q;view="quest";await fetchView();if(my!==opening)return;step(s,was);draw();$(".main").scrollTop=0}
async function openWho(key){mapClose();const s=snap(),was=sig(),my=++opening;whoKey=key;view="who";await fetchView();if(my!==opening)return;step(s,was);draw();$(".main").scrollTop=0}
async function openQuests(p){mapClose();const s=snap(),was=sig(),my=++opening;qsAsk={...QA0,...p};view="quests";await fetchView();if(my!==opening)return;step(s,was);draw();$(".main").scrollTop=0}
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
const byName=(a,b)=>N(a.name).localeCompare(N(b.name),lang),byGain=(a,b)=>{const v=x=>!x.gain||x.beaten?-2:x.off?-1:0;return v(b)-v(a)||(v(a)>-2?b.gain.v-a.gain.v:0)||byName(a,b)}; // the best first, then what is for the other specialization
const order=(l,by=byName)=>GROUPS.flatMap(g=>l.filter(i=>i.state===g).sort(by));

let drawn="";
function draw(){
  document.documentElement.classList.toggle("solo",solo);
  tipHide();
  const box=[".find input",".qfind input"].find(x=>$(x)&&$(x)===document.activeElement),keep=box?[$(box).selectionStart,$(box).selectionEnd]:null;
  const st=$(".scroll")?.scrollTop||0,mt=$(".main")?.scrollTop||0,was=drawn===sig()&&opened(); // the same page again: what is open stays open
  $("#app").replaceChildren(top(),side(),h("main.main",{tabindex:-1},page()));
  drawn=sig();if(was)reopen(was);
  if($(".scroll"))$(".scroll").scrollTop=st;$(".main").scrollTop=mt;
  if(keep&&$(box)){const i=$(box);i.focus();i.setSelectionRange(...keep)}
}
const stand=c=>t("sync",{t:new Date(c.updated*1000).toLocaleString(lang==="de"?"de-DE":"en-GB",{day:"2-digit",month:"2-digit",hour:"2-digit",minute:"2-digit"})});
const GEAR="M10.300 3h3.400l.5 2.600 1.800 1 2.500-.9 1.700 3-2 1.700v2.100l2 1.700-1.700 3-2.500-.9-1.800 1-.5 2.700h-3.400l-.5-2.700-1.800-1-2.500.9-1.700-3 2-1.700v-2.100l-2-1.700 1.700-3 2.500.9 1.800-1zM12 9a3 3 0 100 6 3 3 0 000-6z";
function top(){
  const c=S.chars.find(x=>x.key===S.char);
  return h("header.top",null,
    h("button.brand",{onclick(){go("home")}},h("img",{src:"icon.svg",alt:""}),"GearCompass"),
    h("nav.tabs",{"aria-label":"GearCompass"},["home","goals","dungeons","quests","live","bis","character"].map(v=>h("button",{"aria-current":view===v||v==="quests"&&(view==="quest"||view==="who"),class:v==="live"&&S.here?"now":"",onclick(){v==="dungeons"?go(v,"@all"):v==="quests"?openQuests():go(v)}},t(v)))),
    S.update&&!S.updating?h("button.btn.prime",{onclick(){api("update",{})}},t("upd_btn",{v:S.update.version})):null,
    S.updating?h("span.st.note",{role:"status"},t("upd_run")):null,
    S.chars.length?h("select",{"aria-label":t("character"),onchange(e){turnAway();S.char=e.target.value;sel=0;lo=loOf(S.char);load()}},S.chars.map(x=>{const o=h("option",{value:x.key},`${x.name}, ${t("cls")[x.class]||""} ${x.level}`);o.selected=x.key===S.char;return o})):null,
    c?h("span.st.note.when",{title:t("sync_how")},stand(c)):null,
    h("button.btn.bare.gear.find2",{title:t("find_key"),"aria-label":t("find_key"),onclick:toFind},(()=>{const v=glyph("any");v.firstChild.setAttribute("d","M10.500 4a6.500 6.500 0 104.100 11.550L20 21M10.500 4a6.500 6.500 0 014.100 11.550");return v})()),
    h("div.lang",null,["de","en"].map(l=>h("button",{"aria-pressed":lang===l,title:l==="de"?"Deutsch":"English",async onclick(){lang=l;document.documentElement.lang=l;draw();await api("settings",{lang:l});load()}},l.toUpperCase()))),
    h("button.btn.bare.gear",{"aria-current":view==="settings",title:t("settings"),"aria-label":t("settings"),onclick(){go("settings")}},(()=>{const v=glyph("any");v.firstChild.setAttribute("d",GEAR);return v})()));
}
function side(){
  if(view==="dungeons"&&instKey&&instKey[0]!=="@")return h("aside.side",null,h("div.scroll",null,instSide()));
  if(view!=="goals"&&view!=="home")return h("aside.side.none",null,h("div.scroll"));
  let list;
  if(query&&hits){
    const links=hits.total>1&&/item[=:/]\d|^[\d\s,;]+$/.test(query),ql=hits.quests||[],wl=hits.who||[];
    const people=wl.length?[h("div.group",null,t("sr_who")),wl.slice(0,ql.length?3:6).map(w=>h("button.row.who3",{onclick(){openWho((w.kind==="object"?"o":"n")+w.id)}},face(w.look,w.kind==="object"?"chest":"quest","s"),h("span.nm",null,N(w.name)),h("span"),h("small",null,w.place?N(w.place.zone):""))),hits.whoMore||wl.length>(ql.length?3:6)?h("button.linkish.allof",{onclick(){openQuests({q:query})}},t("sr_all")):null]:null;
    const quests=ql.length?[h("div.group",null,t("sr_quests",{n:nf(hits.questTotal)})),ql.map(q=>h("button.row.qr3",{onclick(){openQuest(q.id)}},qMark(q),h("span.nm",null,N(q.name)),h("span"),h("small",null,[t("lv",{x:q.level}),q.zone?N(q.zone):""].filter(Boolean).join(", ")))),hits.questTotal>ql.length?h("button.linkish.allof",{onclick(){openQuests({q:query})}},t("sr_all")):null]:null;
    list=[!hits.total?null:h("div.group",null,t(hits.total>60?"hitsmore":"hits",{n:nf(hits.total)})),
      links&&S.char?h("div.find",null,h("button.btn",{onclick(){change("add",hits.hits.map(x=>x.id))}},t("addall",{n:hits.hits.length}))):null,
      hits.hits.length?hits.hits.map(x=>h("div.hit",null,h("button.row",{"aria-current":sel===x.id,...hover(x.id),onclick(){open(x.id)}},ico(x.id,x.q,x.slot,"s"),h("span.nm",{class:"q"+x.q},N(x.name)),h("span"),h("small",null,[x.kind?t("k_"+x.kind):t("slot")[x.slot],x.rl?t("lv",{x:x.rl}):""].filter(Boolean).join(", "))),
        S.char?plus(x.id,x.on,N(x.name),true):null)):ql.length||wl.length?null:h("p.group",null,t("nohits"))];
    list=hits.total>12?[quests,people,list]:[list,quests,people];
  }else{
    const mine=S.items.filter(i=>onLst(i)&&(!F.goal||GROUP[i.slot]===F.goal));
    list=[h("div.lists",null,[null,...lists()].map(l=>{const n=S.items.filter(i=>l===null||(i.list||"")===l).length;return h("button",{"aria-pressed":view==="goals"&&!sel&&LST===l,onclick(){go("goals",null,l)}},h("span",null,listName(l)),h("b",null,n))}),h("button.new",{onclick(){newList(()=>go("goals"))}},t("l_newdots"))),
      view!=="goals"||!sel?null:GROUPS.map(g=>{const l=order(mine).filter(i=>i.state===g);
        return l.length?[h("div.group",null,h("span",null,t(!real()&&(g==="ready"||g==="missing"||g==="unsure")?"g_saved":"g_"+g)),h("span",null,l.length)),l.map(i=>h("button.row",{"aria-current":view==="goals"&&sel===i.id,...hover(i.id),onclick(){open(i.id)}},ico(i.id,i.q,i.slot,"s"),h("span.nm",{class:"q"+i.q},N(i.name)),real()?h("span.dot."+g):null,h("small",null,way(i))))]:null})];
  }
  return h("aside.side",null,h("div.find",null,h("input",{type:"search",placeholder:t("find"),"aria-label":t("find"),value:query,oninput(e){query=e.target.value;clearTimeout(timer);if(query.trim().length<2){hits=null;draw();return}timer=setTimeout(async()=>{await find();draw()},160)}}),view==="goals"&&sel&&!query&&S.items.length>5?pickList(t("f_slots"),[["",t("f_all")],...Object.keys(GLYPH).filter(k=>k!=="any").map(k=>[k,t("grp")[k]])],F.goal,v=>setF({goal:v})):null),h("div.scroll",null,list));
}
const starSvg=()=>{const v=glyph("any");v.firstChild.setAttribute("d","M12 2.500l2.900 6.200 6.800.8-5 4.700 1.300 6.700-6-3.300-6 3.300 1.300-6.700-5-4.700 6.800-.8z");return v};
// one click puts it on the list, another takes it off; the words say what it is now, and under the pointer what a click does
const plus=(id,on,name,small)=>h("button.want",{class:small?"tiny":"","aria-label":t(on?"onlist":"add")+": "+name,title:t(on?"w_off":"w_add"),"aria-pressed":!!on,onclick(e){e.stopPropagation();change(on?"remove":"add",[id])}},starSvg(),small?null:h("span",null,h("b",null,t(on?"w_on":"w_add2")),h("b",null,t(on?"w_off2":"w_add2"))));
const listed=id=>S.items.some(s=>s.id===id);
// what to say about an item in a list
const toDo=w=>w?(w.quests||[]).filter(q=>q.s==="open"||q.s==="log").length:0;
const way=i=>{const n=i.need>0?nf(i.owned)+" / "+nf(i.need):"";return [n,i.mat&&i.vendor?t("m_vendor",{x:money(i.vendor)}):i.mat&&i.zones?i.zones.map(N).join(", "):i.how?t("hs_"+i.how):i.ways.length&&i.state!=="owned"?line(i.ways[0]):t("slot")[i.slot]||"",!i.mat&&i.state!=="owned"&&toDo(i.ways[0])>1?t("qk_left",{n:toDo(i.ways[0])}):""].filter(Boolean).join(", ")};
// one line: what and where
function line(w,bare){
  const at=w.dungeon?N(w.dungeon.name):w.place?N(w.place.zone):"";
  let a=N(w.name);
  if(w.t==="trade")return t("t_trade");
  if(w.t==="pvp")return w.rank?t("pvp",{n:w.rank}):t("pvpv");
  if(w.t==="craft")a=N(w.prof)+": "+a;
  if(w.t==="quest"&&!bare)a=t("q",{x:a});
  if(w.t==="drop"){if(w.kind==="world")a=t("world");if(w.kind==="trash")a=t("trash");if(w.kind==="shared")a=t("shared")}
  if(w.reals)a+=", "+t("realsS",{n:w.reals});
  if((w.reqs||[]).some(r=>r.k==="recipe"&&r.s==="miss"))a+=", "+t("r_miss");
  const rank=w.t==="vendor"&&(w.reqs||[]).find(r=>r.k==="pvp");
  if(rank)a+=", "+t("pvprank",{n:rank.n});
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
  else if(view==="quest")b=quest&&!quest.error&&quest.id===questAt.id?questPage():quest&&quest.error?hero("forest",h("h1",null,t("qp_none"))):null;
  else if(view==="quests")b=qs?questsPage():null;
  else if(view==="who")b=who&&!who.error&&who.key===whoKey?whoPage():who&&who.error?hero("forest",h("h1",null,t("wh_none"))):null;
  else if(view==="live")b=livePage();
  else if(!real())b=setup();
  else if(view==="dungeons")b=!insts?null:instKey==="@all"?gallery():instKey==="@places"?places():instKey.startsWith("@runs")?runs&&runsPage():instKey==="@quick"?quick&&quickPage():inst&&!inst.error?dungeon():null;
  else if(view==="character")b=chr&&chr.slots?character():null;
  if(!b)b=hero("snow",h("h1",null,t("loading")));
  return h("div.page",{class:view==="live"?"wide":view==="quests"&&qsAsk.reg&&qs&&qs.pins?"broad":""},n,b);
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
    h("h2.sec",null,t("live")),h("p.lead",null,t("lh_what")),
    h("label.check",null,(()=>{const b=h("input",{type:"checkbox",onchange(e){setLive(e.target.checked)}});b.checked=S.live;return b})(),t("lh_switch")),
    S.live?h("label.check",null,(()=>{const b=h("input",{type:"checkbox",async onchange(e){await api("settings",{liveAlways:e.target.checked});await load();toast(t("lc_reload"))}});b.checked=S.liveAlways;return b})(),t("lh_always")):null,
    h("label.check",null,(()=>{const b=h("input",{type:"checkbox",async onchange(e){await api("settings",{auto:e.target.checked});load()}});b.checked=S.auto;return b})(),t("lh_auto")),
    S.big?h("label.check",null,(()=>{const b=h("input",{type:"checkbox",async onchange(e){await api("settings",{big:e.target.checked});await load();toast(t("lc_reload"))}});b.checked=true;return b})(),t("lh_big")):null,
    h("h2.sec",null,t("lp_h")),h("p.lead",null,t("lp_what")),
    h("label.check",null,(()=>{const b=h("input",{type:"checkbox",async onchange(e){await api("settings",{popout:e.target.checked});load()}});b.checked=S.popout;b.disabled=!S.auto;return b})(),t("lp_auto")),
    h("div.acts",null,h("button.btn",{async onclick(){const r=await api("popout",{});if(r.error)toast(t("lp_open"))}},t("lp_now"))),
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
  else if(i.state==="closed")head=best.closed&&N(best.closed)?t("closedS",{x:N(best.closed)}):t("closedN");
  else if(i.state==="blocked")head=t("blockedS");
  else if(!real())head=t("nochar");
  else if(need===0&&toDo(best)>1)head=t("questsleft",{n:toDo(best)});
  else if(need===0&&best&&best.t==="trade")head=t("tradehead");
  else if(need===0&&best&&best.reqs.some(r=>r.s==="group"))head=t("ready_group");
  else if(need===0&&best&&best.open)head=best.open===1?t("unsure1"):t("unsuren",{n:best.open});
  else head=need===0?t("ready"):need===1?t("miss1"):t("missn",{n:need});
  if(usable&&i.state!=="owned")lead=t("best",{x:line(best)});
  const farmed=i.mat&&i.farm; // materials: the map comes first, and the drops are on it
  if(farmed){head=i.need&&i.state!=="owned"?t("mt_need",{a:nf(i.owned),b:nf(i.need)}):real()&&i.owned?t("mt_have",{n:nf(i.owned)}):t("mt_head");lead=i.farm.zones.length&&i.farm.zones.every(z=>z.spots.every(s=>s.kind==="skin"))?t("mt_skin"):i.farm.zones.length>1?t("mt_lead"):""}
  const ways=farmed?i.ways.filter(w=>w.t!=="drop"&&w.t!=="vendor"&&w.t!=="trade"):i.ways,rest=farmed?ways:ways.slice(usable?1:0);
  const sc=best&&best.dungeon?SCENE[best.dungeon.map]:({vendor:"camp",craft:"fire",quest:"forest",pvp:"keep"}[best&&best.t])||"ruins";
  const part=r=>r.includes("start")?["start"]:r.includes("give")?["give"]:r, // the quest is told once what the item is for
    tasks=i.quests&&i.quests.length?[h("h2.sec",null,t("it_quests")),h("div.panel",null,qList(i.quests.map(q=>({...q,role:part(q.role),mine:q.role.includes("start")}))))]:null;
  const others=[rest.length?h("h2.sec",null,t(usable||farmed?"other":"ways")):null,
    rest.map(w=>h("details.way",null,h("summary",null,h("b",null,t("t_"+w.t)),h("span",null,w.t==="trade"?"":line(w,true)),h("span",null,w.block?t("b_"+w.block):"")),h("div.in",null,route(w,i))))];
  return [hero(sc||"ruins",[h("div",null,h("div.who",null,h("span",{...hover(i.id),tabindex:0},ico(i.id,i.q,i.slot,"l")),h("div",null,h("h1",{class:"q"+i.q},N(i.name)),
        h("p.sub",null,[i.kind?t("k_"+i.kind):t("slot")[i.slot],kind===t("slot")[i.slot]?"":kind,i.il?t("ilvl",{n:i.il}):"",i.rl>1?t("lv",{x:i.rl}):"",i.bind&&i.bind<4?t("bind"+i.bind):""].filter(Boolean).join(", ")))),
        h("div.acts",null,listBox(i),h("a",{href:`https://www.wowhead.com/${lang==="de"?"forever/de":"forever"}/item=${i.id}`,target:"_blank",rel:"noreferrer"},t("wowhead"))))],usable&&!farmed?portrait(best):null,best&&best.dungeon),
    i.kind==="quest"?tasks:null,
    farmed?[h("h2.sum",null,head),lead?h("p.lead",null,lead):null,farm(i)]:null,
    farmed?null:h("div.igrid",{class:i.slot?"":"one"},h("div",null,h("h2.sum",null,head),lead?h("p.lead",null,lead):null,usable?h("div.panel",null,route(best,i)):null,others),i.slot?tipBox(i.id):null),
    !farmed&&i.farm&&i.farm.zones.length&&i.ways.some(w=>w.t==="drop"&&!w.dungeon&&!w.block)?[h("h2.sec",null,t("mp_sec")),farm(i)]:null,
    farmed?others:null,i.kind==="quest"?null:tasks];
}
// the tooltip of the item, always open, with what is worn now and what would change
function tipBox(id){
  const e=h("aside.itip");
  (async()=>{const d=await tipOf(id),o=d.over&&d.over!==id?await tipOf(d.over):null;
    const me=(d.gain||[]).map(g=>h("div",null,t("t_you",{n:nf(g.v,1),u:unit(g.unit)})+" ",h("i",null,"("+N(g.spec)+")")));
    const c=tipCard(d);if(d.owned)me.unshift(h("div",null,t("have_it")));if(me.length)c.append(h("div.me",null,me));
    const df=o?changes(d,o):[];if(df.length)c.append(h("div.vs",null,h("div.cap",null,t("tip_vs")),df));if(d.wowhead)c.append(h("div.by",null,"Tooltip: Wowhead"));
    e.replaceChildren(c,...(o?[tipCard(o,true)]:[]))})().catch(()=>{});
  return e;
}
const stop=(s,title,note,...body)=>h("li.stop",{class:s==="group"||s==="note"?"":s},h("h3",null,title," ",note?h("span.st",{class:s},note):null),body);

function route(w,i){
  const out=[];
  for(const r of i?[...i.reqs.filter(r=>r.k==="class"||r.s==="miss"&&!w.reqs.some(b=>b.k===r.k&&b.n>=r.n)),...w.reqs]:w.reqs)out.push(req(r,w));
  if(w.quests)out.push(...chain(w.quests,w.id));
  if(w.t==="craft"){
    if(w.order)out.push(stop("note",t("order",{x:N(w.prof)}),"",h("p",null,t("orderS")),h("details",null,h("summary",null,t("r_self",{x:N(w.prof)})),recipe(w))));
    if(w.mats)out.push(mats(w.mats,w,i));
  }
  if(w.t!=="quest"&&!(w.t==="craft"&&w.order))out.push(goal(w,i));
  else if(w.quests&&out.length){out[out.length-1].classList.add("goal");if(w.t05)out[out.length-1].append(h("p",null,t("t05")));if(w.choice)out[out.length-1].append(h("p",null,h("b",null,t("q_choice"))))}
  return h("ol.route",null,out);
}
// the one to meet for it, as a picture: boss, vendor or whoever gives the next quest
function portrait(w){
  let look=w.look,name=N(w.name),kind="boss",sub="",on=null;
  if(w.t==="drop"){if(!["npc","mob","boss"].includes(w.kind)&&!w.look)return null;const b=w.dungeon&&w.dungeon.boss;if(b){name=b.kind==="trash"?t("trashname"):b.kind==="shared"?t("shared"):N(b.name);if(b.kind==="trash"||b.kind==="shared")return null;kind=b.kind}sub=w.dungeon?N(w.dungeon.name):w.place?N(w.place.zone):"";if(w.dungeon)on=()=>go("dungeons",w.dungeon.inst)}
  else if(w.t==="quest"){const q=(w.quests||[]).find(x=>x.s!=="done"),st=q&&q.start&&q.start[0];if(!st||!st.look)return null;look=st.look;name=N(st.name);sub=st.place?N(st.place.zone):"";kind="quest";on=()=>openQuest(q.id,w.id)}
  else if(w.t==="vendor"){sub=w.place?N(w.place.zone):"";kind="place"}
  else return null;
  if(!look)return null;
  return h(on?"button.portrait":"div.portrait",on?{onclick:on}:null,figure(look,kind),h("span",null,h("b",null,name),sub&&w.t!=="drop"?h("small",null,sub):null));
}
function req(r,w){
  const s=r.s,x=N(r.name);
  if(r.k==="level")return stop(s,t("level",{n:r.n}),[r.h?t("lvl_have",{h:r.h}):"",t("l_"+r.note)].filter(Boolean).join(", "));
  if(r.k==="class")return stop(s,t("class",{x:Object.entries(t("cls")).filter(([k])=>r.mask&(1<<(k-1))).map(e=>e[1]).join(", ")}));
  if(r.k==="skill")return stop(s,r.n>1?t("skill",{x,n:r.n}):t("skill0",{x}),s==="unknown"?"":r.h?t("skill_have",{h:r.h}):t("skill_none"));
  if(r.k==="pvp")return stop(s,t("pvp",{n:r.n}),t("pvpS"));
  if(r.k==="rep")return stop(s,t("rep",{r:t("st")[r.n-1],x}),s==="ok"?"":s==="miss"?t("rep_have",{n:nf(r.mask-(r.h||0))}):t("rep_unknown"),s==="miss"&&(r.h||0)>=0&&r.mask>0?meter(r.h||0,r.mask,`${nf(r.h||0)} / ${nf(r.mask)}`,"rep"):null,
    r.repq?h("div",null,h("p",null,t("repq")),h("ul.sublist",null,r.repq.map(q=>h("li",null,h("button.linkish",{onclick(){openQuest(q.id)}},N(q.name))," +"+nf(q.amount)+", "+t("q_from",{n:q.min||1})+(q.place?", "+where(q.place):"")))),h("p",null,t("repkill"))):null);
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
// a name that leads to the page of whoever carries it
const whoLink=(kind,id,name)=>id&&/^[no]$/.test(kind)?h("button.linkish.wholink",{onclick(){openWho(kind+id)}},N(name)):N(name);
const briefKind=b=>b.kind==="npc"||b.kind==="talk"||b.kind==="vendor"?"n":b.kind==="obj"||b.kind==="object"?"o":"";
const mixT=(k,x)=>{const [a,b]=t(k).split("{x}");return [a,x,b||""]};
const questLink=(id,name,goal)=>h("button.linkish.quest",{onclick(){openQuest(id,goal)}},t("q",{x:N(name)}));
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
function chain(qs,goal){
  const done=qs.filter(q=>q.s==="done"),out=[];
  if(done.length>2)out.push(h("li.stop.ok",null,h("details.done",null,h("summary",null,t("q_doneN",{n:done.length})),h("ul",null,done.map(q=>h("li",null,h("button.linkish.quest",{onclick(){openQuest(q.id,goal)}},N(q.name))))))));
  for(const q of qs){
    if(q.s==="done"&&done.length>2)continue;
    const st=q.s==="done"?"ok":q.s==="unknown"?"unknown":"miss";
    const v={item:"o_get",npc:"o_kill",talk:"o_talk",object:"o_use"};
    const kind=I18N[lang]["q_kind"+q.kind];
    out.push(stop(st,questLink(q.id,q.name,goal),[t("q_"+q.s),q.s!=="done"&&q.min>1?t("q_from",{n:q.min}):"",kind||"",q.alt?t("q_alt"):""].filter(Boolean).join(", "),
      q.s==="done"?null:h("ul",null,
        q.start?h("li",null,(q.start[0].kind==="item"?t("q_startitem"):t("q_start"))+" ",h("b",null,q.start[0].kind==="item"?N(q.start[0].name):whoLink(briefKind(q.start[0]),q.start[0].id,q.start[0].name)),q.start[0].place?", "+where(q.start[0].place):""," ",pin(q.start[0].name,q.start[0].place)):null,
        (q.objs||[]).map(o=>h("li",null,t(v[o.kind])+" ",h("b",null,o.n>1?o.n+"× ":"",o.kind==="item"?h("button.linkish",{...hover(o.id),onclick(){open(o.id)}},N(o.name)):whoLink(briefKind(o),o.id,o.name)),o.from?(o.kind==="item"?`${t("from")} `+o.from.map(brief).join(", "):", "+where(o.from[0].place)):"")),
        q.end?h("li",null,t("q_end")+" ",h("b",null,whoLink(briefKind(q.end[0]),q.end[0].id,q.end[0].name)),q.end[0].place?", "+where(q.end[0].place):""," ",pin(q.end[0].name,q.end[0].place)):null)));
  }
  return out;
}
function goal(w,i){
  const p=[],d=w.dungeon,x=N(w.t==="craft"&&i?i.name:w.name);
  let title;const wn=w.who?whoLink(w.who[0],+w.who.slice(1),w.name):x;
  if(w.t==="vendor"){title=mixT("buy",wn);if(w.place)p.push([where(w.place)," ",pin(w.name,w.place)]);p.push(w.reals?t("reals",{n:w.reals}):w.price?t("price",{x:money(w.price)}):t("noprice"))}
  else if(w.t==="craft")title=t("craft",{x});
  else if(w.t==="pvp")title=t("pvpget");
  else if(w.t==="trade"){title=t("trade");p.push(t(w.kind==="maybe"?"tradeM":"tradeS"))}
  else{
    title=w.kind==="world"?t("world"):w.kind==="trash"?t("trash"):w.kind==="shared"?t("shared"):w.kind==="cont"?t("container",{x}):w.kind==="obj"||w.name.en==="The Vault"?mixT("loot",wn):mixT("kill",wn);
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

/* ---------------------------------------------------------------- quests: small parts */
const me=()=>S.chars.find(x=>x.key===S.char);
// the sign over the head of whoever gives it, as in the game
const QSIGN={ready:["start","!"],open:["start","!"],log:["end","?"],later:["later","!"],event:["later","!"],done:["ok","✓"],closed:["shut","!"],off:["shut","!"]};
const undone=q=>(q.prog||[]).some(p=>p.have<p.need);
const qMark=q=>{const [c,x]=QSIGN[q.s]||QSIGN.open;return h("span.qs",{class:q.rep&&c==="start"?"rep":c==="end"&&undone(q)?"later":c,title:t(c==="end"&&!undone(q)&&q.prog?"qs1_turn":"qs1_"+q.s)},x)};
// how hard it is for the character, in the colours of the quest log
function hard(l){
  const c=me();if(!c||!l)return "";const d=l-c.level,grey=c.level<6?0:c.level<40?c.level-5-Math.floor(c.level/10):c.level<60?c.level-1-Math.floor(c.level/5):c.level-9;
  return d>4?"h4":d>2?"h3":d>=-2?"h2":l>grey?"h1":"h0";
}
const qn=n=>t(n===1?"qs_n1":"qs_n",{n:nf(n)});
const whoRef=w=>(w.kind==="object"||w.kind==="obj"?"o":"n")+w.id;
const qTag=q=>q.kind&&I18N[lang]["qt_"+q.kind]?h("b.qtag",{class:q.kind},t("qt_"+q.kind)):null;
// why it can not be picked up now
function qWhy(q){
  const x=q.whyName?N(q.whyName):"",l=()=>q.whyId?h("button.linkish",{onclick(){openQuest(q.whyId)}},x):x;
  const mix=(k,v)=>{const [a,b]=t(k,v).split("{x}");return h("span.why",null,a,l(),b||"")};
  switch(q.why){
    case "level":return h("span.why",null,t("qw_level",{n:q.whyN}));
    case "quest":case "with":case "other":case "passed":return mix("qw_"+q.why);
    case "skill":return h("span.why",null,t(q.whyN>1?"qw_skill":"qw_skill0",{x,n:q.whyN}));
    case "rep":case "norep":return h("span.why",null,t("qw_"+q.why,{x,r:t("st")[q.whyN-1]}));
    case "faction":case "class":case "race":return h("span.why",null,t("b_"+q.why));
  }
  if(q.s==="event")return h("span.why",null,t("qw_event",{x}));
  if(q.s==="closed")return h("span.why",null,x?t("qw_closed",{x}):t("b_closed"));
  return null;
}
function qRow(q,extra){
  const st=q.start,up=(q.items||[]).filter(x=>x.gain&&!x.beaten).sort((a,b)=>b.gain.v-a.gain.v)[0];
  return h("li.qrow",{class:"s_"+q.s,"data-id":q.id},qMark(q),
    h("b.lvl",{class:hard(q.level),title:q.level?t("lv",{x:q.level}):null},q.level||""),h("div",null,h("div.qn",null,h("button.linkish",{onclick(){openQuest(q.id)}},N(q.name)),qTag(q),q.rep?h("b.qtag.rep",null,t("qt_rep")):null,q.side&&(!me()||q.s==="off")?h("b.qtag",{class:q.side===1?"ally":"horde"},t(q.side===1?"side1":"side2")):null),
      h("small",null,q.role&&q.role.length?h("span.role2",null,q.role.map(r=>t("qr_"+r)).join(", ")):null,q.mine?null:q.hit?h("span",null,t("qs_hit",{x:N(q.hit)})):null,
        q.mine?null:st?h("span",null,st.kind==="item"?t("qs_item",{x:N(st.name)}):N(st.name),st.place?extra==="zone"&&st.place.area===(qs.cur&&qs.cur.area)?st.place.x?` (${nf(st.place.x,1)} / ${nf(st.place.y,1)})`:"":", "+where(st.place):""):q.zone&&!q.role?h("span",null,N(q.zone)):null,q.objs?h("span",null,t("qs_asks",{x:q.objs.map(o=>(o.n>1?o.n+"× ":"")+N(o.name)).join(", ")})):null,qWhy(q)),
      q.prog&&q.prog.length?h("div.qprog",null,q.prog.map(p=>h("span",{class:p.have>=p.need?"ok":""},p.text?p.text+" ":"",`${nf(p.have)}/${nf(p.need)}`))):null),
    h("div.qi",null,(q.items||[]).slice(0,5).map(x=>h("button.linkish",{"aria-label":N(x.name),...hover(x.id,x.gain&&x.gain.over),onclick(){open(x.id)}},ico(x.id,x.q,x.slot||"any","s"))),(q.items||[]).length>5?h("small",null,"+"+(q.items.length-5)):null,up?h("span.gain",null,"+"+nf(up.gain.v,1)+" ",h("small",null,unit(qs&&qs.unit||who&&who.unit))):null));
}

// the quests of a person or an item; what the character can never do waits behind a click
function qList(l){
  const yes=l.filter(q=>q.s!=="off"),no=l.filter(q=>q.s==="off");
  if(!yes.length||no.length<3)return h("ul.qlist",null,l.map(q=>qRow(q)));
  return [h("ul.qlist",null,yes.map(q=>qRow(q))),h("details.rest",null,h("summary",null,t("qs_offn",{n:nf(no.length)})),h("ul.qlist",null,no.map(q=>qRow(q))))];
}

/* ---------------------------------------------------------------- quests: look for them */
const qsPlain=()=>!qsAsk.q.trim()&&!qsAsk.reg&&!qsAsk.s&&!qsAsk.kind&&!qsAsk.lv&&!qsAsk.gear&&!qsAsk.sort&&!qsAsk.all;
function qsUrl(){
  const a=qsAsk,c=me(),[lo1,hi1]=a.lv==="near"&&c?[Math.max(1,c.level-5),c.level+3]:a.lv&&a.lv!=="near"?a.lv.split("-"):[0,0];
  return `quests?q=${enc(a.q.trim())}&reg=${a.reg}&s=${a.s}&kind=${a.kind}&gear=${a.gear}&sort=${a.sort}&lvlo=${lo1}&lvhi=${hi1}&max=${a.reg?1000:a.max}${a.all?"&all=1":""}&${cq()}`;
}
async function qsSet(p,push){
  const s=snap(),was=sig(),my=++qsTurn;Object.assign(qsAsk,{max:100},p);
  const r=await api(qsUrl());if(my!==qsTurn||view!=="quests")return;
  qs=r;if(push)step(s,was);const m=$(".main").scrollTop;draw();$(".main").scrollTop=push?0:m;
}
const QG=["zone","city","inst","pvp","class","prof","event"];
function regPick(){
  const l=qs.regs,o=(v,n)=>{const e=h("option",{value:v},n);e.selected=qsAsk.reg===v;return e};
  return h("select",{"aria-label":t("qf_reg"),onchange(e){qsSet({reg:e.target.value},true)}},o("",t("qf_reg0")),qs.cur&&!l.some(x=>x.k===qs.cur.k)?o(qs.cur.k,N(qs.cur.name)):null,
    QG.map(g=>{const x=l.filter(r=>r.group===g).sort((a,b)=>N(a.name).localeCompare(N(b.name),lang));return x.length?h("optgroup",{label:t("qg_"+g)},x.map(r=>o(r.k,N(r.name)))):null}));
}
function questsPage(){
  const a=qsAsk,c=me(),g=qs.cur,f=g&&qs.regs.find(r=>r.k===g.k)||g,plain=qsPlain(),known=qs.known,inst=g&&g.group==="inst"?{map:+g.k.slice(1),art:true}:null;
  const sum=f&&f.n!==undefined?[f.lo?t(g.group==="inst"?"qs_lvi":"qs_lv",{x:f.hi>f.lo?f.lo+"–"+f.hi:f.lo}):"",known?t("qs_sum",{a:nf(f.ready),b:nf(f.done),n:nf(f.n)}):qn(f.n)].filter(Boolean).join(". "):"";
  const go2=p=>qsSet(p);
  const head=hero(inst?SCENE[inst.map]||"keep":g&&g.group==="class"?"arcane":g&&g.group==="prof"?"fire":"forest",[h("h1",null,g?N(g.name):t("quests")),h("p.sub",null,g?sum:known?t("qs_subC",{n:nf(qs.all),x:c.name}):t("qs_sub",{n:nf(qs.all)})),
    h("div.qfind",null,h("input",{type:"search",placeholder:t(g?"qs_findIn":"qs_find"),"aria-label":t("qs_find"),value:a.q,spellcheck:"false",onkeydown(e){if(e.key==="Enter"&&qs.rows.length&&a.q.trim())openQuest(qs.rows[0].id)},oninput(e){qsAsk.q=e.target.value;clearTimeout(timer);const v=e.target.value;timer=setTimeout(()=>{if(view==="quests"&&qsAsk.q===v)go2({q:v})},200)}}))],
    inst?g.inst?h("button.btn",{onclick(){go("dungeons",g.inst)}},t("qs_inst")):null:null,inst);
  const bar=h("div.bar.qbar",null,known?h("div.seg",{role:"group","aria-label":t("qf_s")},["","ready","log","done"].map(k=>h("button",{"aria-pressed":a.s===k,onclick(){go2({s:k})}},t("qf_s"+(k||"all"))))):null,
    regPick(),pickList(t("qf_kind"),["","dungeon","group","raid","pvp","rep","class"].map(k=>[k,t("qf_k"+(k||"all"))]),a.kind,v=>go2({kind:v})),
    pickList(t("qf_lv"),[["",t("qf_lv0")],c?["near",t("qf_near")]:null,...["1-10","11-20","21-30","31-40","41-50","51-60"].map(x=>[x,cap(t("lv",{x:x.replace("-","–")}))])].filter(Boolean),a.lv,v=>go2({lv:v})),
    pickList(t("qf_gear"),[["",t("qf_gear0")],["gear",t("qf_gear1")],c?["up",t("qf_gear2")]:null].filter(Boolean),a.gear,v=>go2({gear:v,...(v==="up"&&!a.sort?{sort:"up"}:v!=="up"&&a.sort==="up"?{sort:""}:{})})),
    plain?null:h("button.btn.bare2",{onclick(){openQuests()}},t("f_clear")),
    plain?null:h("span.end",null,pickList(t("f_order"),["","name","xp",c?"up":null].filter(x=>x!==null).map(k=>[k,t("qo_"+(k||(a.q.trim()?"fit":"level")))]),a.sort,v=>go2({sort:v}))));
  if(plain)return [head,bar,start()];
  // what else goes by that name
  const zones=(qs.zones||[]).length?h("div.chips",null,h("span",null,t("qs_zones")),qs.zones.map(z=>h("button.btn",{onclick(){openQuests({reg:z.k})}},N(z.name)))):null;
  const people=(qs.who||[]).length?h("section.people",null,h("h2.sec",null,t("qs_who")),h("div.pgrid",null,qs.who.map(w=>h("button.person",{onclick(){openWho(whoRef(w))}},face(w.look,w.kind==="object"?"chest":"quest","m"),h("span",null,h("b",null,N(w.name)),h("small",null,w.place?N(w.place.zone):t("where_none")))))),qs.whoMore?h("p.lead",null,t("qs_whoMore",{n:nf(qs.whoMore)})):null):null;
  const off=qs.off||a.all?h("p.offs",null,a.all?t("qs_offOn"):t(qs.off===1?"qs_off1":"qs_offn",{n:nf(qs.off)}),h("button.linkish",{onclick(){go2({all:!a.all})}},t(a.all?"qs_offHide":"qs_offShow"))):null;
  let list;
  if(!qs.rows.length)list=h("p.sum",null,t(qs.off?"qs_noneMe":"qs_none"));
  else if(a.q.trim()||a.sort)list=h("ul.qlist.panel",null,qs.rows.map(q=>qRow(q,g?"zone":"")));
  else{
    const G=["log","ready","open","event","later","closed","done","off"];
    list=G.filter(k=>qs.rows.some(q=>q.s===k)).map(k=>{const l=qs.rows.filter(q=>q.s===k),n=qs.count[k]||l.length,ul=h("ul.qlist",null,l.map(q=>qRow(q,g?"zone":"")));
      return k==="done"&&!a.s?h("details.panel.qgroup",null,h("summary",null,h("b",null,t("qh_"+k)),h("span",null,nf(n))),ul):h("section.panel.qgroup",null,h("h2",null,h("b",null,t("qh_"+k)),h("span",null,nf(n))),ul)});
  }
  const more=qs.total>qs.rows.length?h("div.acts.mid2",null,h("button.btn",{onclick(){go2({max:qs.rows.length+200})}},t("qs_more",{n:nf(qs.total-qs.rows.length)}))):null;
  const col=[off,list,more];
  if(g&&g.area&&qs.pins)return [head,bar,h("div.qsplit",null,h("div",null,col),h("div.mapcol",null,bookMap(g,qs.pins)))];
  return [head,bar,zones,people,(zones||people)&&qs.rows.length?h("h2.sec",null,t("quests")+" ("+nf(qs.total)+")"):null,col];
  function start(){
    const log=qs.rows.filter(q=>q.s==="log"),lv=c?c.level:0,far=r=>lv?Math.max(0,lv-r.hi,r.lo-lv):r.lo,by=(x,y)=>far(x)-far(y)||(x.ready+(x.log||0)?0:1)-(y.ready+(y.log||0)?0:1)||(lv?y.lo-x.lo:x.lo-y.lo)||N(x.name).localeCompare(N(y.name),lang);
    const tile=r=>h("button.dcard.ztile",{class:lv&&far(r)>6?"far":"",onclick(){openQuests({reg:r.k})}},r.group==="inst"?view2({map:+r.k.slice(1),art:true}):h("img.art.zart",{src:r.area?`/map/${r.area}?${lang}`:`art/${r.k==="z25"?"fire":"sea"}.jpg`,alt:"",loading:"lazy",onerror(){this.onerror=null;this.src="art/forest.jpg"}}),
      r.log?h("span.tags",null,h("b.star",null,t("qs_inlog",{n:r.log}))):null,
      h("span.txt",null,h("b",null,N(r.name)),h("small",null,[r.lo?cap(t("lv",{x:r.hi>r.lo?r.lo+"–"+r.hi:r.lo})):"",known?t("qs_free",{n:nf(r.ready)}):qn(r.n)].filter(Boolean).join(", ")),known?h("span.bar2",{title:t("qs_doneof",{a:nf(r.done),n:nf(r.n)})},h("i",{"data-w":100*r.done/r.n})):null));
    const row=r=>h("button.btn.cat",{onclick(){openQuests({reg:r.k})}},h("b",null,N(r.name)),h("small",null,known?t("qs_doneof",{a:nf(r.done),n:nf(r.n)}):qn(r.n)));
    return [log.length?[h("h2.sec",null,t("qh_log")+" ("+log.length+")"),h("ul.qlist.panel",null,log.map(q=>qRow(q)))]:null,
      QG.map(k=>{const l=qs.regs.filter(r=>r.group===k).sort(by);if(!l.length)return null;
        if(k!=="zone"&&k!=="inst"&&k!=="city")return [h("h2.sec",null,t("qg_"+k)),h("div.cats",null,l.map(row))];
        const near=lv&&k!=="city"?l.filter(r=>far(r)<=6||r.log):l,rest=l.filter(r=>!near.includes(r));
        return [h("h2.sec",null,t("qg_"+k)),h("div.cards.zgrid",null,near.map(tile)),rest.length?h("details.far2",null,h("summary",null,t(k==="zone"?"qs_far":"qs_farI",{n:rest.length})),h("div.cards.zgrid",null,rest.map(tile))):null]})];
  }
}
// all who have a quest in the zone, and what the quests in the log still need there
function bookMap(z,pins){
  const by=new Map(qs.rows.map(q=>[q.id,q])),SIGN={start:"!",rep:"!",later:"!",end:"?",wait:"?",do:""},UP="do later rep wait start end";
  const make=big=>{
    const e=h("div.zmap.qmap.bmap",{class:big?"big":"",role:"img","aria-label":t("mp_alt",{x:N(z.name)})},h("img",{src:`/map/${z.area}?${lang}`,alt:"",onerror(){this.remove();e.classList.add("bare")}}));
    const lit=ids=>document.querySelectorAll(".qrow").forEach(r=>r.classList.toggle("lit",ids.includes(+r.dataset.id)));
    for(const p of [...pins].sort((a,b)=>UP.indexOf(a.k)-UP.indexOf(b.k))){
      const l=p.q.map(i=>by.get(i)).filter(Boolean);if(!l.length)continue;
      const d=h("i",{class:p.k,"data-q":p.q.join(" "),onmouseenter(ev){lit(p.q);note(ev.currentTarget,N(p.name),l.slice(0,8).map(q=>h("div.nq",null,qMark(q),h("span",null,(q.level?`[${q.level}] `:"")+N(q.name)))).concat(l.length>8?h("div.nq",null,"…"):[]))},onmouseleave(){lit([]);tipHide()},onclick(){tipHide();l.length===1?openQuest(l[0].id):openWho(p.key)}},SIGN[p.k]);
      d.style.left=p.x/10+"%";d.style.top=p.y/10+"%";e.append(d);
    }
    return e;
  };
  const kinds=["start","rep","later","end","wait","do"].filter(k=>pins.some(p=>p.k===k));
  return [make(),h("p.key",null,kinds.map(k=>h("span",null,h("i",{class:k},SIGN[k]),t("qm_"+k))),h("button.linkish",{onclick(){big(N(z.name),make(true))}},t("mp_big"))),pins.length?null:h("p.lead",null,t("qm_none"))];
}
function big(title,map){
  const d=h("dialog.map.huge",{onclose(){d.remove()},onclick(e){if(e.target===d)d.close()}},h("div",null,h("h2",null,title),map,h("div.acts",null,h("button.btn",{onclick(){d.close()}},t("close")))));
  document.body.append(d);d.showModal();
}
// rows under the mouse show their pins
document.addEventListener("mouseover",e=>{
  const m=$(".mapcol .bmap");if(!m)return;const r=e.target.closest&&e.target.closest(".qsplit .qrow"),id=r&&r.dataset.id;
  if(m.dataset.f===(id||""))return;m.dataset.f=id||"";const l=[...m.querySelectorAll("i")],on=id&&l.some(i=>i.dataset.q.split(" ").includes(id));
  l.forEach(i=>{const x=on&&i.dataset.q.split(" ").includes(id);i.classList.toggle("dimmed",!!on&&!x);i.classList.toggle("hot",!!x)});
});

/* ---------------------------------------------------------------- one creature or thing */
let wzone=0;
function whoPage(){
  const w=who,npc=w.kind==="npc",z=w.zones.find(x=>x.area===wzone)||w.zones[0],n=z?z.pins[0].pts.length/2:0;
  const kind=w.rank===3?t("wh_boss"):w.rank===1?t("elite"):w.rank===2?t("wh_rareelite"):w.rank===4?t("wh_rare"):"",side=w.side==="AH"||w.side==="HA"?t("wh_both"):w.side==="A"?t("wh_ally"):w.side==="H"?t("wh_horde"):"";
  const at=w.inst?h("button.linkish",{onclick(){go("dungeons",w.inst.inst)}},N(w.inst.name)):w.place?where(w.place):"";
  const roles=["start","end","do","from"],gives=k=>w.quests.filter(q=>k==="start"?q.role.includes("start"):k==="end"?q.role.includes("end")&&!q.role.includes("start"):!q.role.includes("start")&&!q.role.includes("end"));
  const kinds=x=>x.slot?null:x.kind==="quest"?t("wh_qitem"):x.kind==="mat"||x.kind==="recipe"?t("k_"+x.kind):null;
  const sale=x=>loot(x,w.unit,"",h("small",null,[kinds(x),x.price?money(x.price):x.reals?t("realsS",{n:x.reals}):"",x.st?t("rep",{x:N(x.of),r:t("st")[x.st-1]}):""].filter(Boolean).join(", ")));
  const loot2=x=>loot(x,w.unit,"",kinds(x)?h("small",null,kinds(x)):null);
  const left=[["start","wh_gives"],["end","wh_takes"],["do","wh_need"]].map(([k,l])=>{const x=gives(k);return x.length?h("section.panel.qgroup",null,h("h2",null,h("b",null,t(l)),h("span",null,x.length)),qList(x.map(q=>({...q,mine:k==="start",role:q.role.filter(r=>r!==k)})))):null}).concat(
    w.sells.length?h("section.panel.qgroup",null,h("h2",null,h("b",null,t("wh_sells")),h("span",null,w.sells.length)),h("ul",null,w.sells.map(sale))):null,
    w.drops.length?h("section.panel.qgroup",null,h("h2",null,h("b",null,t(npc?"wh_drops":"wh_holds")),h("span",null,w.drops.length+(w.more||0))),h("ul",null,w.drops.map(loot2)),w.more?h("p.lead",null,t("wh_more",{n:w.more})):null):null).filter(Boolean);
  const right=[w.closed?h("p.notice.gap",null,t("closedS",{x:N(w.closed)})):null,z?h("div.qmapbox",null,w.zones.length>1?h("div.seg.zones",{role:"group","aria-label":t("mp_zones")},w.zones.slice(0,8).map(x=>h("button",{"aria-pressed":x===z,onclick(){wzone=x.area;const m=$(".main").scrollTop;draw();$(".main").scrollTop=m}},N(x.name)))):h("h3.zn",null,h("button.linkish",{onclick(){openQuests({reg:"z"+z.area})}},N(z.name))),
      zoneMap(z.area,z.name,[{name:w.name,one:n===1,pts:z.pins[0].pts}]),h("p.key",null,n>1?h("span",null,t("mp_n",{n})):null,h("button.linkish",{onclick(){openQuests({reg:"z"+z.area})}},t("wh_zone",{x:N(z.name)})))):null,
    w.inst?h("div.qinst",null,h("button.dcard",{onclick(){go("dungeons",w.inst.inst)}},view2(w.inst),h("span.txt",null,h("b",null,N(w.inst.name)),h("small",null,levels(w.inst))))):null].filter(Boolean);
  return [hero(w.inst?SCENE[w.inst.map]||"keep":z?"forest":"ruins",[h("div.who",null,face(w.look,!npc?"chest":gives("start").length||gives("end").length?"quest":"boss","xl"),h("div",null,h("h1",null,N(w.name)),w.title?h("p.wtitle",null,"‹"+N(w.title)+"›"):null,
      h("p.sub",null,[npc&&w.lo?cap(t("lv",{x:w.hi>w.lo?w.lo+"–"+w.hi:w.lo})):npc?"":t("wh_object"),kind,side,at].filter(Boolean).flatMap((x,k)=>k?[", ",x]:[x])),
      ))],h("div.right",null,h("a",{href:`https://www.wowhead.com/${lang==="de"?"forever/de":"forever"}/${npc?"npc":"object"}=${w.id}`,target:"_blank",rel:"noreferrer"},t("wowhead"))),w.inst),
    left.length&&right.length?h("div.qgrid",null,h("div",null,left),h("div",null,right)):left.length||right.length?h("div",null,left,right):h("p.lead.gap",null,t("wh_nothing"))];
}

/* ---------------------------------------------------------------- one quest */
const QM={start:"!",end:"?"};
function questMap(z,large){
  const e=h("div.zmap.qmap",{class:large?"big":"",role:"img","aria-label":t("mp_alt",{x:N(z.name)})},h("img",{src:`/map/${z.area}?${lang}`,alt:"",onerror(){this.remove();e.classList.add("bare")}}));
  const spots=k=>new Set(z.pins.filter(p=>p.k===k).flatMap(p=>p.pts.map((v,i)=>i%2?"":p.pts[i]+","+p.pts[i+1])).filter(Boolean)),both=new Set([...spots("start")].filter(x=>spots("end").has(x)));
  for(const p of z.pins)for(let i=0;i+1<p.pts.length;i+=2){
    const d=h("i",{class:p.k+(both.has(p.pts[i]+","+p.pts[i+1])?" pair":""),...noted(N(p.name),h("div",null,t(p.k==="do"?"qm_goal":p.k==="start"?"qp_start":"qp_end",{n:p.n})+` (${nf(p.pts[i]/10,1)} / ${nf(p.pts[i+1]/10,1)})`))},p.k==="do"?String(p.n):QM[p.k]);d.style.left=p.pts[i]/10+"%";d.style.top=p.pts[i+1]/10+"%";e.append(d);
  }
  return e;
}
let qzone=0;
function whoCard(w,role,k){
  const at=w.inst?N(w.inst.name):w.place?where(w.place):t("where_none");
  const lv=w.lo?t("lv",{x:w.hi>w.lo?w.lo+"–"+w.hi:w.lo}):"",on=()=>openWho(whoRef(w));
  return h("div.who2",{class:k||""},w.kind==="item"?h("span",{...hover(w.id),tabindex:0},ico(w.id,w.q,w.slot||"any","l")):h("button.linkish",{tabindex:-1,"aria-label":N(w.name),onclick:on},face(w.look,w.kind==="object"?"chest":k==="do"?"boss":"quest","m")),
    h("div",null,role?h("span.role",null,role):null,w.kind==="item"?h("button.linkish",{class:"q"+w.q,...hover(w.id),onclick(){open(w.id)}},N(w.name)):h("button.linkish.nm2",{onclick:on},N(w.name)),w.title?h("small.tt",null,"‹"+N(w.title)+"›"):null,
      h("small",null,[w.kind==="item"?(role?t("q_isitem"):""):w.inst?h("button.linkish",{onclick(){go("dungeons",w.inst.inst)}},at):at,lv&&w.kind==="npc"&&k==="do"?", "+lv:"",w.rank===1||w.rank===2?", "+t("elite"):"",w.chance?", "+t("chance",{p:pc(w.chance)}):"",w.role==="vendor"?", "+t("f_vendor"):""])));
}
// the rest of a long list opens with a click
const few=(l,n,more,f)=>[l.slice(0,n).map(f),l.length>n||more?h("details.rest",null,h("summary",null,t("qp_more",{n:l.length-n+(more||0)})),h("div.sources",null,l.slice(n).map(f),more?h("small",null,t("qp_more2",{n:more})):null)):null];
// words the data lacks come from Wowhead, one quest at a time
const words=new Map();
async function wordsOf(kind,id){const k=lang+kind+id;if(!words.has(k)){const r=await api(`wowhead?kind=${kind}&id=${id}`);if(!r.text&&!r.name)return {};words.set(k,r)}return words.get(k)}
const spellName=id=>{const e=h("a",{href:`https://www.wowhead.com/${lang==="de"?"forever/de":"forever"}/spell=${id}`,target:"_blank",rel:"noreferrer"},t("qp_spell"));wordsOf("spell",id).then(r=>{if(r.name)e.textContent=r.name}).catch(()=>{});return e};
function questPage(){
  const q=quest,i=q.chain.findIndex(x=>x.id===q.id),n=q.chain.length,ins=q.insts[0],sc=ins?SCENE[ins.map]:"forest",c=me();
  const kind=I18N[lang]["q_kind"+q.kind],goalStep=q.goal&&q.chain[n-1];
  const zs=q.zones,z=zs.find(x=>x.area===qzone)||zs[0];
  const st=q.s==="done"?"ok":q.s==="log"?"log":q.s==="open"?"open":"";
  // progress: what the game says if the quest is in the log, else what is in the bags
  const pr=q.prog&&q.prog.length===q.objs.length?q.prog:null,rows=q.objs.map((o,k)=>{
    const p=pr&&pr[k],need=p?p.need:o.n,have=p?p.have:o.kind==="item"&&real()?Math.min(o.have,o.n):null,ok=q.s==="done"||have!==null&&have>=need,given=q.give&&o.kind==="item"&&q.give.id===o.id;
    const verb=t(given?"o_bring":o.kind==="item"?"o_get":o.role==="talk"?"o_talk":o.kind==="object"?"o_use":"o_kill");
    return h("li.obj",{class:ok?"ok":""},h("span.no",null,ok?"✓":String(k+1)),h("div",null,o.kind!=="item"?null:h("div.obh",null,h("span",null,verb+" "),h("button.linkish",{class:"q"+o.q,...hover(o.id),onclick(){open(o.id)}},(o.n>1?o.n+"× ":"")+N(o.name))),
      o.note?h("div.obh",null,o.name.en?h("b",null,N(o.name)):t("qp_asTask"),o.n>1?` (${o.n}×)`:""):o.kind==="item"?null:h("div.sources",null,whoCard(o,verb+(o.n>1?" "+o.n+"×":""),"do")),
      have!==null&&q.s!=="done"&&(need>1||p)?meter(have,need,`${nf(have)} / ${nf(need)}`,"rep"):null,
      given?h("small.soft",null,t("qp_given")):o.kind==="item"&&(o.from||[]).length?h("div.sources",null,few(o.from,4,o.more,w=>whoCard(w,"","do"))):null))});
  if(q.go)rows.push(h("li.obj",null,h("span.no",null,String(q.objs.length+1)),h("div",null,h("div.obh",null,h("b",null,N(q.go))))));
  if(!pr&&q.prog)rows.push(...q.prog.filter(p=>p.text||p.need>1).map(p=>h("li.obj",{class:p.have>=p.need?"ok":""},h("span.no",null,p.have>=p.need?"✓":"•"),h("div",null,p.text?h("div.obh",null,p.text):null,meter(p.have,p.need,`${nf(p.have)} / ${nf(p.need)}`,"rep")))));
  const reward=(l,k)=>l.length?[h("h3",null,t(k)),h("ul.rewards",null,l.map(x=>h("li",{class:x.gain&&!x.beaten?"up":""},named(x,h("small",null,x.n>1?x.n+"× ":"",x.gain&&!x.beaten?h("span.gain",null,"+"+nf(x.gain.v,1)+" "+unit(q.unit)):t("slot")[x.slot]||"")),x.slot?plus(x.id,listed(x.id),N(x.name),true):null)))]:null;
  const next=q.now&&q.now!==q.id&&q.chain.find(x=>x.id===q.now),can=q.can,why=["event","closed","off"].includes(can.s)?qWhy(can):null;
  // conditions, each with a tick if it is met
  const cond=[],ql=(l,g)=>l.map((x,k)=>[k?", ":"",h("button.linkish",{class:x.s==="done"?"had":"",onclick(){openQuest(x.id,g)}},N(x.name))]);
  const add=(s,...x)=>cond.push(h("li",{class:s},x));
  for(const x of q.reqs)add(x.s,x.k==="level"?t("level",{n:x.n}):x.k==="rep"?[t("rep",{r:t("st")[x.n-1],x:N(x.name)}),x.s==="miss"&&x.mask?", "+t("rep_have",{n:nf(x.mask-(x.h||0))}):""]:x.n>1?t("skill",{x:N(x.name),n:x.n}):t("skill0",{x:N(x.name)}));
  if(q.before)add(q.s==="done"||q.before.every(x=>x.s==="done")?"ok":"miss",h("span",null,t(q.before.length>1?"qc_beforeN":"qc_before")+" "),ql(q.before,q.id));
  if(q.any)add(q.s==="done"||q.any.some(x=>x.s==="done")?"ok":"miss",h("span",null,t(q.any.length>1?"qc_any":"qc_before")+" "),ql(q.any,q.id));
  if(q.side)add(c?can.why==="faction"?"miss":"ok":"unknown",t(q.side===1?"qc_ally":"qc_horde"));
  if(q.classes)add(c?can.why==="class"?"miss":"ok":"unknown",t("qc_only",{x:q.classes.map(x=>t("cls")[x]).filter(Boolean).join(", ")}));
  if(q.races&&q.races.length){const x=[...new Set(q.races.map(x=>t("races")[x]).filter(Boolean))];if(x.length)add(c?can.why==="race"?"miss":"ok":"unknown",t("qc_only",{x:x.join(", ")}))}
  if(q.cost)add("unknown",t("qc_cost",{x:money(q.cost)}));
  const facts=[q.with?h("li",null,h("span",null,t("qc_with")+" "),ql(q.with)):null,q.hint?h("li",null,h("span",null,t("qc_hint")+" "),ql(q.hint)):null,q.not?h("li",null,h("span",null,t("qc_not")+" "),ql(q.not)):null,q.again?h("li",null,t(q.again==="weekly"?"qc_weekly":"qc_again")):null].filter(Boolean);
  // the task in words
  const own=q.text&&(lang==="en"||q.text.de!==q.text.en),task=h("div.scroll2",{hidden:!q.text},h("h2",null,t("qp_task")),h("p",null,q.text?N(q.text).replace(/\$B/g," "):""));
  if(!own)wordsOf("quest",q.id).then(r=>{if(r.text){task.lastChild.textContent=r.text;task.hidden=false}}).catch(()=>{});
  const branch=(l,d)=>l.map(b=>h("li.branch",null,h("ol",null,b.run.map(x=>h("li",{class:x.s==="done"?"ok":""},h("span.no",null,x.s==="done"?"✓":""),h("button.linkish",{onclick(){openQuest(x.id)}},N(x.name)),h("small",null,x.start&&x.start[0]&&x.start[0].place?N(x.start[0].place.zone):"")))),b.next?h("ul",null,branch(b.next,d+1)):null));
  return [hero(sc||"forest",[h("div.who",null,h("span.qmark",{class:can.s==="later"||can.s==="off"||can.s==="closed"||can.s==="event"?"grey":q.again&&can.s==="ready"?"blue":st,"aria-hidden":"true"},q.s==="log"?"?":"!"),h("div",null,h("h1",null,N(q.name)),
        h("p.sub",null,[q.level?cap(t("lv",{x:q.level})):"",q.min>1&&q.min<q.level?t("q_from",{n:q.min}):"",kind||"",ins?N(ins.name):q.zone?h("button.linkish",{onclick(){openQuests({reg:q.reg})}},N(q.zone)):""].filter(Boolean).flatMap((x,k)=>k?[", ",x]:[x])),
        h("p.big",{class:"s"+st},can.s==="ready"?t(q.again?"qs1_again":"qs1_ready"):can.s==="open"||can.s==="log"||can.s==="done"?t("qs_"+q.s):why||t("qs1_"+can.s))))],h("div.right",null,n>1?h("p.step",null,t("qp_step",{a:i+1,b:n})):null,h("a",{href:`https://www.wowhead.com/${lang==="de"?"forever/de":"forever"}/quest=${q.id}`,target:"_blank",rel:"noreferrer"},t("wowhead"))),ins),
    next&&can.s!=="off"?h("p.notice.gap",null,t(q.chain.indexOf(next)>i?"qp_on":"qp_now"),questLink(next.id,next.name,q.goal||q.id)):null,
    h("div.qgrid",null,
      h("div",null,task,
        h("div.panel",null,h("ol.steps",null,
          h("li.obj.edge",{class:q.s==="log"||q.s==="done"?"ok":""},h("span.no.qm",null,"!"),h("div",null,h("div.obh",null,h("b",null,t("qp_start"))),q.start.length?h("div.sources",null,few(q.start,4,0,w=>whoCard(w,"","start"))):h("small.soft",null,t("qp_nostart")),
            q.give&&!q.objs.some(o=>o.kind==="item"&&o.id===q.give.id)?h("div.give",null,h("small",null,t("qp_give")),h("button.linkish",{class:"q"+q.give.q,...hover(q.give.id),onclick(){open(q.give.id)}},ico(q.give.id,q.give.q,q.give.slot||"any","s"),N(q.give.name))):null)),
          rows,
          (q.need||[]).map(o=>h("li.obj.help",null,h("span.no",null,"+"),h("div",null,h("div.obh",null,h("span",null,t("qp_need")+" "),h("button.linkish",{class:"q"+o.q,...hover(o.id),onclick(){open(o.id)}},N(o.name))),(o.from||[]).length?h("div.sources",null,few(o.from,3,o.more,w=>whoCard(w,"","do"))):null))),
          h("li.obj.edge",{class:q.s==="done"?"ok":""},h("span.no.qm",null,"?"),h("div",null,h("div.obh",null,h("b",null,t("qp_end"))),q.end.length?h("div.sources",null,few(q.end,4,0,w=>whoCard(w,"","end"))):h("small.soft",null,t("qp_noend"))))),
        ),
        q.rewards.length||q.choices.length||q.money||q.xp||q.rep||q.spells?h("div.panel.gifts",null,reward(q.choices,"qp_choice"),reward(q.rewards,"qp_get"),!q.rewards.length&&!q.choices.length?h("h3",null,t("qp_get")):null,
          q.money||q.xp?h("p",null,[q.xp?t("qp_xp",{n:nf(q.xp)}):"",q.money?money(q.money):""].filter(Boolean).join(", ")):null,
          q.rep?h("ul.reps",null,q.rep.map(x=>h("li",null,h("b",{class:x.n<0?"neg":""},(x.n>0?"+":"")+nf(x.n)),N(x.name),x.cap?h("small",null,t("qp_cap",{r:t("st")[x.cap-1]})):null))):null,
          q.spells?h("p",null,t("qp_learn")+" ",q.spells.map((x,k)=>[k?", ":"",spellName(x)])):null):null),
      h("div",null,
        cond.length||facts.length?h("div.panel.cond",null,h("h2",null,t("qc_head")),cond.length?h("ul",null,cond):null,facts.length?h("ul.facts",null,facts):null):null,
        z?h("div.qmapbox",null,zs.length>1?h("div.seg.zones",{role:"group","aria-label":t("mp_zones")},zs.map(x=>h("button",{"aria-pressed":x===z,onclick(){qzone=x.area;const m=$(".main").scrollTop;draw();$(".main").scrollTop=m}},N(x.name)))):h("h3.zn",null,N(z.name)),questMap(z),
          h("p.key",null,z.pins.some(p=>p.k==="start")?h("span",null,h("i.start",null,"!"),t("qp_start")):null,z.pins.some(p=>p.k==="do")?h("span",null,h("i.do",null,"1"),t("qp_do")):null,z.pins.some(p=>p.k==="end")?h("span",null,h("i.end",null,"?"),t("qp_end")):null,h("button.linkish",{onclick(){big(N(z.name),questMap(z,true))}},t("mp_big")))):null,
        q.insts.length?h("div.qinst",null,q.insts.map(d=>h("button.dcard",{onclick(){go("dungeons",d.inst)}},view2(d),h("span.txt",null,h("b",null,N(d.name)),h("small",null,[d.zone?N(d.zone):"",levels(d)].filter(Boolean).join(", ")))))):null,
        n>1||q.next.length?h("div.panel.story",null,h("h2",null,goalStep?t("qp_way",{x:N(goalStep.name)}):t("qp_chain")),h("ol",null,q.chain.map((x,k)=>h("li",{class:(x.s==="done"?"ok ":x.id===q.now?"now ":"")+(x.id===q.id?"here":"")},h("span.no",null,x.s==="done"?"✓":String(k+1)),h("button.linkish",{"aria-current":x.id===q.id,onclick(){if(x.id!==q.id)openQuest(x.id,q.goal||(k<i?q.id:0))}},N(x.name)),h("small",null,x.id===q.now?t(x.s==="log"?"qp_inlog":"qp_next"):x.start&&x.start[0]&&x.start[0].place&&x.s!=="done"?N(x.start[0].place.zone):"")))),
          q.next.length?[h("h3",null,t("qp_after")),h("ul.tree",null,branch(q.next,0))]:null):null))];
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
  if(!l.length)return [hero("snow",[h("h1",null,t("places")),h("p.sub",null,t("p_sub"))]),instTabs(),h("p.lead.gap",null,t("p_empty"))];
  return [hero("snow",[h("h1",null,t("places")),h("p.sub",null,t("p_sub"))]),instTabs(),h("div.panel",null,l.map(g=>h("section.place",null,h("h2",null,mark("place"),g.n),
    h("p",null,[t(g.l.length===1?"count1":"countn",{n:g.l.length}),g.d?(g.d.raid?t("raid",{n:g.d.size.join("/")}):t("dlevel",{a:g.d.min,b:g.d.max})):""].filter(Boolean).join(", ")),
    h("ul",null,g.l.sort((a,b)=>(a[1].dungeon?.pos||99)-(b[1].dungeon?.pos||99)).map(([i,w])=>h("li",null,named(i,null,"s"),h("span",null,w.dungeon||w.place?(w.t==="quest"?t("q",{x:N(w.name)}):w.kind==="trash"?t("trash"):w.kind==="shared"?t("shared"):N(w.name))+(w.chance?` (${pc(w.chance)})`:""):line(w))))))))];
}
function listPage(){
  const l=S.items.filter(onLst),own=LST&&LST!=="",have=l.filter(i=>i.state==="owned").length;
  const lohead=S.los.length>1&&l.some(i=>i.gain)?h("div.forgear",null,h("span",null,t("lo_for")),loSeg()):null;
  const head=hero("ruins",[h("h1",null,listName(LST)),h("p.sub",null,l.length?[t(l.length===1?"count1":"l_count",{n:l.length}),have?t("l_have",{n:have}):""].filter(Boolean).join(", "):t("l_empty"))],
    own?h("div.acts",null,h("button.btn",{onclick(){ask(t("l_rename"),LST,t("set_save"),async n=>{if(n===LST)return true;if(!n||!await listOp("rename",LST,n))return false;LST=n.split(/\s+/).join(" ");await load();return true})}},t("l_rename")),
      h("button.btn",{async onclick(e){const b=e.currentTarget;if(!b.sure){b.sure=1;b.textContent=t(l.length?"l_sure":"l_sure0",{x:t("goals")});return}if(await listOp("dellist",LST)){LST=null;await load()}}},t("l_del"))):null);
  if(!l.length)return [head,h("p.lead.gap",null,t("emptyS"))];
  const mt=l.filter(i=>i.mat);
  return [head,lohead,plan(l),todo(mt)];
}
// the list sorted by where to go: each dungeon with its bosses, then quests, vendors and crafts, last what is done
function plan(l){
  const m=new Map(),got=[],put=(k,g,sk,sub,i)=>{if(!m.has(k))m.set(k,{...g,subs:new Map(),n:0});const o=m.get(k);if(!o.subs.has(sk))o.subs.set(sk,{...sub,l:[]});o.subs.get(sk).l.push(i);o.n++};
  for(const i of order(l,byGain)){
    if(i.state==="owned"){got.push(i);continue}
    const w=i.ways[0],d=w&&w.dungeon;
    if(i.state==="blocked")put("x",{r:8,name:t("g_blocked"),sc:"crypt"},"",{},i);
    else if(i.mat)put("mat",{r:5,name:t("k_mats"),sc:"fire"},"",{},i);
    else if(!w||i.state==="unknown")put("?",{r:9,name:t("g_unknown"),sc:"cave"},"",{},i);
    else if(d&&w.t==="drop"){const b=d.boss;put("d"+(d.inst||d.map),{r:i.state==="closed"?7:0,d,name:N(d.name)},b?b.n:-1,b?{name:b.kind==="trash"?t("trashname"):b.kind==="shared"?t("shared"):N(b.name),look:b.look,kind:b.kind}:{},i)}
    else if(w.t==="quest"){const nx=(w.quests||[]).find(q=>q.s!=="done")||(w.quests||[])[0],s=nx&&nx.start&&nx.start[0],p=s&&s.place;
      put("z"+(p?p.zone.en:""),{r:1,name:p?N(p.zone):t("t_quests"),sc:"forest",area:p&&p.area},"q"+w.id,{name:N(w.name),look:s&&s.look,kind:"quest",quest:[nx?nx.id:w.id,w.id]},i)}
    else if(w.t==="vendor"&&w.place)put("z"+w.place.zone.en,{r:1,name:N(w.place.zone),sc:"camp",area:w.place.area},"v"+w.id,{name:N(w.name),look:w.look,kind:"place"},i);
    else if(w.t==="craft")put("c",{r:3,name:t("c_prof"),sc:"fire"},N(w.prof),{name:N(w.prof),kind:"chest"},i);
    else if(w.t==="pvp")put("p",{r:4,name:t("t_pvp"),sc:"keep"},"",{},i);
    else if(w.t==="trade"||w.kind==="world")put("a",{r:4,name:t("t_trade"),sc:"camp"},"",{},i);
    else put("z"+(w.place?w.place.zone.en:""),{r:2,name:w.place?N(w.place.zone):t("p_other"),sc:"ruins",area:w.place&&w.place.area},"m"+w.id,{name:N(w.name),look:w.look,kind:"boss"},i);
  }
  const line2=(i,s)=>{const w=i.ways[0],a=[];
    if(i.mat||!w||!s.name)return way(i);
    if(w.t==="drop"){if(w.chance)a.push(t("chance",{p:pc(w.chance)}));if(w.conf==="token")a.push(t("i_token"));if(i.rl>1)a.push(t("lv",{x:i.rl}))}
    else if(w.t==="quest"){const n=toDo(w);a.push(n>1?t("qk_left",{n}):t("qk_one"))}
    else if(w.t==="vendor")a.push(w.price?money(w.price):w.reals?t("realsS",{n:w.reals}):"");
    else if(w.t==="craft"&&(w.reqs||[]).some(r=>r.k==="recipe"&&r.s==="miss"))a.push(t("r_miss"));
    return a.filter(Boolean).join(", ")||t("slot")[i.slot]||""};
  const row=(i,s)=>{const say=i.mat&&i.state!=="owned"||!real()&&["ready","missing","unsure"].includes(i.state)||i.state==="owned"||i.state==="blocked"?"":t("gs_"+i.state),x=line2(i,s)===t("r_miss")?"":line2(i,s);
    return h("li.loot.lst2",{class:"g"+i.q+(i.state==="owned"?" dim":"")},named(i,h("small",null,x,say?[x?", ":"",h("span.st",{class:i.state==="ready"?"ok":i.state==="missing"?"miss":"note"},line2(i,s)===t("r_miss")?t("r_miss"):say)]:null)),gainTag(i,i.unit),plus(i.id,true,N(i.name),true))};
  const gs=[...m.values()].sort((a,b)=>a.r-b.r||b.n-a.n||a.name.localeCompare(b.name,lang));
  return [h("div.trips",{class:gs.length>2?"two":""},gs.map(g=>{const d=g.d,open=d&&insts0().find(x=>x.key===d.inst);
    return h("section.trip",null,h("header",null,d?view2(d):h("img.art",{src:`art/${g.sc}.jpg`,alt:""}),h("div",null,h("h2",null,d&&open!==null?h("button.linkish",{onclick(){go("dungeons",d.inst)}},g.name):g.name),
        h("p",null,[d&&d.zone?N(d.zone):"",d?d.raid?t("raids",{n:d.size.join("/")}):levels(d):"",g.r===7?t("gs_closed"):""].filter(Boolean).join(", "))),h("b.n",null,t(g.n===1?"count1":"countn",{n:g.n}))),
      h("div.in",null,[...g.subs.entries()].sort((a,b)=>typeof a[0]==="number"&&typeof b[0]==="number"?a[0]-b[0]:0).map(([,s])=>h("div.from",null,s.name?h("h3",null,face(s.look,s.kind,"s"),s.quest?h("button.linkish",{onclick(){openQuest(...s.quest)}},t("q",{x:s.name})):h("span",null,s.name)):null,h("ul",null,s.l.map(i=>row(i,s)))))))})),
    got.length?h("details.trip.got",{open:!gs.length},h("summary",null,h("b",null,t("gotN",{n:got.length})),h("button.btn",{onclick(e){e.preventDefault();change("remove",got.map(i=>i.id))}},t("gotClear"))),h("div.in",null,h("ul",null,got.map(i=>row(i,{}))))):null];
}
const insts0=()=>insts&&insts.list||[];
// the chance of a run or a kill in words: rounded, as it is an estimate, or the average once it is nearly certain
const about=p=>p<.05?"< "+pc(5):p>=.95?"> "+pc(95):t("ch_about",{p:pc(Math.round(p*20)*5)});
const perRun=(x,short)=>!x.avg?"":x.chance>=.95?t(short?"ch_avgS":"ch_avg",{n:nf(x.avg,1)}):t(short?"ch_runS":"ch_run",{p:about(x.chance)});
const levels=d=>d.min===d.max?t("lv",{x:d.min}):t("lvrange",{a:d.min,b:d.max});
function homePage(){
  const c=S.chars.find(x=>x.key===S.char),open=S.items.filter(i=>i.state!=="owned"),now=order(open.filter(i=>i.state==="ready"||i.mat),byGain).slice(0,6);
  const head=c?hero(c.faction==="Horde"?"camp":"keep",h("div.who",null,crest(c.class,"m"),h("div",null,h("h1",null,c.name),h("p.sub",null,`${[t("cls")[c.class],t("lv",{x:c.level}),c.realm].filter(Boolean).join(", ")}. ${stand(c)}`),home&&home.here?h("p.big",null,t("h_here",{x:N(home.here)})):null)),home&&home.here?h("button.btn.prime",{onclick(){liveKey=null;go("live")}},t("lv_map")):null)
    :hero("snow",[h("h1",null,"GearCompass"),h("p.sub",null,t("h_sub"))]);
  const sec=(k,go2,label)=>h("h2.sec.more",null,h("span",null,t(k)),go2?h("button.linkish",{onclick:go2},label):null);
  const out=[head];
  if(c&&S.local)out.push(h("p.notice.gap",null,t(S.local===1?"h_import1":"h_import",{n:S.local})," ",h("button.btn",{async onclick(){const r=await api("op",{char:S.char,op:"import"});if(r.error)toast(errText(r.error));await load()}},t("h_importB",{x:c.name}))));
  out.push(sec("goals",S.items.length?()=>go("goals",null,null):null,t("h_all",{n:S.items.length})));
  if(!S.items.length)out.push(h("p.lead",null,t("h_none")));
  else if(!now.length)out.push(h("p.lead",null,t(open.length?"h_nonow":"h_done")));
  else out.push(c?h("p.lead",null,t("h_now")):null,h("div.panel",null,h("ul",null,now.map(i=>h("li.loot.lst",{class:"g"+i.q},named(i,h("small",null,way(i))),gainTag(i,i.unit),plus(i.id,true,N(i.name)))))));
  if(c&&home){
    if(!home.gear)out.push(h("p.notice.gap",null,t("nogear")));
    if(S.los.length>1)out.push(h("div.forgear",null,h("span",null,t("lo_for")),loSeg()));
    if(home.quick&&home.quick.length)out.push(sec("quick",()=>go("dungeons","@quick"),t("h_more")),h("div.panel",null,h("ul",null,home.quick.map(x=>loot(x,home.unit,null,quickNote(x))))));
    if(home.inst&&home.inst.length)out.push(sec("h_inst",()=>go("dungeons","@all"),t("h_more")),h("div.tiles",null,home.inst.map(i=>h("button",{onclick(){go("dungeons",i.key)}},view2(i),h("b",null,N(i.name)),
      h("span",null,[i.ups?t(i.ups===1?"i_ups1":"i_ups",{n:i.ups}):"",i.goals?t(i.goals===1?"i_goal":"i_goals",{n:i.goals}):""].filter(Boolean).join(", ")),i.avg?h("span.perrun",{title:t("ch_how")},perRun(i,true)):null))));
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
const bestFirst=(a,b)=>b.ups-a.ups||b.goals-a.goals||b.min-a.min;
const ORD={ups:bestFirst,chance:(a,b)=>b.avg-a.avg||bestFirst(a,b),level:(a,b)=>b.min-a.min||b.max-a.max,name:(a,b)=>N(a.name).localeCompare(N(b.name),lang),goals:(a,b)=>b.goals-a.goals||bestFirst(a,b)};
const instOrder=()=>ORD[F.byI]?F.byI:"ups";
const instTabs=()=>h("div.seg.wide",{role:"group"},[["@all","i_all"],["@quick","quick"],["@places","places"],["@runs","runs"]].map(([k,n])=>h("button",{"aria-pressed":instKey.split(":")[0]===k,onclick(){go("dungeons",k)}},t(n))));
// every dungeon as a card with the picture the game shows for it
function gallery(){
  const c=S.chars.find(x=>x.key===S.char),all=insts.list,o=instOrder(),show=F.which||"";
  const l=all.filter(i=>show==="raid"?i.raid:show==="fit"?i.fit===0&&!i.raid:show==="goal"?i.goals:true).sort((a,b)=>(S.here===b.key)-(S.here===a.key)||(o==="ups"?(a.fit===2)-(b.fit===2):0)||ORD[o](a,b));
  const n=all.filter(i=>(i.fit===0||i.raid&&i.fit!==2)&&i.ups).length;
  return [hero("keep",[h("h1",null,t("i_all")),h("p.sub",null,t("i_allS")),c&&n?h("p.big",null,t(n===1?"i_worth1":"i_worth",{n})):null],c?loSeg():null),
    instTabs(),c&&!insts.gear?h("p.notice.gap",null,t("nogear")):null,
    h("div.bar",null,h("div.seg",{role:"group"},[["","i_every"],["fit","i_fit"],["raid","i_raid"],["goal","i_listed"]].map(([k,x])=>h("button",{"aria-pressed":show===k,onclick(){setF({which:k})}},t(x)))),h("span.end",null,h("label.lopick",null,h("span",null,t("f_order")),pickList(t("f_order"),["ups","chance","goals","level","name"].map(k=>[k,t("oi_"+k)]),o,v=>setF({byI:v}))))),
    l.length?h("div.cards",null,l.map(i=>h("button.dcard",{class:(S.here===i.key?"here ":"")+(i.fit===2?"far":""),onclick(){go("dungeons",i.key)}},view2(i),
      h("span.tags",null,S.here===i.key?h("b.here",null,t("i_hereB")):null,i.goals?h("b.star",{title:t(i.goals===1?"i_goal":"i_goals",{n:i.goals})},starSvg(),nf(i.goals)):null,i.ups?h("b.ups",null,t(i.ups===1?"i_ups1":"i_ups",{n:i.ups}),i.avg?h("small",{title:t("ch_how")},perRun(i,true)):null):null),
      h("span.txt",null,h("b",null,N(i.name)),h("small",null,i.zone?h("i",null,N(i.zone)+","):null," ",h("i",null,i.raid?t("raids",{n:i.size.join("/")}):levels(i)))),
      i.top&&i.top.length?h("span.best",{"aria-label":t("i_best")},i.top.map(x=>h("span",hover(x.id,x.gain&&x.gain.over),ico(x.id,x.q,x.slot,"s")))):null))):h("p.sum",null,t("f_none"))];
}
/* what dropped in the runs so far, and who got it */
const when=(s,short)=>{const d=new Date(s*1000),n=new Date(),day=x=>new Date(x.getFullYear(),x.getMonth(),x.getDate()).getTime(),k=Math.round((day(n)-day(d))/864e5),loc=lang==="de"?"de-DE":"en-GB",c=d.toLocaleTimeString(loc,{hour:"2-digit",minute:"2-digit"});
  return short==="time"?c:(k===0?t("rn_today"):k===1?t("rn_yest"):d.toLocaleDateString(loc,{day:"2-digit",month:"2-digit",year:d.getFullYear()===n.getFullYear()?undefined:"numeric"}))+(short?"":", "+c)};
const since=s=>{const x=when(s,true);return x===t("rn_today")||x===t("rn_yest")?x.toLowerCase():x};
// people: the name in the colour of the class leads to their page in the armory, which goes by name and surname
const armory=p=>p&&p.includes(" ")&&["eu","us",""].includes(S.region||"")?`https://timesaver.gg/tools/wow-forever/armory/${S.region||"eu"}/${encodeURIComponent(p.trim().toLowerCase().replace(/\s+/g,"-"))}`:"";
function pageOf(n){ // the player goes by the first name; the surname is in the group of a run
  if(n.includes(" "))return n;
  for(const r of [liveV&&liveV.run,...(runs?runs.runs:[])])for(const m of r?r.group:[])if(m.name===n&&m.page)return m.page;
  return "";
}
function mate(n,c,page){
  const u=armory(page||pageOf(n)),a={class:"cls c"+(c||0)},x=n.replace(/-.*/,"");
  return u?h("a",{...a,href:u,target:"_blank",rel:"noreferrer",title:t("ro_page")},x):h("b",a,x);
}
// the pictures of the three talent trees, and of the class where nobody has seen the talents
const TREEPIC={1:[132355,132347,132341],2:[135920,135893,135873],3:[132164,132222,132215],4:[132292,132090,132320],5:[135987,237542,136207],7:[136048,136051,136052],8:[135932,135810,135846],9:[136145,136172,136186],11:[136096,132115,136041]};
const CLASSPIC={1:626008,2:626003,3:626000,4:626005,5:626004,7:626006,8:626001,9:626007,11:625999};
const playName=m=>m.tree&&t("spc")[m.class]?t("spc")[m.class][m.tree-1]:t("cls")[m.class]||"";
const playPic=m=>{const id=m.tree?TREEPIC[m.class][m.tree-1]:CLASSPIC[m.class];return h("span.play",{class:"c"+(m.class||0),title:[playName(m),m.pts].filter(Boolean).join(", ")},m.class?crest(m.class,"xs"):null,id?h("img",{src:"/pic/"+id,alt:playName(m),onload(){this.classList.add("in")},onerror(){this.remove()}}):null)};
const ROLEPIC={T:"M12 2.500l8 2.500v6c0 5.500-3.500 9-8 11-4.500-2-8-5.500-8-11V5z",H:"M9 3h6v6h6v6h-6v6H9v-6H3V9h6z",D:"M4 3l3 .500L16.500 13l1.500-1.500 1.500 1.500-2 2 3 3.500-2 2-3.500-3-2 2L11.500 18l1.500-1.500L3.500 7zM20 3l-.500 4-3.500 3.500L13.500 8 17 4zM7.500 13.500L10 16l-3 3 .500 1-1.500 1.500L2.500 18 4 16.500l1 .500z"};
const ROLES=[["T","ro_t"],["H","ro_h"],["D","ro_d"],["","ro_x"]];
const roleMark=k=>{const v=svgEl("svg",{viewBox:"0 0 24 24",class:"role "+k,"aria-hidden":"true"});v.append(svgEl("path",{d:ROLEPIC[k]}));return v};
// the group, tanks first, and what the run has brought everybody
function roster(r){
  const known=r.group.some(m=>m.role==="T"||m.role==="H"),full=r.full;
  const count=(k,n)=>n?h("span.rl",{title:t(full?"ro_"+k:"ro_"+k+"W",{n})},n+" ",h("img",{src:"/game/roll/"+k,alt:t(k==="need"?"rl_n":"rl_g")})):null;
  const row=m=>h("li",{class:m.me?"me":""},playPic(m),h("div",null,h("div.pl",null,mate(m.name,m.class,m.page),h("small",{title:playName(m)},playName(m))),
    h("div.gains",null,m.got?h("span.gots",null,m.got.map(x=>h("span",hover(x.id),ico(x.id,x.q,x.slot,"xs")))):h("span.none",null,t("ro_none")),count("need",m.need),count("greed",m.greed),full&&(m.pass||m.avg)?h("span.pav",null,m.pass?h("span",null,t("ro_pass",{n:m.pass})):null,m.avg?h("span",{title:t("ro_avgS",{n:m.avg,m:m.top})},"Ø "+m.avg):null):null)));
  const block=(k,name,l)=>l.length?h("section",{class:"b"+(k||"x")},name?h("h4",null,k?roleMark(k):null,t(name),l.length>1?h("small",null,String(l.length)):null):null,h("ul",null,l.map(row))):null;
  const all=[...r.bosses.flatMap(b=>b.drops),...r.rest],by=k=>all.filter(x=>x.roll&&k.includes(x.roll[0])).length,sum=(k,n,x)=>n?h("span.rl",{title:t(x,{n})},n+" ",h("img",{src:"/game/roll/"+k,alt:t(k==="need"?"rl_n":"rl_g")})):null,p=by("p");
  return h("div.roster",{class:known?"":"flat"},known?ROLES.map(([k,n])=>block(k,n,r.group.filter(m=>(m.role||"")===k))):block("","",r.group),
    all.length?h("p.rosum",null,h("b",null,t(all.length===1?"ro_item":"ro_items",{n:all.length})),sum("need",by("no"),"ro_needT"),sum("greed",by("gt"),"ro_greedT"),p?h("span",null,t("ro_free",{n:p})):null):null);
}
// need and greed are the dice and the coin of the game, behind the number as in its own list of rolls
const ROLL={n:"need",g:"greed"};
const rolled=r=>{const k=r[0],n=r.slice(1);return r==="p"?h("span",null,t("rl_p")):ROLL[k]?h("span.rl",{title:t("rl_"+k)},n?n+" ":null,h("img",{src:"/game/roll/"+ROLL[k],alt:t("rl_"+k)})):h("span",null,t("rl_"+k)+(n?" "+n:""))};
const winner=x=>x.who?[mate(x.who,x.class),x.roll?rolled(x.roll):null]:x.roll==="p"?rolled("p"):null;
const dropRow=(x,time)=>h("li",{class:"g"+x.q+(x.me?" me":"")+(listed(x.id)?" goal":"")},named(x,h("small",null,[listed(x.id)?h("span.flag0",null,t("i_isgoal")):null,x.n>1?h("span",null,x.n+"×"):null,winner(x),time?h("span",null,when(x.t,"time")):null]),"s"));
function runsPage(){
  const key=instKey.slice(6),me=!!F.runMe,all=runs.runs,pick=l=>me?l.filter(x=>x.me):l,L=runs.inst.slice().sort((a,b)=>N(a.name).localeCompare(N(b.name),lang)),sum=L.reduce((n,i)=>n+i.n,0);
  const head=[hero("ruins",[h("h1",null,t("runs")),h("p.sub",null,t("rn_sub"))],null,all[0]),instTabs()];
  if(!sum)return [head,h("div.panel",null,h("h2.sec",null,t("rn_none")),h("p.lead",null,t("rn_noneS")))];
  const T=runs.tally,seen=new Map();for(const r of all)for(const b of [...r.bosses,{enc:0,drops:r.rest}])for(const x of b.drops)if(!seen.has(x.id))seen.set(x.id,x);
  const shown=all.filter(r=>!me||r.rest.some(x=>x.me)||r.bosses.some(b=>b.drops.some(x=>x.me)));
  return [head,h("div.bar",null,pickList(t("ll_dun"),[["",t("rn_all",{n:sum})],...L.map(i=>[i.key,`${N(i.name)} (${i.n})`])],key,k=>go("dungeons",k?"@runs:"+k:"@runs")),
      h("div.seg",{role:"group"},[[false,"rn_every"],[true,"rn_mine"]].map(([k,x])=>h("button",{"aria-pressed":me===k,onclick(){setF({runMe:k})}},t(x)))),key&&insts.list.some(i=>i.key===key)?h("span.end",null,h("button.btn",{onclick(){go("dungeons",key)}},t("rn_to"))):null),
    T&&T.runs>1?tallyBox(T,all,seen,me):null,
    shown.length?h("div.runs",null,shown.map((r,k)=>runCard(r,pick,k===0))):h("p.sum",null,t("rn_nomine"))];
}
// how often each boss went down and what it had
function tallyBox(T,all,seen,me){
  const names=new Map(),rare=new Map();for(const r of all)for(const b of r.bosses)names.set(b.enc,b);
  const rows=Object.entries(T.items).map(([e,m])=>{const l=Object.entries(m).map(([id,x])=>({...seen.get(+id),...x})).filter(x=>x.id&&(!me||x.mine)).sort((a,b)=>b.n-a.n||b.q-a.q);return {e:+e,l}}).filter(x=>x.l.length&&names.get(x.e)).sort((a,b)=>names.get(a.e).t-names.get(b.e).t);
  if(!rows.length)return null;
  return h("details.panel.tally",{open:true},h("summary",null,h("b",null,t("rn_sum",{n:T.runs}))),h("div.tgrid",null,rows.map(({e,l})=>{const b=names.get(e),k=T.kills[e];
    return h("section",null,h("h3",null,face(b.look,b.kind,"s"),N(b.name),k?h("small",null,t("rn_kills",{n:k})):null),h("ul",null,l.map(x=>h("li",{class:"g"+x.q},named(x,h("small",null,[h("span",null,k?t("rn_of",{a:x.n,b:k}):x.n+"×"),x.mine?h("span.ok",null,t(x.n===x.mine?"rn_me":"rn_men",{n:x.mine})):null,h("span",null,t("rn_last",{x:since(x.last)}))]),"s")))))})));
}
function runCard(r,pick,open){
  const mins=Math.max(1,Math.round((r.end-r.start)/60)),mine=[...r.bosses.flatMap(b=>b.drops),...r.rest].filter(x=>x.me),rest=pick(r.rest),several=S.chars.length>1;
  const facts=[r.of?t("rn_boss",{a:r.down,b:r.of})+(r.extra?" "+t("rn_extra",{n:r.extra}):""):"",mins>=60?t("rn_h",{h:Math.floor(mins/60),m:mins%60}):t("rn_min",{n:mins}),several?r.char.split("-")[0]:""].filter(Boolean).join(", ");
  return h("details.run",{open},h("summary",null,h("span.runpic",null,view2(r)),h("span.runname",null,h("b",null,N(r.name)),h("small",null,when(r.start))),h("small.facts",null,facts),h("span.won",{"aria-label":t("rn_mine")},mine.slice(0,6).map(x=>ico(x.id,x.q,x.slot,"s")))),
    h("div.runbody",null,r.group.length>1?roster(r):null,
      r.bosses.map(b=>{const l=pick(b.drops);return h("section",null,h("h3",null,face(b.look,b.kind,"s"),N(b.name)||t("rn_boss1"),h("small",null,when(b.t,"time"))),l.length?h("ul",null,l.map(x=>dropRow(x))):h("p.lnone",null,t(b.drops.length?"rn_notme":"rn_nodrop")))}),
      rest.length?h("section",null,h("h3",null,t("rn_rest")),h("ul",null,rest.map(x=>dropRow(x,true)))):null,
      h("p.runfoot",null,h("button.linkish.forget",{async onclick(e){const b=e.currentTarget;if(!b.sure){b.sure=1;b.textContent=t("rn_sure");return}await api("forget",{run:r.id});await fetchView();draw()}},t("rn_forget")))));
}
function instSide(){
  if(!insts)return null;
  const o=instOrder(),row=i=>h("button.row",{"aria-current":instKey===i.key,onclick(){go("dungeons",i.key)}},
      h("span.thumb",{class:S.here===i.key?"here":""},view2(i)),h("span.nm",null,N(i.name)),o==="chance"&&i.avg?h("span.count",{title:perRun(i)},"Ø "+nf(i.avg,1)):i.ups?h("span.count",{title:t("i_ups",{n:i.ups})},"+"+i.ups):h("span"),
      h("small",null,[S.here===i.key?t("i_here"):"",i.raid?t("raids",{n:i.size.join("/")}):levels(i),i.goals?t(i.goals===1?"i_goal":"i_goals",{n:i.goals}):""].filter(Boolean).join(", ")));
  return [h("div.find",null,h("button.btn",{onclick(){go("dungeons","@all")}},"‹ "+t("i_all")),pickList(t("f_order"),["ups","chance","goals","level","name"].map(k=>[k,t("oi_"+k)]),o,v=>setF({byI:v}))),
    insts.list.slice().sort((a,b)=>(o==="ups"?(a.fit===2)-(b.fit===2):0)||ORD[o](a,b)).map(row)];
}
const unit=u=>t("u_"+u);
function dungeon(){
  const i=inst,c=S.chars.find(x=>x.key===S.char);
  const n=i.bosses.filter(b=>b.kind==="boss"&&!b.opt).length,opt=i.bosses.filter(b=>b.opt).length,facts=[i.zone?N(i.zone):"",i.raid?t("raids",{n:i.size.join("/")}):levels(i),n?t(n===1?"i_boss1":"i_bosses",{n})+(opt?" "+t("rn_extra",{n:opt}):""):""].filter(Boolean).join(", ");
  const reqs=i.reqs.filter(r=>r.s!=="ok"),out=[hero(SCENE[i.map]||"keep",[h("h1",null,N(i.name)),h("p.sub",null,S.here===i.key?h("span.hereB",null,t("i_hereB")):null,facts),c?h("p.big",null,i.total?t(i.total===1?"i_total1":"i_total",{n:i.total}):c.level<i.min?t("i_later",{n:i.min}):t("i_none"),i.avg?h("small",{title:t("ch_how")},perRun(i)):null):null],
    h("div.right",null,h("div.acts",null,h("button.btn.prime",{onclick(){liveKey=i.key;go("live")}},t("lv_map")),i.tally?h("button.btn",{onclick(){go("dungeons","@runs:"+i.key)}},t("rn_yours",{n:i.tally.runs})):null),c?loSeg():null),i)];
  if(!c)return [out,h("p.lead",null,t("i_nochar"))];
  if(!insts.gear)out.push(h("p.notice",{class:"gap"},t("nogear")));
  if(reqs.length)out.push(h("details.needs",{open:reqs.some(r=>r.s==="miss")},h("summary",null,h("b",null,t("i_need"))," ",reqs.map(r=>r.k==="key"?N(r.name):r.k==="level"?t("lv",{x:r.n}):r.name?N(r.name):"").filter(Boolean).join(", "),reqs.every(r=>r.s==="group"&&["ubrs","rogue","dalaran"].includes(r.note))?h("small",null,", "+t("i_group")):null),h("ol.route",null,reqs.map(r=>req(r,{})))));
  const ord=["boss","gain","chance"].includes(F.byD)?F.byD:"boss";
  out.push(filterBar([],["boss","gain","chance"],ord,v=>setF({byD:v})));
  const bosses=i.bosses.map(b=>({b,l:b.items.filter(x=>passes(x))})).filter(x=>x.l.length),qs=i.quests.map(q=>({q,l:q.items.filter(x=>passes(x))})).filter(x=>x.l.length);
  const bn=b=>b.kind==="trash"?t("trashname"):b.kind==="shared"?t("shared"):N(b.name);
  const had=(b,x)=>{const k=b.enc||(b.kind==="trash"||b.kind==="shared"?0:-1-i.bosses.indexOf(b)),n=i.tally&&i.tally.items[k]&&i.tally.items[k][x.id];return n?h("small.ran",null,t(n.mine?"rn_hadme":"rn_had",{n:n.n,x:since(n.last)})):null};
  let body;
  if(ord==="boss")body=[bosses.map(({b,l},k)=>h("section.boss",{id:"b"+k},h("h2",null,face(b.look,b.kind),bn(b),b.kind==="rare"||b.opt?h("span.st.note",null,t(b.opt?"i_opt":"rare")):null,b.chance?h("span.st.note.kill",{title:t("ch_killS")},t("ch_kill",{p:about(b.chance)})):null,i.tally&&i.tally.kills[b.enc]?h("span.st.note.ran",null,t("rn_kills",{n:i.tally.kills[b.enc]})):null),h("ul",null,l.map(x=>loot(x,i.unit,"",had(b,x)))))),
    qs.length?h("details.quests",{open:!bosses.length},h("summary",null,h("b",null,t("i_quests")),h("span",null,t(qs.length===1?"i_q1":"i_qn",{n:qs.length}))),qs.map(({q,l})=>h("section.boss",null,h("h2",null,face(q.step.start&&q.step.start[0].look,"quest"),h("button.linkish",{onclick(){openQuest(q.step.id)}},N(q.step.name))),
      h("p.sub",null,[t("q_"+q.step.s),q.step.start?t("q_start")+" "+brief(q.step.start[0]):"",q.left?t(q.left===1?"i_left1":"i_left",{n:q.left}):""].filter(Boolean).join(", ")),h("ul",null,l.map(x=>loot(x,i.unit)))))):null];
  else{
    const v=x=>x.beaten?-1:ord==="gain"?x.gain?x.gain.v:0:x.chance||0;
    const all=[...bosses.flatMap(({b,l})=>l.map(x=>[x,bn(b)])),...qs.flatMap(({q,l})=>l.map(x=>[x,t("q",{x:N(q.step.name)})]))].sort((a,b)=>v(b[0])-v(a[0]));
    body=h("ul",null,all.map(([x,from])=>loot(x,i.unit,from)));
  }
  const any=bosses.length||qs.length;
  if(ord==="boss"&&bosses.length>2)out.push(h("nav.bosses",{"aria-label":t("f_bossk")},bosses.map(({b,l},k)=>h("button",{title:bn(b),onclick(){$("#b"+k).scrollIntoView({behavior:"smooth",block:"start"})}},face(b.look,b.kind),h("small",null,bn(b)),l.some(x=>x.goal)?h("i.star",null,starSvg()):null))));
  if(any||i.total)out.push(h("div.panel",null,any?body:h("p.lead",null,t("f_none"))));
  out.push(h("p.foot",null,t(c.level<60?"rate_low":"rate_max")));
  return out;
}
// how much of an upgrade something is
const gainTag=(x,u)=>h("span.gain",{title:x.off?t("lo_for")+": "+N(x.off):null},x.gain&&!x.beaten?["+"+nf(x.gain.v,1)," ",h("small",null,unit(u))]:"");
function loot(x,u,from,note){
  return h("li.loot",{class:(x.beaten||u===null?"dim ":"")+(listed(x.id)?"on ":"")+"g"+x.q},
    named(x,[x.bis&&gearAt?h("span.flag",{title:t("c_bistip")},"BiS"):null,x.goal?h("span.flag",null,t("i_isgoal")):null,h("small",null,from?h("span",null,from,", "):null,[t("slot")[x.slot],x.beaten?t("i_beaten",{x:N(x.beaten)}):x.gain?(x.over?t("i_over",{x:N(x.over)}):t("i_empty")):"",x.token?t("i_token"):"",x.gain&&x.gain.extra?t("i_extra"):""].filter(Boolean).join(", ")),note]),
    gainTag(x,u),
    h("span.ch",null,x.chance?pc(x.chance):""),
    plus(x.id,listed(x.id),N(x.name)));
}
// for which gear upgrades are shown: worn, or one of the saved sets
const loName=l=>l.key===""&&S.los.some(x=>x.set)?t("lo_worn"):N(l.name);
const loSeg=()=>S.los.length<2?h("div.seg",null,h("button",{"aria-pressed":true},loName(S.los[0])),h("button.ghost",{onclick(){go("character")}},t("lo_more"))):S.los.length<4?h("div.seg",{role:"group","aria-label":t("lo_for")},S.los.map(l=>h("button",{"aria-pressed":S.lo===l.key,title:N(l.spn),onclick(){pickLo(l.on?"":l.key)}},loName(l)))):
  h("label.lopick",null,h("span",null,t("lo_for")),pickList(t("lo_for"),S.los.map(l=>[l.key,loName(l)]),S.lo,k=>pickLo((S.los.find(l=>l.key===k)||{}).on?"":k)));
const quickNote=x=>h("small",null,h("span.src",null,t("f_"+x.t)),x.t==="quest"?[h("button.linkish.quest",{onclick(){openQuest(x.step,x.quest)}},N(x.src)),", ",x.left>1?t("qk_left",{n:x.left}):t("qk_one"),x.log?", "+t("q_log"):"",x.dungeon?", "+N(x.dungeon):x.place?", "+where(x.place):""]
    :x.t==="vendor"?[N(x.src),", ",where(x.place),", ",money(x.price)]:[N(x.src),", ",x.lack?t(x.lack===1?"qk_lack1":"qk_lack",{n:x.lack}):t("matsok")]);
function quickPage(){
  const o=["fast","gain","ratio"].includes(F.byQ)?F.byQ:"fast",by={fast:(a,b)=>a.effort-b.effort||b.gain.v-a.gain.v,gain:(a,b)=>b.gain.v-a.gain.v,ratio:(a,b)=>b.gain.v/b.effort-a.gain.v/a.effort}[o];
  const l=quick.items.filter(x=>passes(x,x.t)).sort(by);
  const note=quickNote;
  return [hero("camp",[h("h1",null,t("quick")),h("p.sub",null,t("quickL")),h("p.big",null,t("i_ups",{n:nf(quick.items.length)}))],loSeg()),instTabs(),
    insts.gear?null:h("p.notice",{class:"gap"},t("nogear")),
    filterBar(["quest","vendor","craft"],["fast","gain","ratio"],o,v=>setF({byQ:v})),
    l.length?h("div.panel",null,h("ul",null,l.slice(0,120).map(x=>loot(x,quick.unit,null,note(x))))):h("p.sum",null,t(quick.items.length?"f_none":"qk_none")),
    l.length>120?h("p.foot",null,t("qk_more",{n:120,m:l.length})):null,
    h("p.foot",null,t("qk_foot")+(quick.scanned?"":" "+t("prof")))];
}

/* ---------------------------------------------------------------- best in slot */
const phaseSeg=then=>h("div.seg",{role:"group","aria-label":t("b_phase")},[0,1].map(p=>h("button",{"aria-pressed":bisAsk.phase===p,onclick(){bisAsk.phase=p;try{localStorage.gcPhase=p}catch{}then()}},t("b_p"+p))));
function bisPage(){
  const b=bis,cls=b.all.find(x=>x.class===b.class),sl=b.slots.filter(s=>!F.slots.length||F.slots.includes(s.slot==="offhand"?"weapon":s.slot));
  const ask=v=>{Object.assign(bisAsk,v);go("bis")};
  const want=sl.flatMap(s=>s.items.filter(i=>i.pick&&i.state!=="owned"&&!i.goal).map(i=>i.id));
  const got=b.slots.reduce((n,s)=>n+s.items.filter(i=>i.pick&&i.state==="owned").length,0),all=b.slots.reduce((n,s)=>n+s.items.filter(i=>i.pick).length,0);
  const how=x=>x.state==="owned"?h("span.have",null,t("have_it")):x.way?(x.way.block?t("b_"+x.way.block):line(x.way)):t("g_unknown");
  return [hero("arcane",h("div.who",null,crest(b.class,"m"),h("div",null,h("h1",null,t("bis")),h("p.sub",null,t("b_sub")))),
      phaseSeg(()=>go("bis"))),
    h("div.bar",null,pickList(t("b_class"),b.all.map(x=>[x.class,t("cls")[x.class]]),b.class,v=>ask({cls:+v,build:""})),pickList(t("c_spec"),cls.builds.map(x=>[x.id,N(x.name)]),b.build,v=>ask({cls:b.class,build:v})),slotBar(),
      F.slots.length?h("button.btn",{onclick(){setF({slots:[]})}},t("f_clear")):null),
    b.mine?h("div.bisline",null,meter(got,all,t("b_have",{a:got,n:all}),"xp"),want.length?h("button.btn.prime",{onclick(){change("add",want)}},t(want.length===1?"b_goal1":"b_goal",{n:want.length})):null):null,
    h("div.panel",null,sl.map(s=>{const p=s.items.filter(i=>i.pick),a=s.items.filter(i=>!i.pick);
      return h("section.bis",null,h("b",null,t("grp")[s.slot]),h("div",null,p.map(x=>h("div.pick",{class:"g"+x.q},named(x,h("small",null,how(x))),x.state==="owned"?h("span"):gainTag(x,b.unit),plus(x.id,S.items.some(i=>i.id===x.id),N(x.name)))),
        a.length?h("details.alts",{open:!p.length},h("summary",null,t(a.length===1?"b_alt1":"b_alt",{n:a.length})),a.map(x=>h("div.pick",null,named(x,h("small",null,how(x)),"s"),x.state==="owned"?h("span"):gainTag(x,b.unit),plus(x.id,S.items.some(i=>i.id===x.id),N(x.name))))):null))})),
    h("p.foot",null,t("b_foot"))];
}

/* ---------------------------------------------------------------- character */
/* like the character window of the game: slots around the hero, saved sets on the right; a click on a slot shows what is better */
const SLOTG={1:"head",2:"neck",3:"shoulder",15:"back",5:"chest",4:"chest",19:"back",9:"wrist",10:"hands",6:"waist",7:"legs",8:"feet",11:"finger",12:"finger",13:"trinket",14:"trinket",16:"weapon",17:"weapon",18:"ranged"};
const slotOf=n=>n===12?11:n===14?13:n; // two rings share one list
const picIco=(n,g,size)=>{const e=h("span.ico",{class:size||""},glyph(g));if(n)e.append(h("img",{src:"/pic/"+n,alt:"",onload(){this.classList.add("in")},onerror(){this.remove()}}));return e};
async function pickLo(k){lo=k;gearAt=0;try{localStorage.gcLo=JSON.stringify({...JSON.parse(localStorage.gcLo||"{}"),[S.char]:k})}catch{}
  const m=$(".main").scrollTop;await load();$(".main").scrollTop=m}
async function again(){const m=$(".main").scrollTop;await fetchView();draw();$(".main").scrollTop=m}
function pickSlot(n){gearAt=gearAt===n?0:n;return again()}
function gearSlot(n){
  const x=chr.slots.find(y=>y.slot===n),k=slotOf(n),plain=n===4||n===19,g=SLOTG[n],name=t("eq")[n];
  const pic=x.id?(x.pic?picIco(x.pic,g,"q"+x.q):ico(x.id,x.q,g)):h("span.ico.none",null,glyph(g));
  return h("div.eq",{class:gearAt===k?"at":""},plain?h("span.slotb",{title:name},pic):h("button.slotb",{"aria-pressed":gearAt===k,"aria-label":t("c_ups",{x:name}),...(x.id?hover(x.id):{title:t("c_ups",{x:name})}),onclick(){pickSlot(k)}},pic,x.better?h("i.arrow",{"aria-hidden":"true"}):null),
    h("div",null,h("span.sl",null,name+(x.il?", "+x.il:"")),x.id?(x.pic?h("span",{class:"q"+x.q},N(x.name)):h("button.linkish",{class:"q"+x.q,...hover(x.id),onclick(){open(x.id)}},N(x.name))):h("span.st.note",null,t("c_empty")),
      x.better?h("span.up",null,t(x.better.bank?"c_bank":"c_bag")+" ",h("button.linkish",{class:"q"+x.better.q,...hover(x.better.id),onclick(){open(x.better.id)}},N(x.better.name)),` +${nf(x.better.v,1)}`):null));
}
function setList(){
  const sets=S.los.filter(l=>l.set),row=l=>h("button.gset",{"aria-pressed":S.lo===l.key,onclick(){pickLo(l.on?"":l.key)}},l.set?picIco(l.icon,"chest"):crest(S.chars.find(x=>x.key===S.char).class,"xs"),
    h("span",null,h("b",null,l.set||!sets.length?N(l.name):l.key===""?t("lo_worn"):N(l.name)),h("small",null,[l.key==="2"?t("c_second"):l.set||sets.length?N(l.spn):t("lo_worn"),l.gone?t(l.gone===1?"lo_gone1":"lo_gone",{n:l.gone}):""].filter(Boolean).join(", "))),l.on?h("i.tick",{title:t("lo_on"),role:"img","aria-label":t("lo_on")}):null);
  return h("div.sets",null,h("h2",null,t("lo_sets")),S.los.map(row),sets.length?null:h("p",null,t(chr.asked?"lo_none":"lo_ask")));
}
function character(){
  const c=S.chars.find(x=>x.key===S.char),l=chr.slots,cur=S.los.find(x=>x.key===S.lo)||S.los[0],sets=S.los.some(x=>x.set);
  const opts=(auto,now,on,label)=>h("select",{"aria-label":label,async onchange(e){await on(e.target.value);await load()}},h("option",{value:""},auto),chr.builds.map(b=>{const o=h("option",{value:b.id},N(b.name));o.selected=now===b.id;return o}));
  const two=chr.chosen||["",""],save=(n,v)=>{const x=[...two];x[n]=v;return api("settings",{char:S.char,specs:x})};
  const talents=chr.tree?t("c_auto",{x:N(chr.main)}):t("c_noauto",{x:N(chr.main)});
  const rate=cur.set?opts(t("c_noauto",{x:N(cur.guess)}),cur.auto?"":cur.spec,v=>api("settings",{char:S.char,set:N(cur.name),spec:v}),t("c_rate")):cur.key==="2"?opts(t("c_none"),two[1],v=>save(1,v),t("c_rate")):opts(talents,two[0],v=>save(0,v),t("c_rate"));
  const il=l.filter(x=>x.il&&x.slot!==4&&x.slot!==19),avg=il.length?il.reduce((n,x)=>n+x.il,0)/il.length:0;
  const who=cur.set?N(cur.name):cur.key==="2"?N(cur.name):t("lo_worn");
  return [hero(c.faction==="Horde"?"camp":"keep",h("div.who",null,crest(c.class,"m"),h("div",null,h("h1",null,c.name),h("p.sub",null,`${[t("cls")[c.class],t("lv",{x:c.level}),c.realm].filter(Boolean).join(", ")}. ${stand(c)}`)))),
    chr.gear?null:h("p.notice",{class:"gap"},t("nogear")),
    h("div.gearwin",{class:c.faction==="Horde"?"horde":""},h("div.doll",null,
      h("div.col",null,[1,2,3,15,5,4,19,9].map(gearSlot)),
      h("div.mid",null,h("h2",null,who),avg?h("p.avg",null,t("c_avg",{n:nf(avg,0)})):null,h("div.rays",null,crest(c.class,"l")),
        h("label",null,h("span",null,t(cur.set?"c_rateset":"c_rate")),rate),
        cur.set&&!cur.auto&&cur.guess&&N(cur.guess)!==N(cur.spn)?h("p.byhand",null,t("c_hand",{x:N(cur.guess)})," ",h("button.linkish",{async onclick(){await api("settings",{char:S.char,set:N(cur.name),spec:""});await load()}},t("c_handoff"))):null,
        sets?null:h("label",null,h("span",null,t("c_second")),opts(t("c_none"),two[1],v=>save(1,v),t("c_second")))),
      h("div.col.r",null,[10,6,7,8,11,12,13,14].map(gearSlot)),h("div.arms",null,[16,17,18].map(gearSlot))),setList()),
    h("p.foot",null,t("c_live")),
    h("h2.sec.more",null,h("span",null,gearAt?t("c_ups",{x:t("eq1")[gearAt]||t("eq")[gearAt]}):t(chr.bylist?"c_upsbis":"c_upsall")),gearAt?h("button.linkish",{onclick(){pickSlot(gearAt)}},t("f_all")):chr.bylist?[phaseSeg(again),h("button.linkish",{onclick(){Object.assign(bisAsk,{cls:c.class,build:cur.spec});go("bis")}},t("c_tobis"))]:h("button.linkish",{onclick(){go("dungeons","@all")}},t("c_where"))),
    chr.ups.length?h("div.panel",null,h("ul",null,chr.ups.map(x=>loot(x,chr.unit,null,h("small",null,h("span.src",null,t("t_"+x.way.t)),x.way.t==="trade"?"":line(x.way),x.state==="missing"&&!(x.way.reqs||[]).some(r=>r.k==="recipe"&&r.s==="miss")?[", ",h("span.st.miss",null,t("gs_missing"))]:x.state==="unsure"?[", ",h("span.st.note",null,t("gs_unsure"))]:null))))):h("p.lead",null,t(chr.bylist?"c_nobis":"c_noups")),
    chr.bylist?h("p.foot",null,t("c_bisfoot")):null,
    h("h2.sec",null,t("c_prof")),c.skills.length?h("div.profs",null,c.skills.map(p=>meter(p.n,300,`${N(p.name)} ${p.n} / 300`,"skill"))):h("p.lead",null,t("skill_none")),
    h("p.foot",null,t(chr.low?"rate_low":"rate_max")+(chr.bank?"":" "+t("c_nobank")))];
}
/* ---------------------------------------------------------------- live: the map for the second screen */
let liveKey=null,liveV=null,planD=null,liveI=null,liveF=0,liveSel="",LP=null,liveZ={z:1,x:0,y:0},liveBusy=0;
let liveStyle="mini";try{liveStyle=localStorage.gcMap||"mini"}catch{}
const liveDun=()=>liveKey||liveV&&liveV.inst||"";
const enc=encodeURIComponent;
async function liveFetch(late){
  const v=await api("live");if(late())return;liveV=v;
  if(!insts){const l=await api("instances?"+cq());if(late())return;insts=l}
  const k=liveDun();
  if(!k){planD=liveI=null;return}
  const [p,i]=await Promise.all([planD&&planD.key===k?planD:api("floorplan?key="+enc(k)),api(`instance?all=1&key=${enc(k)}&${cq()}`)]);
  if(late())return;
  if(!planD||planD.key!==k){liveF=0;liveSel="";liveZ={z:1,x:0,y:0}}
  planD=p.error?null:p;liveI=i.error?null:i;
}
async function liveTick(){
  if(liveBusy){liveBusy=2;return}
  liveBusy=1;
  try{
    const was=liveDun(),v=await api("live"),old=liveV;liveV=v;
    if(view!=="live")return;
    if(liveDun()!==was||!LP||!old||old.on!==v.on||old.strip!==v.strip||old.game!==v.game){await fetchView();draw()}
    else liveUpdate();
  }finally{const again=liveBusy===2;liveBusy=0;if(again)setTimeout(liveTick,60)}
}
const mine=()=>liveV&&planD&&liveV.inst===planD.key; // the map on show is the dungeon the player is in
const downE=()=>mine()?liveV.down:[];
const isDown=z=>z.e.some(e=>downE().includes(e));
// what the panel can show: the stops of the route, and after them the loot that belongs to no stop: of bosses the route leaves
// out, what several share, and what any creature may drop
let bagsOf=null,bags=[];
function allStops(){
  if(bagsOf!==liveI||bags.plan!==planD){
    const left=liveI?liveI.bosses.filter(b=>b.items.length&&!planD.stops.some(z=>z.e.length?z.e.includes(b.enc):b.name.en===z.name.en)):[],rank={shared:1,trash:2};
    bagsOf=liveI;bags=left.sort((a,b)=>(rank[a.kind]||0)-(rank[b.kind]||0)).map(b=>({b,e:b.enc?[b.enc]:[],name:b.name,look:b.look,k:rank[b.kind]?"bag":b.kind==="rare"?"rare":"optional",bag:rank[b.kind]?b.kind:""}));bags.plan=planD;
  }
  return planD.stops.concat(bags);
}
const lootOf=z=>z.b?z.b:liveI?liveI.bosses.find(b=>z.e.length?z.e.includes(b.enc):b.name.en===z.name.en):null;
const stopName=z=>z.bag?t(z.bag==="trash"?"lt_trash":"shared"):N((z.name.de!==z.name.en?z:lootOf(z)||z).name); // the route knows some of them only in English
function curStop(){ // what the panel shows: the fight, what was clicked, or what comes next
  if(!planD)return null;
  const f=mine()&&liveV.fight&&planD.stops.find(z=>z.e.includes(liveV.fight));
  if(f)return [f,"fight"];
  const c=liveSel!==""&&allStops()[liveSel];if(c)return [c,c.bag?"bag":isDown(c)?"down":"pick"];
  if(mine()&&liveV.next){const n=planD.stops.find(z=>z.e.some(e=>liveV.next.includes(e)));if(n)return [n,"next"]}
  const l=planD.stops.filter(z=>z.k==="boss");
  if(mine()&&l.length&&l.every(isDown))return [l[l.length-1],"clear"];
  return l[0]?[l[0],"first"]:planD.stops[0]?[planD.stops[0],"first"]:null;
}
const svgEl=(n,a)=>{const e=document.createElementNS("http://www.w3.org/2000/svg",n);for(const k in a)e.setAttribute(k,a[k]);return e};
const ptsOf=p=>{let o="";for(let i=0;i+1<p.length;i+=2)o+=(p[i]*1002).toFixed(1)+","+(p[i+1]*668).toFixed(1)+" ";return o};
function floorNow(){
  const P=mine()&&liveV.pos,c=curStop();
  const f=liveF||P&&P.f||c&&c[0].f||LP&&LP.floor;
  return planD.floors.find(x=>x.id===f)||planD.floors[0];
}
function floorMap(){
  const f=floorNow(),drawn=f.drawn&&(liveStyle==="drawn"||!f.mini);
  const e=h("div.lin",{class:drawn?"paper":"mini"}),{box,hint}=LP;
  LP.floor=f.id;LP.style=liveStyle;
  box.className="lmap"+(drawn?" paper":"");
  const svg=svgEl("svg",{viewBox:"0 0 1002 668","aria-hidden":"true"});
  const rooms=svgEl("g",{class:"rooms"});
  for(const m of planD.rooms||[]){let top=null,most=0;
    for(const b of m.b)if(b[0]===f.id){rooms.append(svgEl("polygon",{points:ptsOf(b.slice(1))}));const a=(Math.max(b[1],b[3],b[5],b[7])-Math.min(b[1],b[3],b[5],b[7]))*(Math.max(b[2],b[4],b[6],b[8])-Math.min(b[2],b[4],b[6],b[8]));if(a>most){most=a;top=b}}
    if(top){const tx=svgEl("text",{x:(top[1]+top[3]+top[5]+top[7])/4*1002,y:Math.min(top[2],top[4],top[6],top[8])*668+16});tx.textContent=lang==="de"&&m.de||m.n;rooms.append(tx)}}
  svg.append(rooms);
  for(const p of planD.paths)if(p.f===f.id){svg.append(svgEl("polyline",{class:"way under",points:ptsOf(p.p)}));svg.append(svgEl("polyline",{class:"way "+(p.k==="main"?"route":"side"),points:ptsOf(p.p)}))}
  LP.trail=svgEl("polyline",{class:"trail",points:""});svg.append(LP.trail);
  if(f.drawn||f.mini)e.append(h("img",{src:`/game/floor/${f.id}${drawn?"?drawn":""}`,alt:"",onerror(){if(!drawn&&f.drawn&&!this.dataset.x){this.dataset.x=1;e.className="lin paper";box.className="lmap paper";if(LP&&LP.inner===e)zoomMap();this.src=`/game/floor/${f.id}?drawn`;return}this.remove();e.className="lin mini bare";box.className="lmap";hint.hidden=false;if(LP&&LP.inner===e)zoomMap()}}));else e.classList.add("bare");
  hint.hidden=true;
  e.append(svg);
  LP.dots=h("div.dots");e.append(LP.dots);
  LP.wide=[];LP.stops=planD.stops.map((z,k)=>{if(z.f!==f.id)return null;
    const l=lootOf(z),goal=l&&l.items.some(x=>x.goal),ups=l?l.items.filter(x=>x.gain&&!x.beaten).length:0;
    const b=h("button.lstop",{class:z.k,"aria-label":stopName(z),onclick(){liveSel=liveSel===k?"":k;liveUpdate(true)}},face(z.look,z.k==="boss"?"boss":"rare","m"),z.n?h("span.num",null,String(z.n)):null,goal?h("span.gs",null,starSvg()):null,h("span.lab",null,stopName(z),ups?h("i",null,"+"+ups):null));
    b.style.left=z.x*100+"%";b.style.top=z.y*100+"%";e.append(b);return b});
  LP.far=h("div.lfar",{hidden:true});e.append(LP.far);
  LP.me=h("div.lme",{hidden:true},h("i"),(()=>{const v=svgEl("svg",{viewBox:"0 0 24 24"});v.append(svgEl("path",{d:"M12 2l7 19-7-5-7 5z"}));return v})());e.append(LP.me);
  LP.inner=e;box.replaceChildren(LP.back,e);if(liveZ.auto!==false)fitMap(f);zoomMap();
}
// close enough that the dungeon fills the frame, with room for the names
function fitMap(f){
  const xs=[],ys=[],put=(x,y)=>{xs.push(x);ys.push(y)};
  for(const z of planD.stops)if(z.f===f.id)put(z.x,z.y);
  for(const p of planD.paths)if(p.f===f.id)for(let i=0;i+1<p.p.length;i+=2)put(p.p[i],p.p[i+1]);
  for(const m of planD.rooms||[])for(const b of m.b)if(b[0]===f.id)for(let i=1;i<9;i+=2)put(b[i],b[i+1]);
  if(!xs.length){liveZ={z:1,x:0,y:0};return}
  const x0=Math.max(0,Math.min(...xs)-.05),x1=Math.min(1,Math.max(...xs)+.05),y0=Math.max(0,Math.min(...ys)-.07),y1=Math.min(1,Math.max(...ys)+.09),{W,H,w,h:hh}=boxOf(),z=Math.max(.6,Math.min(3600/w,W/w/(x1-x0),H/hh/(y1-y0)));
  liveZ={z,x:(.5-(x0+x1)/2)*100*z,y:(.5-(y0+y1)/2)*100*z};
}
// the picture keeps its shape, the frame takes the room there is
const boxOf=()=>{const b=LP.box,W=b.clientWidth||900,H=b.clientHeight||600,k=Math.min(W/1002,H/668);return {W,H,w:1002*k,h:668*k,k}};
function zoomMap(){
  if(!LP||!LP.inner)return;
  const {W,H,w,h:hh,k}=boxOf(),{z}=liveZ,e=LP.inner.style,sheet=LP.inner.classList.contains("paper");
  // a drawn map fills the frame as far as it reaches; a minimap has no edge and may be moved freely
  const mx=sheet?Math.max(0,(w*z-W)/2/w*100):z*50,my=sheet?Math.max(0,(hh*z-H)/2/hh*100):z*50;
  liveZ.x=Math.max(-mx,Math.min(mx,liveZ.x));liveZ.y=Math.max(-my,Math.min(my,liveZ.y));
  e.width=w+"px";e.height=hh+"px";e.left=(W-w)/2+"px";e.top=(H-hh)/2+"px";
  e.transform=`translate(${liveZ.x}%,${liveZ.y}%) scale(${z})`;e.setProperty("--z",String(z));e.setProperty("--k",String(k));
  placeNames();
}
// A name goes below its boss, else above it, and if neither is free it waits for the pointer. The boss on show comes first.
function placeNames(){
  if(!LP||!LP.stops||!LP.stops.length)return;
  const {W,H,w,h:hh}=boxOf(),{z}=liveZ,l=[],taken=[],hit=(a,b)=>a[0]<b[2]&&b[0]<a[2]&&a[1]<b[3]&&b[1]<a[3];
  planD.stops.forEach((p,i)=>{const b=LP.stops[i];if(!b)return;const R=p.k==="boss"?22:17,x=W/2+(liveZ.x/100+(p.x-.5)*z)*w,y=H/2+(liveZ.y/100+(p.y-.5)*z)*hh;
    if(!LP.wide[i])LP.wide[i]=b.querySelector(".lab").offsetWidth;
    l.push({b,p,x,y,R,n:LP.wide[i]||90,face:[x-R,y-R,x+R,y+R],first:b.classList.contains("sel")?0:b.classList.contains("fight")||b.classList.contains("next")?1:b.querySelector(".gs")?2:p.k==="boss"?3:4})});
  for(const o of l.sort((a,b)=>a.first-b.first)){
    const left=o.x-o.n/2<4,right=o.x+o.n/2>W-4,x0=left?o.x-o.R:right?o.x+o.R-o.n:o.x-o.n/2,c=o.b.classList;
    const at=y=>[x0-2,y,x0+o.n+2,y+21],free=q=>q[1]>1&&q[3]<H-1&&!taken.some(t=>hit(q,t))&&!l.some(u=>u!==o&&hit(q,u.face));
    const low=at(o.y+o.R+5),high=at(o.y-o.R-26),q=free(low)?low:free(high)?high:null,side=o.p.k!=="boss"&&o.first>1;
    c.toggle("atl",left);c.toggle("atr",right);c.toggle("atb",q===high);c.toggle("mute",!q||side);
    if(q&&!side)taken.push(q);
  }
}
const forMe=x=>x.goal||x.gain&&!x.beaten;
const byWorth=(x,y)=>(y.goal?1:0)-(x.goal?1:0)||(y.gain&&!y.beaten?y.gain.v:-1)-(x.gain&&!x.beaten?x.gain.v:-1)||(x.kind?1:0)-(y.kind?1:0)||(y.chance||0)-(x.chance||0)||y.q-x.q;
// one piece of loot on the live page; got: what became of it in this run, n: how often it dropped in the runs before
function lootLine(x,got,n){
  const what=x.kind?t(x.kind==="other"?"lt_other":"k_"+x.kind):t("slot")[x.slot]||"",up=x.gain&&!x.beaten;
  return h("li",{class:"g"+x.q+(x.goal?" goal":forMe(x)?" up":"")+(got?" got":"")},named(x,h("small",null,[x.goal?h("span.flag0",null,t("i_isgoal")):null,up?h("span.gain",null,"+"+nf(x.gain.v,1)+" "+unit(liveI&&liveI.unit)):null,up||x.goal&&!what?null:h("span",null,what),x.chance?h("span",null,pc(x.chance)):null,
    got?h("span.ran",null,"✓ ",got.who?mate(got.who,got.class):t("lt_got")):n&&!x.chance?h("span",null,t("lt_seen",{n})):null]),"s"),plus(x.id,listed(x.id),N(x.name),true));
}
// everything the boss on show can drop: what is for you first, then the rest; with it what came of it in this run and before
function bossPanel(){
  const c=curStop();if(!c)return null;
  const [z,s]=c,b=lootOf(z),items=b?b.items.slice().sort(byWorth):[],run=mine()&&liveV.run,T=liveI&&liveI.tally;
  const got=!run||!b?[]:z.bag?run.rest:(run.bosses.find(r=>b.enc?r.enc===b.enc:r.name.en===b.name.en)||{drops:[]}).drops;
  const had=T&&b&&T.items[b.enc||(z.bag?0:-1-liveI.bosses.indexOf(b))],same=(x,id)=>x.id===id||(x.also||[]).includes(id);
  const row=x=>lootLine(x,got.find(g=>same(x,g.id)),had&&Object.keys(had).reduce((n,id)=>n+(same(x,+id)?had[id].n:0),0));
  const good=items.filter(forMe),rest=items.filter(x=>!good.includes(x));
  return h("section.lboss",{class:"is-"+s},z.bag?null:h("p.state",null,h("i"),t("ls_"+s)),z.bag?h("div.figure",null,h("i"),h("span.heap",null,starSvg())):figure(z.look,z.k==="boss"?"boss":"rare",true),h("h2",null,stopName(z)),z.bag?h("p.lnote",null,z.bag==="trash"?t("lt_trashS"):null):z.note&&N(z.note)?h("p.lnote",null,N(z.note)):null,
    good.length?h("section.lups",null,h("h3",null,t("ll_ups"),b.chance?h("span",{title:t("ch_killS")},t("ch_kill",{p:about(b.chance)})):h("span",null,String(good.length))),h("ul.lloot",null,good.map(row))):h("p.lnone",null,t(!real()?"ll_all":z.bag?"ll_noneB":"ll_none")),
    rest.length?h("details.lrest",{open:restOpen||s==="pick"||s==="down"||s==="bag"},h("summary",{onclick(e){restOpen=!e.currentTarget.parentNode.open;try{localStorage.gcRest=restOpen?"1":"0"}catch{}}},t(real()?"ll_rest":"ll_rest0"),h("span",null,String(rest.length))),h("ul.lloot",null,rest.map(row))):null);
}
// what this run has brought so far: boss by boss in the order they fell, what other creatures dropped at the end
function runLoot(run){
  if(!run)return [];
  return [...run.bosses.filter(b=>b.drops.length).map(b=>({b,l:b.drops})),...(run.rest.length?[{b:null,l:run.rest}]:[])];
}
const lootHead=(b,extra)=>[b&&b.kind!=="trash"&&b.kind!=="shared"?face(b.look,b.kind,"s"):h("span.heap",null,starSvg()),h("b",null,!b||b.kind==="trash"?t("lt_trash"):b.kind==="shared"?t("shared"):N(b.name)||t("rn_boss1")),extra];
function into(l,e){ // scrolls a list as far as needed, without moving the page
  if(!l||!e||l.scrollHeight<=l.clientHeight+1)return;
  const a=e.getBoundingClientRect().top-l.getBoundingClientRect().top+l.scrollTop,b=a+Math.min(e.offsetHeight,l.clientHeight-12);
  if(a<l.scrollTop)l.scrollTop=a-6;else if(b>l.scrollTop+l.clientHeight)l.scrollTop=b-l.clientHeight+6;
}
const showInList=k=>into(LP.scroll,LP.list[k]);
function liveUpdate(force){
  if(!LP||!planD)return;
  const v=liveV,on=mine(),f=floorNow();
  if(LP.floor!==f.id||LP.style!==liveStyle){floorMap();LP.tabs.replaceChildren(...floorTabs())}
  const run=on&&v.run,parts=runLoot(run),dk=JSON.stringify([lang,parts.map(p=>[p.b&&p.b.enc,p.l.map(x=>[x.id,x.t,x.who,x.roll,listed(x.id)])])]);
  const c=curStop(),all0=allStops(),at=c?all0.indexOf(c[0]):-1,key=c?[at,c[1],dk].join():"";
  if(LP.key!==key||force){LP.key=key;const p=bossPanel(),y=LP.at===at?LP.panel.scrollTop:0;LP.panel.replaceChildren(...(p?[p]:[]));LP.panel.scrollTop=y;if(LP.at!==at)showInList(at);LP.at=at}
  LP.stops.forEach((b,k)=>{if(!b)return;const z=planD.stops[k];b.classList.toggle("done",isDown(z));b.classList.toggle("fight",on&&z.e.includes(v.fight));b.classList.toggle("next",!!c&&c[1]==="next"&&c[0]===z);b.classList.toggle("sel",!!c&&c[0]===z)});
  placeNames();
  LP.list.forEach((b,k)=>{const z=all0[k];b.classList.toggle("done",isDown(z));b.setAttribute("aria-current",!!c&&c[0]===z)});
  // an arrow only where the log has just told place and direction; after some steps a dot for the last place, and how far one can be from it
  const P=on&&v.pos,sure=P&&P.exact&&!v.reach&&v.moved<=8;LP.me.hidden=!P||P.f!==f.id;LP.far.hidden=!P||P.f!==f.id||!v.reach;
  if(P&&P.f===f.id){for(const e of [LP.me,LP.far]){e.style.left=P.x*100+"%";e.style.top=P.y*100+"%"}
    if(v.reach)LP.far.style.width=v.reach*200+"%";
    LP.me.classList.toggle("last",!sure);LP.me.classList.toggle("noface",v.face===undefined);
    if(v.face!==undefined){const d=-v.face*180/Math.PI;LP.turn=LP.turn===undefined?d:LP.turn+((d-LP.turn)%360+540)%360-180;LP.me.style.setProperty("--turn",LP.turn+"deg")}}
  LP.trail.setAttribute("points",on&&v.trail&&v.trail[f.id]?ptsOf(v.trail[f.id]):"");
  LP.dots.replaceChildren(...(on&&v.group||[]).filter(g=>g.f===f.id).map(g=>{const i=h("i");i.style.left=g.x*100+"%";i.style.top=g.y*100+"%";return i}));
  const all=planD.stops.filter(z=>z.k==="boss"),n=all.filter(isDown).length;
  LP.count.replaceChildren(t("ll_count",{a:n,b:all.length}));LP.bar.style.width=all.length?100*n/all.length+"%":"0";
  LP.room.replaceChildren(on&&v.room?N(v.room):"",P&&!sure?h("small",{title:t("ll_why")},(v.room?" ":"")+(P.exact?t(v.moved>8?"ll_last":"ll_age",{t:P.age<100?t("ll_sec",{n:P.age}):t("ll_min",{n:Math.round(P.age/60)}),m:v.moved}):t("ll_about"))):"");
  if(dk!==LP.dropKey){const fresh=LP.dropKey!==undefined;LP.dropKey=dk;LP.drops.hidden=!parts.length;LP.drops.replaceChildren(h("h3",null,t("rn_live"),h("span",null,String(parts.reduce((n,p)=>n+p.l.length,0)),solo?null:h("button.linkish",{onclick(){go("dungeons","@runs:"+planD.key)}},t("ro_go")))),...parts.map(p=>h("section",null,h("h4",null,lootHead(p.b)),h("ul",null,p.l.map(x=>dropRow(x))))));if(fresh&&parts.length)into(LP.scroll,LP.drops)} // something new has dropped: into sight with it
  const roll=on||!planD?v.loot||[]:[];
  LP.roll.hidden=!roll.length;
  if(roll.join()!==LP.rolls){LP.rolls=roll.join();LP.roll.replaceChildren(h("b",null,t("ll_roll")),...roll.map(id=>{const x=liveI&&liveI.bosses.flatMap(b=>b.items).find(i=>i.id===id);const it=S.items.find(i=>i.id===id);return x||it?h("span",{class:listed(id)?"goal":""},named(x||it,listed(id)?h("small",null,t("i_isgoal")):null,"s")):null}).filter(Boolean))}
}
const floorTabs=()=>planD.floors.length<2?[]:planD.floors.map(f=>h("button",{"aria-pressed":LP.floor===f.id,onclick(){liveF=f.id===(mine()&&liveV.pos&&liveV.pos.f)?0:f.id;floorMap();LP.tabs.replaceChildren(...floorTabs());liveUpdate()}},N(f.name)));
// what the upgrades on the map and in the list are for: worn gear or one of the saved sets, and which specialization
function upsFor(){
  if(!real()||!S.los.length)return null;
  const sets=S.los.some(l=>l.set),name=l=>l.set?`${N(l.name)} (${N(l.spn)})`:sets&&l.key===""?`${t("lo_worn")} (${N(l.spn)})`:N(l.spn);
  return h("label.lopick",null,h("span",null,t("lo_for")),pickList(t("lo_for"),[...S.los.map(l=>[l.key,name(l)]),...S.others.map(o=>[o.key,N(o.name)])],S.lo,k=>pickLo((S.los.find(l=>l.key===k)||{}).on?"":k)));
}
let restOpen=true;try{restOpen=localStorage.gcRest!=="0"}catch{}
function conn(){ // how good the connection to the game is
  const v=liveV,s=!v.on?"off":v.strip?"good":!v.game?"nogame":v.inst||v.always?"nostrip":"wait";
  return h("div.conn",{class:s},h("i"),h("span",null,t("lc_"+s)),v.log&&!v.strip&&v.inst?h("small",null,t("lc_log")):null);
}
async function setLive(on){await api("settings",{live:on});await load();if(on)toast(t("lc_reload"))}
function livePage(){
  if(!liveV)return null;
  const pickD=h("label.lopick",null,h("span",null,t("ll_dun")),pickList(t("ll_dun"),[["",liveV.inst?t("ll_auto",{x:N((insts0().find(i=>i.key===liveV.inst)||{}).name)}):t("ll_wait")],...insts0().slice().sort((a,b)=>N(a.name).localeCompare(N(b.name),lang)).map(i=>[i.key,N(i.name)])],liveKey||"",async k=>{liveKey=k||null;await fetchView();draw()}));
  const head=h("header.lhead",null,h("div",null,h("h1",null,planD&&liveI?N(liveI.name):t("live"))),pickD,upsFor(),conn());
  const help=liveV.on&&!liveV.strip&&liveV.game&&liveV.inst?h("div.lhelp.small",null,h("p",null,t("lh_nostrip"))):null;
  LP=null;
  if(!planD)return h("div.livewrap",null,head,help,h("div.lempty",null,h("h2",null,t("ll_emptyH")),h("p",null,t("ll_empty")),h("div.cards",null,insts0().filter(i=>i.ups&&i.fit!==2).sort(bestFirst).slice(0,6).map(i=>h("button.dcard",{async onclick(){liveKey=i.key;await fetchView();draw()}},view2(i),h("span.txt",null,h("b",null,N(i.name)),h("small",null,levels(i))))))));
  LP={box:h("div.lmap"),hint:h("p.lhint",{hidden:true},t("ll_nopic")),tabs:h("div.seg.ftabs",{role:"group","aria-label":t("ll_floors")}),panel:h("div.lpanel"),back:h("div.lback",{"aria-hidden":"true"},view2({map:liveI&&liveI.map,art:true})),count:h("span"),bar:h("i"),room:h("p.lroom"),roll:h("div.lroll",{hidden:true}),drops:h("div.ldrops",{hidden:true})};
  const f=floorNow(),both=planD.floors.some(x=>x.drawn)&&planD.floors.some(x=>x.mini);
  LP.list=allStops().map((z,k)=>{const l=lootOf(z),goal=l&&l.items.some(x=>x.goal),ups=l?l.items.filter(x=>x.gain&&!x.beaten).length:0;
    return h("button",{class:z.k,onclick(){liveSel=liveSel===k?"":k;if(z.f)liveF=z.f;liveUpdate(true)}},h("span.no",null,z.n?String(z.n):"◇"),z.bag?h("span.heap",null,starSvg()):face(z.look,z.k==="boss"?"boss":"rare","s"),h("b",null,stopName(z),z.k!=="boss"?h("small",null,z.bag?t(l.items.length===1?"ro_item":"ro_items",{n:l.items.length}):t(z.k==="rare"?"ll_rare":"ll_opt")):null),goal?h("i.star",{title:t("i_isgoal")},starSvg()):null,ups?h("span.count",null,"+"+ups):null)});
  floorMap();LP.tabs.replaceChildren(...floorTabs());LP.tabs.hidden=planD.floors.length<2;
  let drag=null;
  const box=LP.box,mineLP=LP;
  new ResizeObserver(()=>{if(LP!==mineLP||!planD)return;if(liveZ.auto!==false)fitMap(floorNow());zoomMap()}).observe(box);
  box.addEventListener("wheel",e=>{e.preventDefault();const r=box.getBoundingClientRect(),q=boxOf(),z0=liveZ.z,z=Math.max(.6,Math.min(6,z0*(e.deltaY<0?1.2:1/1.2))),px=(e.clientX-r.left-r.width/2)/q.w*100,py=(e.clientY-r.top-r.height/2)/q.h*100;liveZ.x=px-(px-liveZ.x)*z/z0;liveZ.y=py-(py-liveZ.y)*z/z0;liveZ.z=z;liveZ.auto=false;zoomMap()},{passive:false});
  box.addEventListener("pointerdown",e=>{if(e.target.closest("button"))return;drag={x:e.clientX,y:e.clientY,ox:liveZ.x,oy:liveZ.y};box.setPointerCapture(e.pointerId);box.classList.add("drag")});
  box.addEventListener("pointermove",e=>{if(!drag)return;const q=boxOf();liveZ.x=drag.ox+(e.clientX-drag.x)/q.w*100;liveZ.y=drag.oy+(e.clientY-drag.y)/q.h*100;liveZ.auto=false;zoomMap()});
  box.addEventListener("pointerup",()=>{drag=null;box.classList.remove("drag")});
  const page=h("div.livewrap",null,head,help,h("div.lgrid",null,h("div.lleft",null,LP.roll,box,LP.hint,h("div.lbar",null,LP.tabs,LP.room,h("span.end",null,both?h("div.seg",{role:"group","aria-label":t("ll_style")},["mini","drawn"].map(k=>h("button",{"aria-pressed":liveStyle===k,onclick(){liveStyle=k;try{localStorage.gcMap=k}catch{}draw()}},t("ll_"+k)))):null,h("button.btn",{onclick(){liveZ={z:1,x:0,y:0};liveF=0;floorMap();LP.tabs.replaceChildren(...floorTabs());liveUpdate()}},t("ll_whole"))))),
    h("aside.lright",null,LP.panel,h("section.lroute",null,h("h3",null,t("ll_route"),LP.count),h("div.lprog",null,LP.bar),LP.scroll=h("div.lscroll",null,h("div.llist",null,LP.list),LP.drops)))));
  liveUpdate(true);requestAnimationFrame(()=>{if(LP===mineLP)liveUpdate()});
  return page;
}

// the search field from anywhere: the glass at the top, or Ctrl+K
async function toFind(){if(solo)return;const q=$(".qfind input");if(q){q.focus();q.select();return}if(view!=="home"&&view!=="goals")await go("goals",null,null);const i=$(".find input");if(i){i.focus();i.select()}}
addEventListener("keydown",e=>{if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==="k"){e.preventDefault();toFind()}});
// the popout and the app show upgrades for the same specialization
addEventListener("storage",e=>{if(e.key!=="gcLo"||!S)return;const k=loOf(S.char);if(k!==lo){lo=k;load()}});
// a button clicked with the mouse keeps the focus, and gets a frame as soon as any key is pressed, even for a screenshot
document.addEventListener("click",e=>{const f=document.activeElement;if(e.detail>0&&f&&(f.tagName==="BUTTON"||f.tagName==="SUMMARY"))f.blur()});
const es=new EventSource("/api/events"+(solo?"?solo":""));
let was=false,namesT=0,cameFrom=-1;
function liveOpen(){ // someone typing in this window is not interrupted, but the map comes as soon as they are done
  if(!S.here||wasHere)return;
  if(S.auto&&!solo&&!S.popout&&(view!=="live"||liveKey)){
    if(document.hasFocus()&&(document.activeElement?.tagName==="INPUT"||$("dialog[open]"))){setTimeout(async()=>{if(S.here&&!wasHere){if(liveOpen())await liveShow()}},2000);return}
    document.querySelectorAll("dialog").forEach(d=>d.close());
    const s=snap(),was=sig();opening++;liveKey=null;view="live";step(s,was);cameFrom=at;wasHere=S.here;
    return true;
  }
  wasHere=S.here;
}
async function liveShow(){await fetchView();draw();$(".main").scrollTop=0}
es.onmessage=async e=>{
  if(e.data==="live"){if(view==="live")liveTick();return}
  if(e.data==="hello"){if(was)load();was=true;return}
  if(e.data==="here"){
    S=await api("state?"+cq());
    if(S.here){ // the live map comes up with the dungeon ...
      if(!wasHere&&liveOpen())return liveShow();
    }else{ // ... and goes with it, back to where you were
      const home=wasHere&&S.auto&&view==="live"&&!liveKey&&cameFrom>0&&at>=cameFrom?cameFrom-1-at:0;
      if(solo&&wasHere&&/[?&]auto/.test(location.search))setTimeout(()=>{if(S.here)return;window.close();setTimeout(()=>{liveKey=null;if(view!=="live")go("live")},400)},1500); // it came with the dungeon, so it goes with it
      wasHere="";cameFrom=-1;
      if(home){history.go(home);return}
    }
    await fetchView();draw();return;
  }
  if(e.data==="plan"){planD=null;if(view==="live"){await fetchView();draw()}return} // a boss stands elsewhere than our map had it
  if(e.data==="runs"){if(view==="dungeons"&&instKey&&instKey!=="@all"&&instKey!=="@places"&&instKey!=="@quick"&&document.activeElement?.tagName!=="SELECT"){const o=opened();await fetchView();draw();reopen(o)}return}
  if(e.data==="names"){ // German names came in: show them when nobody is in the middle of something
    clearTimeout(namesT);
    let n=0;
    const calm=async()=>{
      const f=document.activeElement,typing=f?.tagName==="INPUT"&&!f.closest(".find,.qfind"),choosing=f?.tagName==="SELECT"&&n<8,reading=tipFor&&n<2;n++;
      if(typing||choosing||reading){namesT=setTimeout(calm,1500);return}
      const was=opened();await load();reopen(was);
    };
    return calm();
  }
  const came=await load();
  if(e.data==="game"&&!came)toast(t("to_game"));
  if(e.data==="data")toast(t(S.dataErr?"to_datafail":"to_data"));
};
load().then(async()=>{ // started inside a dungeon
  if(!S?.here||wasHere)return;
  if(view!=="home"){wasHere=S.here;return}
  if(liveOpen())liveShow();
});
})();
