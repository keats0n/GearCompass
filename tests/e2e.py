import urllib.parse, sys, os, json, time, subprocess, shutil, urllib.request, urllib.error, tempfile
from lupa import lua51
HERE=os.path.dirname(os.path.abspath(__file__)); BIN=sys.argv[1]; SERVE='--serve' in sys.argv
T='/tmp/gctest'; shutil.rmtree(T,ignore_errors=True)
wow=f'{T}/World of Warcraft'; fl=f'{wow}/_forever_'; os.makedirs(f'{fl}/Interface/AddOns'); os.makedirs(f'{wow}/_retail_')
svp=f'{fl}/WTF/Account/123#1/SavedVariables'; os.makedirs(svp); sv=f'{svp}/GearCompass.lua'
ad=f'{fl}/Interface/AddOns/GearCompass'; PORT='47999'
p=subprocess.Popen([BIN,'-no-window','-offline','-dir',f'{T}/cfg','-port',PORT])
U=f'http://127.0.0.1:{PORT}/api/'
def get(x): return json.load(urllib.request.urlopen(U+x))
def post(x,b,hd={'X-GearCompass':'1'}): return json.load(urllib.request.urlopen(urllib.request.Request(U+x,json.dumps(b).encode(),{'Content-Type':'application/json',**hd})))
def ok(c,m):
    print(('ok   ' if c else 'FAIL ')+m)
    if not c: p.kill(); sys.exit(1)
for _ in range(60):
    try: s=get('state'); break
    except Exception: time.sleep(.1)
ok(s['chars']==[] and s['count']>12000,'starts without a game')
ok(post('op',{'char':s['char'],'op':'newlist','list':'Mats'}).get('ok') and post('op',{'char':s['char'],'op':'add','items':[14256],'list':'Mats','n':5}).get('ok'),'lists work without a game')
s=get('state'); ok(s['lists']==['Mats'] and s['items'][0]['need']==5 and s['local']==1,'and are shown')
ok(post('op',{'char':s['char'],'op':'import'}).get('error')=='nochar' and get('state')['local']==1,'nothing is thrown away before there is a character')
ok(post('settings',{'wowDir':f'{wow}/_retail_'}).get('error')=='wrongflavor','rejects another WoW version')
ok(post('settings',{'wowDir':'/nope'}).get('error')=='nofolder','rejects a missing folder')
ok(post('settings',{'wowDir':f'"{wow}"'}).get('ok'),'takes the WoW folder')
ok(post('install',{}).get('ok') and sorted(os.listdir(ad))==['AppData.lua','Core.lua','Data.lua','GearCompass.toc','ItemIndex.lua','Look.lua','Talents.lua','UI.lua','Upgrades.lua','media'],'installs the addon')
try: post('op',{'char':'x','items':[1],'op':'add'},{}); ok(False,'csrf')
except urllib.error.HTTPError as e: ok(e.code==403,'refuses requests from other web pages')
try: urllib.request.urlopen(urllib.request.Request(U+'state',headers={'Host':'evil.example'})); ok(False,'host')
except urllib.error.HTTPError as e: ok(e.code==403,'refuses foreign host names')

SIM='''SIM={version="'''+open(HERE+'/../version.txt').read().strip()+'''",now=%d,level=56,mod=false,equip={[1]=13404,[5]=8126,[7]=9291,[8]=12555,[16]=943,[11]=13098,[12]=9533,[15]=12552,[13]=11815},suffix={[8126]={ITEM_MOD_AGILITY_SHORT=20,ITEM_MOD_STAMINA_SHORT=19}},
 talents={[104773]=1,[104757]=5},spells={},done={4903,4941,4974},log={6566},skills={[165]=285,[185]=300,[129]=300},rep={[529]=5200,[2819]=0,[270]=0},
 bag={[1]={8170,22},[2]={14341,1},[3]={7146,1},[4]={12927,1},[5]={18380,1}},bank={[15417]=9,[12590]=1,[13098]=0,[2244]=1}}'''%int(time.time())
def client(saved):
    L=lua51.LuaRuntime(unpack_returned_tuples=True,encoding='utf-8')
    L.execute(SIM); L.execute(open(f'{HERE}/wowsim.lua').read())
    if saved: L.execute(saved)
    ns=L.table()
    ld=L.eval('function(src,name,ns) local f=assert(loadstring(src,name)); return f("GearCompass",ns) end')
    toc=[l.strip() for l in open(f'{ad}/GearCompass.toc') if l.strip() and l[0]!='#']
    for f in toc: ld(open(f'{ad}/{f}',encoding='utf-8').read(),'@'+f,ns)
    L.execute('SIM_FIRE("ADDON_LOADED","GearCompass"); SIM_FIRE("PLAYER_LOGIN"); SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS()')
    return L,ns
