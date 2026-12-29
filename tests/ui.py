"""Opens every page the way a person does, in both languages, and looks for errors, holes in texts and things that stick out.
usage: python3 tests/ui.py [http://127.0.0.1:47999/] [items] [quests]   (needs a running app with a character, see e2e.py --serve)"""
import sys,json,random,gzip,os,urllib.request,urllib.parse,collections
from playwright.sync_api import sync_playwright
HERE=os.path.dirname(os.path.abspath(__file__)); U=sys.argv[1] if len(sys.argv)>1 else 'http://127.0.0.1:47999/'
NI,NQ=(int(sys.argv[i]) if len(sys.argv)>i else d for i,d in((2,150),(3,150)))
get=lambda x:json.load(urllib.request.urlopen(U+'api/'+x)); s=get('state'); runs=get('runs')['inst']; random.seed(11)
rd=lambda n:json.load(gzip.open(f'{HERE}/../data/{n}.json.gz'))
gear,q,loot,guide,farm=rd('gear'),rd('quests')['quests'],rd('loot')['instances'],rd('guide'),rd('farm')
items=random.sample(sorted(gear['items']),NI)+random.sample(sorted(farm['items']),min(60,NI))
regs=[r['k'] for r in get('quests?max=1&all=1')['regs']]
who=random.sample(sorted('n'+k for k in guide['npcs']),NQ//2)+random.sample(sorted('o'+k for k in guide['objects']),20)
quests=random.sample(sorted(k for k,x in q.items() if x.get('rewards') or x.get('choices')),NQ)+random.sample(sorted(q),NQ//2)
LOOK="""()=>{const out=[],m=document.querySelector('.main'),mr=m.getBoundingClientRect();
for(const e of m.querySelectorAll('*')){
  if(e.closest('svg,.lin,.motes,.hero .art'))continue;
  if(!e.children.length){const t=e.textContent;if(/undefined|\\bNaN\\b|\\[object|\\{[a-z]\\}|Infinity|null\\b/.test(t))out.push(['text',t.slice(0,90)])}
  const r=e.getBoundingClientRect();if(!r.width||!r.height)continue;
  if(r.right>mr.right+1&&!e.closest('.hero'))out.push(['out right',e.className+' '+e.textContent.slice(0,50)]);
  if(['BUTTON','B','H1','H2','H3','SMALL','P','SPAN'].includes(e.tagName)&&e.scrollWidth>e.clientWidth+2&&!e.closest('.face')&&getComputedStyle(e).overflowX==='hidden')out.push(['cut',e.className+' '+e.textContent.slice(0,50)]);
}
const vis=e=>{const r=e.getBoundingClientRect();return r.width>1&&r.height>1&&getComputedStyle(e).visibility!=='hidden'};
for(const box of m.querySelectorAll('li,.qrow,.person,.lboss,.from,section.boss,.run section,.tally section,.dcard .txt,.who2,.row1,.lhead,.bar,.llist button,.herotext')){
  const k=[...box.children].filter(e=>vis(e)&&!['absolute','fixed'].includes(getComputedStyle(e).position)&&!e.matches('.figure,svg'));
  for(let i=0;i<k.length;i++)for(let j=i+1;j<k.length;j++){const a=k[i].getBoundingClientRect(),b=k[j].getBoundingClientRect(),x=Math.min(a.right,b.right)-Math.max(a.left,b.left),y=Math.min(a.bottom,b.bottom)-Math.max(a.top,b.top);if(x>3&&y>4)out.push(['overlap',(box.className||box.tagName)+': '+k[j].textContent.slice(0,40)])}}
if(!m.querySelector('h1'))out.push(['no heading',location.href]);
return out.slice(0,6)}"""
bad=collections.Counter(); n=0; first={}
with sync_playwright() as p:
    b=p.chromium.launch(); err=[]
    for W,H,lang in ((1440,900,'de'),(1120,760,'en'),(820,900,'de')):
        pg=b.new_page(viewport={'width':W,'height':H}); pg.on('pageerror',lambda e:err.append(str(e))); pg.on('console',lambda m:err.append(m.text) if m.type=='error' and '404' not in m.text else None)
        pg.route('**/app.js',lambda r:r.fulfill(body=open(HERE+'/../web/app.js',encoding='utf-8').read().replace('load().then(async',r'window.GC={go,open,openQuest,openWho,openQuests,setF,live(k){liveKey=k;return go("live")},busy:()=>loads};load().then(async'),content_type='text/javascript'))
        pg.goto(U); pg.wait_for_timeout(1000); pg.get_by_role('button',name=lang.upper(),exact=True).click(); pg.wait_for_timeout(500)
        some=lambda l,k:l if (W,lang)==(1440,'de') else l[:k]
        jobs=[(f'page {v}',f'GC.go("{v}")') for v in('home','settings','bis','character')]+[('lists','GC.go("goals",null,null)')]+[(f'dungeons {k}',f'GC.go("dungeons","{k}")') for k in('@all','@quick','@places','@runs')]+[('runs '+r['key'],'GC.go("dungeons",'+json.dumps('@runs:'+r['key'])+')') for r in runs]
        jobs+=[('dungeon '+i['name'],'GC.go("dungeons",'+json.dumps(i['name'])+')') for i in loot]+[('map '+i['name'],'GC.live('+json.dumps(i['name'])+')') for i in loot]+[('map, boss '+i['name'],'GC.live('+json.dumps(i['name'])+').then(()=>{const l=document.querySelectorAll(".llist button");l[Math.floor(l.length/2)]?.click()})') for i in loot]
        jobs+=[('item '+i,f'GC.open({i})') for i in some(items,25)]+[('quest '+i,f'GC.openQuest({i})') for i in some(quests,40)]
        ask=lambda **k:'GC.openQuests('+json.dumps(k)+')'
        jobs+=[('quests',ask())]+[('quests in '+r,ask(reg=r)) for r in some(regs,25)]+[('quests '+json.dumps(k),ask(**k)) for k in({'q':'linken'},{'q':'defias','all':True},{'q':'6502'},{'q':'the'},{'q':'zzzz'},{'s':'ready'},{'s':'done'},{'s':'log'},{'kind':'raid'},{'kind':'class'},{'gear':'up','sort':'up'},{'lv':'near'},{'lv':'11-20','sort':'name'},{'reg':'z17','all':True},{'reg':'z17','q':'zhevra'})]
        jobs+=[('who '+i,f'GC.openWho("{i}")') for i in some(who,25)]
        for name,js in jobs:
            e0=len(err); pg.evaluate('async()=>{await ('+js+')}'); pg.wait_for_timeout(25); n+=1
            for k,t in pg.evaluate(LOOK)+[['error',x] for x in err[e0:]]:
                bad[(k,t[:60])]+=1; first.setdefault((k,t[:60]),f'{name} ({W} {lang})')
        pg.close()
print(n,'pages,',len(bad),'findings')
for (k,t),c in bad.most_common(40): print(f'  {c}x {k}: {t}  [{first[(k,t)]}]')
sys.exit(1 if bad else 0)
