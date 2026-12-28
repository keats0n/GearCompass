#!/usr/bin/env python3
"""Builds the embedded data snapshot, the German name pack and the addon's item index.
usage: prep.py <kb dir with Zenial-Gear-Data, foreverdata, qdb>"""
import sys, json, gzip, os, re, collections
KB=sys.argv[1]; OUT=os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
J=lambda p: json.load(open(os.path.join(KB,p),encoding='utf-8'))
gear=J('Zenial-Gear-Data/data/gear.json'); auc=J('Zenial-Gear-Data/data/auction.json')
fd={k:J(f'foreverdata/{k}.json') for k in('loot','factions','professions','quests')}

TOK=re.compile(r"""\s+|--[^\n]*|(?P<s>'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*")|(?P<n>-?\d+\.?\d*(?:[eE][-+]?\d+)?)|(?P<w>[A-Za-z_]\w*)|(?P<y>[{}\[\]=,;])""")
def lua(text):
    toks=[]; pos=0
    for m in TOK.finditer(text):
        assert m.start()==pos,text[pos:pos+60]; pos=m.end()
        if m.lastgroup: toks.append((m.lastgroup,m.group()))
    assert pos==len(text)
    i=1 if toks[0]==('w','return') else 0
    def val():
        nonlocal i
        k,v=toks[i]; i+=1
        if k=='y' and v=='{':
            t={};n=0
            while True:
                k,v=toks[i]
                if v=='}' and k=='y': i+=1; return t
                if k=='y' and v in',;': i+=1; continue
                if k=='y' and v=='[': i+=1; key=val(); i+=2; t[key]=val(); continue
                n+=1; x=val()
                if x is not None: t[n]=x
        if k=='s': return re.sub(r'\\(.)',lambda e:{'n':'\n'}.get(e[1],e[1]),v[1:-1])
        if k=='n': return float(v) if any(c in v for c in'.eE') else int(v)
        return {'nil':None,'true':True,'false':False}[v]
    return val()
def table(path,pat):
    s=open(os.path.join(KB,'qdb',path),encoding='utf-8').read()
    return lua(re.search(pat+r'\s*\[\[(.*?)\]\]',s,re.S)[1])
qq=table('data/Forever/foreverQuestDB.lua',r'questData =')
qi=table('data/Forever/foreverItemDB.lua',r'itemData =')
qn=table('data/Forever/foreverNpcDB.lua',r'npcData =')
qo=table('data/Forever/foreverObjectDB.lua',r'objectData =')
D='l10n/Forever/lookup%s/deDE.lua'
di,dn,dq,do_=[table(D%x,r'loadstring\(') for x in('Items','Npcs','Quests','Objects')]
quests=fd['quests']['quests']
de={'items':{},'npcs':{},'quests':{},'objects':{},'questx':{},'maps':{}}
# German names are only taken where the English name is still the same in Forever
en={}
for src in(fd['quests']['items'],fd['loot']['items'],fd['professions']['items'],fd['factions']['items']):
    for k,v in src.items(): en[k]=v['name']
for k,v in auc['items'].items():
    en.setdefault(k,v[0])
    if v[1]: de['items'][k]=v[1]
for k,n in di.items():
    k=str(k)
    if isinstance(n,str) and en.get(k,'')==qi.get(int(k),{}).get(1) and k not in de['items'] and n!=en[k]: de['items'][k]=n
npcen={}
for s in(fd['quests'],fd['loot'],fd['professions'],fd['factions']):
    for k,v in (s.get('npcs') or s.get('creatures')).items(): npcen[k]=v['name']
objen={}
for s in(fd['quests'],fd['loot'],fd['professions'],fd['factions']):
    for k,v in s['objects'].items(): objen[k]=v['name']
for k,v in dn.items():
    n=v.get(1) if isinstance(v,dict) else v; e=qn.get(k,{}).get(1)
    if n and n!=e and npcen.get(str(k),e)==e: de['npcs'][str(k)]=n
for k,n in do_.items():
    e=qo.get(k,{}).get(1)
    if isinstance(n,str) and n!=e and objen.get(str(k),e)==e: de['objects'][str(k)]=n
for k,v in dq.items():
    n=v.get(1); e=qq.get(k,{}).get(1); q=quests.get(str(k))
    if n and q and q['title']==e and n!=e: de['quests'][str(k)]=n