def save(L):
    x=L.eval('SIM_SAVE()'); open(sv,'w',encoding='utf-8').write(x); return x
def wait(f):
    for _ in range(50):
        s=get('state')
        if f(s): return s
        time.sleep(.1)
    return s
L,ns=client(None)
cmd=L.eval('function(m) SlashCmdList.GEARCOMPASS(m) end')
cmd('')                                             # opens the window
cmd('add Teufelssaurierstulpen'); cmd('add 12640')
cmd('add |cffa335ee|Hitem:19325::::::::60:::::|h[Don Julio\'s Band]|h|r')
cmd('add https://www.wowhead.com/forever/item=278948/destructive-bindings')
L.execute('SIM.mod=true; HandleModifiedItemClick("|Hitem:13404::|h[x]|h"); SIM.mod=false')
for i in ('252483','12927','278615','18204','18348','7717','14551','279839','16903','17076','275971','19024','16309','11815','13965','22315'): cmd('add '+i)
ok(L.eval('(function() local n=0; for _ in pairs(GearCompassDB.chars["Te\\"stheld-Everlook"].list) do n=n+1 end; return n end)()')==21,'21 items added in the game (name, ID, link, Ctrl+Alt+click)')
r=ns.search('schultern der treff',5); ok(r[1].id==12927,'German name search in the game')
r=ns.search('truestrike',5); ok(r[1].id==12927,'English name search in the game')
r=ns.search('ÜBER',5); ok(True,'umlaut search runs')
L.execute('GearCompassSearch:SetText("löwenherz"); GearCompassSearch:SetText("")')
L.execute('SIM_FIRE("TRADE_SKILL_LIST_UPDATE")')
cmd('sync'); ok(L.eval('SIM.reloaded') and L.eval('GearCompassDB.chars["Te\\"stheld-Everlook"].asked'),'sync reloads the interface')
x=save(L); s=wait(lambda s:s['chars'])
ok(len(s['items'])==21 and s['chars'][0]['name']=='Te"stheld' and s['chars'][0]['level']==56,'app reads list and character')
I={i['id']:i for i in s['items']}
ok(I[13404]['state']=='owned','worn item counts as owned')
g=I[15063]; w=next(w for w in g['ways'] if w['t']=='craft')
m={x['id']:(x['have'],x['need']) for x in w['mats']}
ok(m[8170]==(22,30) and m[15417]==(9,8) and w['learned']=='no','materials from bags and bank, recipe not known')
ok(any(v['t']=='vendor' for v in w['pats'][0]['ways']),'pattern has a vendor')
lh=I[12640]['ways'][0]; print('     Lionheart best:',lh['t'],lh.get('order'))
q=I[18348]; print('     QuelSerrar',q['state'],q['ways'][0].get('block'))
rep=[r for w in I[275971]['ways'] for r in w['reqs'] if r['k']=='rep']; ok(rep and rep[0]['s']=='miss' and rep[0]['repq'],'reputation gap with quests')
key='Te"stheld-Everlook'
ok(get('state')['local']==1 and post('op',{'char':key,'op':'import'}).get('ok') and get('state')['local']==0 and get('state')['lists']==['Mats'],'what was saved without the game moves to the character')
ok(post('op',{'char':key,'op':'remove','items':[14256]}).get('ok') and post('op',{'char':key,'op':'dellist','list':'Mats'}).get('ok'),'and can be removed'); OPS=len(json.load(open(f'{T}/cfg/config.json'))['ops'])
ok(post('op',{'char':key,'items':[7717],'op':'remove'}).get('ok') and post('op',{'char':key,'items':[13952,12780],'op':'add'}).get('ok'),'edit list in the app')
s=get('state'); ok(s['pending']==3+OPS and len(s['items'])==22,'app shows changes right away')
L2,ns2=client(x)
have=lambda i:L2.eval(f'GearCompassDB.chars["Te\\"stheld-Everlook"].list[{i}]~=nil')
ok(not have(7717) and have(13952) and have(12780),'the game takes over changes from the app')
L2.execute('SlashCmdList.GEARCOMPASS("")')
L2.execute('SIM.zone="BWL"; SIM.map=3052; SIM_FIRE("ZONE_CHANGED_NEW_AREA"); SIM_RUNTIMERS(); SIM_TIP(GameTooltip,{id=278948}); SIM_TIP(GameTooltip,{id="SECRET"})')
print('     '+'\n     '.join(list(L2.eval('SIM_LOG').values())[-6:]))
save(L2); s=wait(lambda s:s['pending']==0); ok(s['pending']==0 and len(s['items'])==22,'pending changes are cleared, nothing is lost')
L3,_=client(open(sv).read()); ok(L3.eval('GearCompassDB.lastOp')>1e12 and len(get('state')['items'])==22,'changes are not applied twice')
cur=open(sv,encoding='utf-8').read(); open(sv,'w').write(x[:300]); time.sleep(1.6); s=get('state'); ok(len(s['items'])==22 and s['svErr'],'a half-written file does not lose the list')
seen=set()
for i in range(8): # the game empties the file, then fills it
    for part in ('',cur[:400*i+1],cur):
        open(sv,'w',encoding='utf-8').write(part)
        for _ in range(5): seen.add(len(get('state')['items'])); time.sleep(.05)
    os.remove(sv); time.sleep(.25); seen.add(len(get('state')['items']))
