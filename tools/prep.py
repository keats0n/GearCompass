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