for k,v in gear['quests'].items():
    if v.get('de') and k in quests and quests[k]['title']==v['n']: de['quests'][k]=v['de']
for k,v in qq.items():
    x={}
    if isinstance(v.get(18),dict): x['sk']=[v[18].get(1),v[18].get(2)]
    if isinstance(v.get(19),dict): x['rep']=[v[19].get(1),v[19].get(2)]
    if x and str(k) in quests: de['questx'][str(k)]=x
# ui map names the gear data does not carry: vote by the zone of the quests that start there
have={v['m'] for v in gear['zones'].values() if v.get('m')}
vote=collections.defaultdict(collections.Counter)
for q in quests.values():
    for s in q.get('starts',[]):
        p=fd['quests']['npcs'].get(s[1:],{}).get('place') if s[0]=='n' else None
        if p and p[0] not in have and q.get('zone'): vote[p[0]][str(q['zone'])]+=1
for m,c in vote.items():
    z,n=c.most_common(1)[0]
    if n>=20: v=fd['quests']['zones'][z]; de['maps'][str(m)]={'n':v['name'],'de':v.get('names',{}).get('deDE',v['name'])}
de['maps']['1414']={'n':'Kalimdor','de':'Kalimdor'}; de['maps']['1415']={'n':'Eastern Kingdoms','de':'Östliche Königreiche'}
# extras that need further sources; without them what is already in the pack stays
old={}
try: old=json.load(gzip.open(f'{OUT}/data/de.json.gz'))
except OSError: pass
lf=os.path.join(KB,'lfdata/lf.csv')
if os.path.exists(lf): # icon file id -> icon name (github.com/wowdev/wow-listfile)
    ids={i['ic'] for x in('items','recipes','ritems','materials') for i in gear[x].values() if i.get('ic')}
    de['icons']={}
    for l in open(lf,encoding='utf-8'):
        a,_,b=l.strip().partition(';')
        if b.startswith('interface/icons/') and int(a) in ids: de['icons'][a]=b[16:-4]
else: de['icons']=old.get('icons',{})
sold={k for k,i in gear['items'].items() if any(x['t']=='vendor' for x in i.get('src',[]))}
de['prices']={k:auc['items'][k][8] for k in sold if k in auc['items'] and len(auc['items'][k])>8 and auc['items'][k][8]}
bg=os.path.join(KB,'ref_ForeverTrackerPlus/Tracker/BisGuides.lua')
if os.path.exists(bg): # best in slot lists of the guides, read as text; negative = the guide's own pick
    de['bis']={}
    part=open(bg,encoding='utf-8').read().split('ns.bisGuides = {',1)[1].split('\nns.',1)[0]
    src=cls=None
    for l in part.split('\n'):
        if m:=re.fullmatch(r'\t(\w+) = \{',l): src=m[1]
        elif m:=re.fullmatch(r'\t\t([A-Z]+) = \{',l): cls=m[1]
        elif m:=re.fullmatch(r'\t\t\t\["([^"]+)"\] = \{(.*)\},?',l):
            sp={'Feral DPS':'feral-cat','Feral Tank':'feral-bear'}.get(m[1],m[1].lower().replace(' ','-'))
            sl={a:[int(x) for x in b.split(',') if x] for a,b in re.findall(r'(\w+)=\{([-\d,]*)\}',m[2])}
            de['bis'].setdefault(src,{}).setdefault(cls,{})[sp]=sl
    want={(c,b['id']) for c,x in gear['classes'].items() for b in x['builds']}
    for x,v in de['bis'].items():
        got={(c,z) for c in v for z in v[c]}; print('bis',x,len(got),'fremd',got-want,'fehlt',len(want-got))
else: de['bis']=old.get('bis',{})
T=os.path.join(KB,'ref_ForeverTrackerPlus/Tracker/')
de['t05'],de['reals']=old.get('t05',{}),old.get('reals',{})
if os.path.exists(T+'T05Prereq.lua'): # tier 0.5 pieces come packed in sets, so the quests only name the pack: piece -> [tier 0 item, quests]
    t=open(T+'T05Prereq.lua',encoding='utf-8').read()
    steps=[{c:[int(x) for x in q.split(',') if x.strip()] for c,q in re.findall(r'([A-Z]+) = \{([\d, ]+)\}',l)} for l in t.split('t05StepQuests = {',1)[1].split('\n')[1:5]]
    assert all(len(x)==9 for x in steps)
    de['t05']={i:[int(a),*[q for q in steps[int(n)-1][c] if str(q) in quests]] for i,a,n,c in re.findall(r'\[(\d+)\] = \{ (\d+), (\d), "([A-Z]+)" \}',t)}