ok(seen=={22},f'and neither does an empty or missing one, at no moment: {seen}'); s=wait(lambda s:not s['svErr'])
save(L2); time.sleep(1.3)
for l in open(f'{ad}/AppData.lua',encoding='utf-8'):
    if 'de =' in l: print('    ',l.strip()[:230])

# ---- several lists, amounts, materials
def op(**k): return post('op',{'char':key,**k})
ok(op(op='newlist',list='  Pre  Raid ').get('ok') and op(op='newlist',list='pre raid').get('error')=='listname' and op(op='newlist',list='a|b').get('error')=='listname','new list, names are checked')
ok(op(op='add',items=[14256],list='Pre Raid',n=20).get('ok') and op(op='add',items=[13952],list='Pre Raid').get('ok') and op(op='add',items=[12780],list='gibt es nicht').get('ok'),'items go to lists')
s=get('state'); I={i['id']:i for i in s['items']}
ok(s['lists']==['Pre Raid'] and I[14256]['list']=='Pre Raid' and I[14256]['need']==20 and I[14256]['mat'] and I[14256]['zones'][0]['en']=='Felwood' and 'list' not in I[12780],'app shows lists, amounts and zones')
Lm,nm_=client(open(sv).read()); q="GearCompassDB.chars['Te\\\"stheld-Everlook']"
ok(list(Lm.eval(q+'.lists').values())==['Pre Raid'] and Lm.eval(q+'.list[14256].l')=='Pre Raid' and Lm.eval(q+'.list[14256].n')==20 and Lm.eval(q+'.list[12780].l') is None,'the game takes over lists')
Lm.execute('SlashCmdList.GEARCOMPASS(""); GearCompassNewList:SetText("Twink"); GearCompassNewList.scripts.OnEnterPressed(GearCompassNewList); SIM.bag[6]={14256,20}')
nm_.add(2589,None,'Twink'); nm_.snapshot(True)
ok(nm_.search('Teufelsstoff',5)[1].id==14256,'materials can be found in the game')
save(Lm); s=wait(lambda s:s['pending']==0); I={i['id']:i for i in s['items']}
ok(s['lists']==['Pre Raid','Twink'] and I[2589]['list']=='Twink' and I[14256]['state']=='owned','the app takes over lists from the game')
ok(op(op='rename',list='Pre Raid',to='PRE raid').get('ok') and op(op='rename',list='PRE raid',to='twink').get('error')=='listname' and op(op='rename',list='PRE raid',to='Pre Raid').get('ok'),'only the spelling of a name can change')
ok(op(op='rename',list='Pre Raid',to='BiS').get('ok') and op(op='dellist',list='Twink').get('ok') and op(op='remove',items=[2589,14256]).get('ok'),'rename and delete')
s=get('state'); I={i['id']:i for i in s['items']}; ok(s['lists']==['BiS'] and I[13952]['list']=='BiS','items follow the new name')
Lm,_=client(open(sv).read()); ok(list(Lm.eval(q+'.lists').values())==['BiS'] and Lm.eval(q+'.list[13952].l')=='BiS' and Lm.eval(q+'.list[2589]') is None,'the game follows'); save(Lm); s=wait(lambda s:s['pending']==0); ok(s['pending']==0,'all changes confirmed')
L2=Lm

# ---- all materials of a recipe at once
w=next(w for w in get('item?id=252561&char='+urllib.parse.quote(key))['ways'] if w['t']=='craft'); need={}
for m in w['mats']: need[m['id']]=need.get(m['id'],0)+m['need']
lst=lambda s:{i['id']:(i.get('need',0),i.get('list','')) for i in s['items']}
before=lst(get('state')); ok(not set(need)&set(before) and op(op='newlist',list='Mats').get('ok') and op(op='mats',spell=w['id'],list='Mats').get('ok'),'materials of a recipe go to a list')
s=get('state'); ok(s['mats']==[w['id']] and all(lst(s)[i]==(n,'Mats') for i,n in need.items()),'with their amounts')
ok(op(op='mats',spell=w['id'],list='').get('ok') and lst(get('state'))==lst(s),'a second click adds nothing')
w2=next(x for i in (15059,15138,18510,12640,18504,15062) for x in get(f'item?id={i}&char='+urllib.parse.quote(key))['ways'] if x['t']=='craft' and {m['id'] for m in x['mats']}&set(need)); n2={m['id']:m['need'] for m in w2['mats']}; both=set(n2)&set(need)
ok(op(op='mats',spell=w2['id'],list='').get('ok') and all(lst(get('state'))[i]==(need[i]+n2[i],'Mats') for i in both),'two recipes add up: %d shared'%len(both))
ok(op(op='remove',items=[min(need)]).get('ok') and w['id'] not in get('state')['mats'] and op(op='mats',spell=w['id'],list='Mats').get('ok') and w['id'] in get('state')['mats'] and all(lst(get('state'))[i][0]==need[i]+n2[i] for i in both if i!=min(need)),'only what was taken off comes back')
Lm,nm_=client(open(sv).read()); ok(all(Lm.eval(q+f'.list[{i}].n')==(need.get(i,0)+n2.get(i,0) if i!=min(need) else need[i]) for i in need),'the game gets the amounts')
# ---- list and amount in the game
Lm.execute('SlashCmdList.GEARCOMPASS("")'); mat=max(both)
rows=lambda:[k for f in Lm.globals().GearCompassFrame.kids.values() if f.kind=='ScrollFrame' for c in f.kids.values() for k in c.kids.values() if k.shown and k.id]
r=next(k for k in rows() if k.id==mat); r.scripts.OnClick(r); E=Lm.globals().GearCompassEdit; A=Lm.globals().GearCompassAmount
ok(E.shown and A.text==str(need[mat]+n2[mat]),'a click on a row opens list and amount')
A.text='7'; A.scripts.OnEnterPressed(A); ok(not E.shown and Lm.eval(q+f'.list[{mat}].n')==7,'amount typed in the game')
r=next(k for k in rows() if k.id==mat); r.scripts.OnClick(r); A.text='99'; A.scripts.OnEscapePressed(A); ok(not E.shown and Lm.eval(q+f'.list[{mat}].n')==7,'Escape keeps the old amount')
r.scripts.OnClick(r); b=[b for b in E.rows.values() if b.name.text=='BiS'][0]; b.scripts.OnClick(b); ok(Lm.eval(q+f'.list[{mat}].l')=='BiS' and not E.shown,'moved to another list in the game')
nm_.move(mat,'gibt es nicht'); nm_.amount(mat,-3); ok(Lm.eval(q+f'.list[{mat}].l')=='BiS' and Lm.eval(q+f'.list[{mat}].n') is None,'odd values do no harm'); nm_.amount(mat,7)
save(Lm); s=wait(lambda s:s['pending']==0); ok(lst(s)[mat]==(7,'BiS'),'the app shows both')
ok(op(op='unmats',spell=w2['id']).get('ok') and op(op='unmats',spell=w['id']).get('ok') and op(op='remove',items=[i for i in set(need)|set(n2) if i in lst(get('state'))]).get('ok') and op(op='dellist',list='Mats').get('ok') and lst(get('state'))==before and get('state')['mats']==[],'and all of it can be taken back')
Lm,_=client(open(sv).read()); save(Lm); s=wait(lambda s:s['pending']==0)