if os.path.exists(T+'LootData.lua'): # what Pix Xizzix sells for Tarnished Undermine Reals
    l=open(T+'LootData.lua',encoding='utf-8').read().split('name = "Tarnished Undermine Real", items = {',1)[1].split('\n',1)[0]
    de['reals']={a:int(b) for a,b in re.findall(r'\{(\d+),(\d+)\}',l)}
def strip(o):
    if isinstance(o,dict):
        return {k:(({'deDE':v['deDE']} if 'deDE' in v else {}) if k in('names','game_names') and isinstance(v,dict) else strip(v)) for k,v in o.items() if k not in('descriptions','description','stats','effects')}
    return [strip(x) for x in o] if isinstance(o,list) else o
def dump(n,o):
    b=json.dumps(o,ensure_ascii=False,separators=(',',':')).encode()
    with open(f'{OUT}/data/{n}.json.gz','wb') as f:
        with gzip.GzipFile(fileobj=f,mode='wb',mtime=0,compresslevel=9) as g: g.write(b)
    print(n,len(b),os.path.getsize(f'{OUT}/data/{n}.json.gz'))
dump('gear',gear)
for k,v in fd.items(): dump(k,strip(v))
dump('de',de)
import datetime; open(f'{OUT}/data/date.txt','w').write(datetime.date.today().isoformat())
print({k:len(v) for k,v in de.items()},'quests',len(quests))
# talent nodes per tree, so the addon can tell the specialization (ForeverTrackerPlus, GPL-3.0)
tb=os.path.join(KB,'ref_ForeverTrackerPlus/Tracker/TalentBuilds.lua')
if os.path.exists(tb):
    t=open(tb,encoding='utf-8').read()
    ID={'WARRIOR':1,'PALADIN':2,'HUNTER':3,'ROGUE':4,'PRIEST':5,'SHAMAN':7,'MAGE':8,'WARLOCK':9,'DRUID':11}
    o=['-- Generated by tools/prep.py. Talent node IDs per class and tree, from ForeverTrackerPlus (GPL-3.0).','local _, ns = ...','ns.talents = {']
    for m in re.finditer(r'(\w+) = \{ talents = \{(.*?)\n\t\}, trees = \{ (\d+), (\d+), (\d+) \}',t,re.S):
        ids=re.findall(r'\n\t\t\{ (\d+)',m[2]); a,b,c=map(int,m.groups()[2:]); assert c==len(ids)
        o.append(f"  [{ID[m[1]]}] = {{ {{ {', '.join(ids[:a])} }}, {{ {', '.join(ids[a:b])} }}, {{ {', '.join(ids[b:])} }} }},")
    assert len(o)==12
    open(f'{OUT}/addon/GearCompass/Talents.lua','w',encoding='utf-8',newline='\n').write('\n'.join(o)+'\n}\n')