# ---- upgrades: the addon and the app work them out separately and must agree
key_q=urllib.parse.quote(key)
save(L2); time.sleep(1.4)
ch=get('character?char='+key_q); ok(not get('state')['restart'],'restart hint goes away once the new addon has reported');s=get('state'); ok(ch['gear'] and [(l['key'],l['spec'],l['on']) for l in s['los']]==[('','enhancement',True)] and s['lo']=='','app has gear and a specialization')
print('     better owned:',[(x['slot'],x['better']['name']['en'],x['better']['bank'],x['better']['v']) for x in ch['slots'] if x.get('better')])
ok(post('settings',{'char':key,'specs':['','restoration']}).get('ok'),'second specialization')
time.sleep(.3); L4,ns4=client(open(sv).read()); ok([l['key'] for l in get('state')['los']]==['','2'],'both can be chosen')
names=[i['key'] for i in get('instances?char='+key_q)['list']]; ok(len(names)==38,'38 instances')
def agree(L,ns,what):
    num=0; bad=[]; los=get('state?char='+key_q)['los']
    ok([(l['key'],l['on'],l['spec']) for l in los]==[(l.key,bool(l.on),l.spec.id) for l in ns.loadouts().values()],what+': the same choice in app and game: '+str([(l['key'],l['spec']) for l in los]))
    for l in los:
        ns.me.lo=l['key'] or None; ns.changed(); lq=urllib.parse.quote(l['key'])
        ok(get(f'state?char={key_q}&lo={lq}')['lo']==(l['key']),'chosen: '+repr(l['key']))
        for i in get(f'instances?char={key_q}&lo={lq}')['list']:
            v=get(f"instance?key={urllib.parse.quote(i['key'])}&char={key_q}&lo={lq}"); go={}
            for it in [x for b in v['bosses'] for x in b['items']]+[x for q in v['quests'] for x in q['items']]:
                g=it.get('gain'); go[it['id']]=(g['v'],g.get('over',0),g.get('beaten',0)) if g else None
            inst=[x for x in ns.instances().values() if x.en==i['key']]
            rows,total,top=ns.lootRows(L.table(*inst))
            lua={r.id:((r.gain,r.over or 0,r.beaten or 0) if r.gain else None) for r in rows.values() if not r.head}
            num+=len(go)
            if go!=lua or total!=v['total'] or i['ups']!=v['total']: bad.append((l['key'],i['key'],total,v['total'],i['ups'],[(k,go.get(k),lua.get(k)) for k in set(go)|set(lua) if go.get(k)!=lua.get(k)][:4]))
    ns.me.lo=None; print('     compared',num,'items')
    for b in bad[:6]: print('     DIFF',b)
    ok(not bad and num>150,what+': app and addon agree on every item')
agree(L4,ns4,'two specializations')
# ---- saved gear sets: worn, another one with a slot left alone and a piece that is gone, one with a name that says nothing
SETS="""SIM.sets={{name="Heal",icon=136052,items={[1]=13404,[5]=8126,[7]=9291,[8]=2244,[11]=12590,[13]=11815,[15]=12552,[16]=943,[6]=1},skip={[8]=true}},
 {name='enhance "PvE"',icon=136055,on=true,items=SIM.equip},{name="Ding",icon=99999999,items={[1]=13404,[16]=2244,[17]=18380,[11]=19325},spec=1}}"""
def withsets():
    L,ns=client(open(sv).read()); L.execute(SETS); L.execute('SIM_FIRE("EQUIPMENT_SETS_CHANGED"); SIM_RUNTIMERS()'); return L,ns