# ---- where to farm: materials and recipes, with drop rates (forever-db) and places (Questie)
FDB=os.path.join(KB,'forever-db/ForeverDB')
if os.path.isdir(FDB):
    want_={k for k in gear['materials']}|{str(x[0]) for r in gear['recipes'].values() for x in r.get('rg',[])}|{str(x) for r in gear['recipes'].values() for x in r.get('ri',[])}|set(gear['ritems'])
    # every trade good, also those no gear needs
    fi,fn,ff,fm={},{},{},{}
    for f in sorted(os.listdir(FDB)):
        cur=None
        for l in open(os.path.join(FDB,f),encoding='utf-8') if f.endswith('.lua') else ():
            m=re.match(r'D\.(\w+) = D\.\1 or',l)
            if m: cur=m[1]; continue
            if cur=='item' and (m:=re.match(r't\[(\d+)\]=\{"((?:\\.|[^"\\])*)",(\d+|nil),[^,]*,[^,]*,7,(\d+),\d+,(\d+)\}',l)): fi[m[1]]=[m[2].replace('\\"','"'),int(m[3]) if m[3]!='nil' else 1,int(m[5]),int(m[4])]
            elif cur=='npc' and (m:=re.match(r't\[(\d+)\]=\{"((?:\\.|[^"\\])*)",(?:nil|"(?:\\.|[^"\\])*"),(\d+),(\d+)(?:,(\d+))?',l)): fn[int(m[1])]=[m[2].replace('\\"','"'),int(m[3]),int(m[4]),int(m[5] or 0)]
            elif cur=='nfac' and (m:=re.match(r't\[(\d+)\]="(\w+)"',l)): ff[int(m[1])]=m[2]
            elif cur=='spm' and (m:=re.match(r't\["([co]\d+)"\]=\{(.*)\}$',l.strip())): fm[m[1]]={int(a):[int(x) for x in b.split(',') if x] for a,b in re.findall(r'\[(\d+)\]=\{([\d,]*)\}',m[2])}
    want_|=set(fi)
    sec={x:{} for x in('drop','odrop','skin','vend')}; cur=None
    for f in sorted(os.listdir(FDB)):
        if not f.endswith('.lua'): continue
        for l in open(os.path.join(FDB,f),encoding='utf-8'):
            m=re.match(r'D\.(\w+) = D\.\1 or',l)
            if m: cur=m[1]
            elif cur in sec:
                m=re.match(r't\[(\d+)\]=\{([\d,]+)\}',l)
                if m and m[1] in want_:
                    v=[int(x) for x in m[2].split(',')]; sec[cur][m[1]]=v if cur=='vend' else list(zip(v[::2],v[1::2]))
    inst={str(i['map']) for i in fd['loot']['instances']}
    zone_ok={k for k,z in gear['zones'].items() if z.get('m')}-{'2597'}
    sub={'9','132','133','154','188','19','220','363','978','1116','1517','1717','1769'} # parts of a zone, drawn on its map
    areas={v['m']:k for k,v in gear['zones'].items() if k in zone_ok-sub}; extra={}
    for m,c in vote.items(): # new zones of Forever
        z,n=c.most_common(1)[0]
        if n>=20 and m not in areas: areas[m]=z; zone_ok.add(z); extra[z]={**de['maps'][str(m)],'m':m}
    def spots(sp,key=None):
        """zone -> x, y in tenths of a percent; crowded zones are thinned out"""
        o={}; at={}
        for a,l in (sp or {}).items():
            if str(a) in zone_ok: at[str(a)]=[(round(p[1]*10),round(p[2]*10)) for p in l.values() if isinstance(p,dict) and p.get(1,-1)>=0]
        if not any(at.values()):
            for m,v in fm.get(key,{}).items():
                if m in areas and v: at[areas[m]]=list(zip(v[::2],v[1::2]))
        for a,pts in at.items():
            n=len(pts)
            for cell in(10,20,30):
                if len(pts)<=40: break
                c={}
                for x,y in pts: c.setdefault((x//cell,y//cell),(x,y))
                pts=list(c.values())
            if pts: o[str(a)]=[n]+[v for p in pts for v in p]
        return o
    farm={'items':{},'npcs':{},'objects':{},'zones':extra}
    made={str(r.get('item')) for x in fd['professions']['professions'] for r in (x.get('recipes') or [])} if isinstance(fd['professions']['professions'],list) else {str(r.get('item')) for x in fd['professions']['professions'].values() for r in (x.get('recipes') or [])}
    def who(i):
        if qn.get(i): return qn[i]
        f=fn.get(i); return {1:f[0],4:f[1],5:f[2],6:f[3],13:ff.get(i)} if f else None
    def npc(i):
        k=str(i); q=who(i)
        if k in farm['npcs']: return farm['npcs'][k]
        if not q: return None
        s=spots(q.get(7),'c'+k); g=gear['npcs'].get(k,{}); im=str(next(iter([a for a in (q.get(7) or {}) if str(a) not in zone_ok]),0))
        e={'n':q[1],'de':de['npcs'].get(k) or g.get('de') or (dn.get(i,{}).get(1) if isinstance(dn.get(i),dict) else '') or '','lo':q.get(4) or 0,'hi':q.get(5) or 0,'r':q.get(6) or 0,'f':q.get(13) or '','s':s}
        if e['de']==e['n']: e['de']=''
        if not s: e['i']=g.get('i') or 0
        farm['npcs'][k]={a:b for a,b in e.items() if b not in('',0,{}) or a in('n','lo')}; return farm['npcs'][k]
    def objx(i):
        k=str(i); q=qo.get(i)
        if not q: return None
        s=spots(q.get(4),'o'+k)
        if not s: return None
        d=do_.get(i); d=d if isinstance(d,str) and d!=q[1] else ''
        farm['objects'].setdefault(k,{a:b for a,b in {'n':q[1],'de':d,'s':s}.items() if b}); return s
    def best(l,by,n=26):
        """the creatures worth naming: those that make up the best zones"""
        val=[]
        for i,r in l:
            q=who(i)
            if not q or q.get(13): continue
            z=spots(q.get(7),'c'+str(i)); c=sum(v[0] for v in z.values()); hard=.25 if (q.get(6) or 0) in(1,2,3) else 1
            val.append((min(r or 60,by)*max(c,.5)*hard,i,r))
        val.sort(reverse=True); return [[i,r] for _,i,r in val[:n]]
    for k in sorted(want_,key=int):
        e={}
        for key,src,cap in(('d',sec['drop'],5000),('s',sec['skin'],10000)):
            l=src.get(k,[]); known=[x for x in l if x[1]>0]; l=best(known or l,cap)
            l=[x for x in l if npc(x[0])]
            if l: e[key]=l
        if 'd' in e and k in fi and fi[k][3]==6: e['s']=(e.get('s',[])+[x for x in e.pop('d') if x[0] not in {y[0] for y in e.get('s',[])}])[:26] # leather comes from skinning
        o=[[i,r] for i,r in sec['odrop'].get(k,[]) if r>=100 and i!=180248 and objx(i)] # 180248: a school that is only there during the fishing contest
        top=max([x[1] for x in o],default=0); o=[x for x in o if x[1]*5>=top] # a vein beats the odd chest
        if top>=5000 and 'd' in e: e['d']=[x for x in e['d'] if x[1]>=1000]
        if not e.get('d',1): del e['d']
        o.sort(key=lambda x:-x[1]*sum(v[0] for v in farm['objects'][str(x[0])]['s'].values()))
        if o: e['o']=o[:20]
        v=[i for i in sec['vend'].get(k,[]) if npc(i) and farm['npcs'][str(i)].get('s')]
        if v: e['v']=v[:40]
        if e or k in fi and k in made:
            if k in fi and k not in gear['materials'] and k not in gear['ritems']:
                n,q,ic,_=fi[k]; e.update({'n':n,'q':q,'ic':ic}); d=di.get(int(k)); d=d if isinstance(d,str) else auc['items'].get(k,['',''])[1]
                if d and d!=n: e['de']=d
            if len(e)>(3 if 'n' in e else 0) or k in made: farm['items'][k]=e
    # creatures the item pages name anyway get their places too
    for src in(fd['loot']['creatures'],):
        for k in src: npc(int(k))
    used={str(x[0]) for e in farm['items'].values() for x in e.get('o',[])}
    farm['objects']={k:v for k,v in farm['objects'].items() if k in used}
    for k in list(farm['npcs']):
        if not farm['npcs'][k].get('s') and k not in {str(x[0]) for e in farm['items'].values() for x in e.get('d',[])+e.get('s',[])}: del farm['npcs'][k]
    if os.path.exists(lf): # icons of the added items
        ids={e['ic'] for e in farm['items'].values() if e.get('ic')}; farm['icons']={}
        for l in open(lf,encoding='utf-8'):
            a,_,b=l.strip().partition(';')
            if b.startswith('interface/icons/') and int(a) in ids: farm['icons'][a]=b[16:-4]
    dump('farm',farm)
    print('farm',{k:len(v) for k,v in farm.items()})

# ---- every picture of the game by its number, for gear sets, shirts and tabards; numbers never change, so this one is only built in
if os.path.exists(lf):
    ic={}
    for l in open(lf,encoding='utf-8'):
        a,_,b=l.strip().lower().partition(';')
        if b.startswith('interface/icons/') and b.endswith('.blp') and re.fullmatch(r"[a-z0-9_ .'()-]+",b[16:-4]): ic[a]=b[16:-4]
    dump('icons',ic)