L5,ns5=withsets(); ok(ns5.gearChanged() and len(list(ns5.loadouts().values()))==4,'the game notices new sets before the app knows them'); ns5.sync(); save(L5); s=wait(lambda s:len(s['los'])>3)
print('     ',[(l['name']['de'],l['spec'],l['on'],l['auto'],l.get('gone')) for l in s['los']])
ok([(l['key'],l['spec'],l['on'],l.get('gone',0)) for l in s['los']]==[('=Heal','restoration',False,0),('=enhance "PvE"','enhancement',True,0),('=Ding','elemental',False,1)] and s['lo']=='=enhance "PvE"','sets with the right specialization; what is worn is chosen')
ch=get('character?char='+key_q+'&lo='+urllib.parse.quote('=Heal')); S_={x['slot']:x.get('id') for x in ch['slots']}
ok(S_[11]==12590 and S_[6] is None and S_[8]==12555 and ch['unit']=='heal','the set is shown, with the worn boots in the slot it leaves alone')
ok(ch['ups'] and len({x['at'] for x in ch['ups']})==len(ch['ups']) and all(x['way'] for x in ch['ups']),'best upgrade for each slot: '+str(len(ch['ups'])))
one=get('character?slot=11&char='+key_q)['ups']; ok(len(one)>3 and all(x['slot']==11 for x in one) and one==sorted(one,key=lambda x:-x['gain']['v']),'all upgrades for one slot')
L5,ns5=client(open(sv).read()); L5.execute(SETS); L5.execute('SIM_FIRE("EQUIPMENT_SETS_CHANGED"); SIM_RUNTIMERS()'); ok(not ns5.gearChanged(),'after the sync the game knows that the app is up to date')
agree(L5,ns5,'gear sets')
ok(post('settings',{'char':key,'set':'Ding','spec':'enhancement'}).get('ok') and [l['spec'] for l in get('state')['los']]==['restoration','enhancement','enhancement'] and post('settings',{'char':key,'set':'Ding','spec':''}).get('ok') and get('state')['los'][2]['spec']=='elemental','specialization of a set can be changed')
L5.execute('SIM.equip[1]=nil; SIM_FIRE("PLAYER_EQUIPMENT_CHANGED"); SIM_RUNTIMERS()'); ok(ns5.gearChanged(),'the game notices when something is taken off')
if not SERVE: L5.execute('SIM.equip[1]=13404; SIM.sets=nil; SIM_FIRE("EQUIPMENT_SETS_CHANGED"); SIM_RUNTIMERS()'); save(L5); time.sleep(.8); ok(len(get('state')['los'])==2,'deleted sets are gone')
L4.execute('SIM.zone="x"; SIM.map=329; SIM.level=60; SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS(); SIM_RUNTIMERS()')
ok(L4.eval('SIM.logging')==True and L4.eval('SIM.logcalls')<=6,'combat log is started again until the game accepts it')
L4.execute('SlashCmdList.GEARCOMPASS("")'); L4.execute('SIM.zone=nil; SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS(); SIM_RUNTIMERS()')
ok(L4.eval('SIM.logging')==False,'combat log stops on leaving')
# ---- the app follows the combat log
os.makedirs(fl+'/Logs',exist_ok=True); lg=fl+'/Logs/WoWCombatLog-122826_050000.txt'
open(lg,'w').write('12/28/2026 05:00:00.000  COMBAT_LOG_VERSION,22\n'); time.sleep(2.5); ok(get('state')['here']=='','no place yet')
open(lg,'a').write('12/28/2026 05:01:00.000  SPELL_DAMAGE,Player-1-2,"x",0x511,0x0,Creature-0-4442-329-12345-11032-00001,"Malor",0x10a48\n'); 
for _ in range(20):
    time.sleep(.3)
    if get('state')['here']: break
ok(get('state')['here']=='Stratholme (Main Gate)','app recognises the wing from the creatures: '+get('state')['here'])
open(lg,'a').write('12/28/2026 05:02:00.000  ZONE_CHANGE,1,"Kalimdor",0\n'); time.sleep(2.5); ok(get('state')['here']=='','app notices leaving')
if SERVE: open(lg,'a').write('12/28/2026 05:03:00.000  ZONE_CHANGE,229,"Blackrock Spire",1\n'); time.sleep(2.5)

qk=get('quick?char='+key_q); print('     quick:',len(qk['items']),[(x['name']['de'],x['t'],x['src']['de'],x['left'],x['effort'],x['gain']['v']) for x in qk['items'][:4]])
ok(len(qk['items'])>20 and all(x['left']<=4 and x.get('price',0)<=qk['money'] and 'beaten' not in x for x in qk['items']),'quick upgrades keep to the rules')
ok({x['t'] for x in qk['items']}<={'quest','vendor','craft'},'no dungeon bosses and no auction house among them')
for ph in (0,1):
    n=0
    for c in get('bis?char='+key_q)['all']:
        for b in c['builds']:
            z=get(f"bis?class={c['class']}&build={b['id']}&phase={ph}&char={key_q}"); n+=1
            if z['sources']<2 or len(z['slots'])<13 or any(i['best']>z['sources'] or i['named']>z['sources'] for s in z['slots'] for i in s['items']): ok(False,f"bis {c['class']} {b['id']} {ph}: {z['sources']} {len(z['slots'])}")
    print('ok   best in slot for',n,'specializations in phase',ph)
z=get('bis?phase=0&char='+key_q); print('     bis:',[(s['slot'],s['items'][0]['name']['de'],s['items'][0]['best'],s['items'][0]['state']) for s in z['slots'][:6]])
print('ALL OK')
if SERVE: p.wait()
else: p.kill()
