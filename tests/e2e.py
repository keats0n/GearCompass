import urllib.parse, sys, os, json, time, subprocess, shutil, urllib.request, urllib.error, tempfile
from lupa import lua51
HERE=os.path.dirname(os.path.abspath(__file__)); BIN=sys.argv[1]; SERVE='--serve' in sys.argv
T='/tmp/gctest'; shutil.rmtree(T,ignore_errors=True)
wow=f'{T}/World of Warcraft'; fl=f'{wow}/_forever_'; os.makedirs(f'{fl}/Interface/AddOns'); os.makedirs(f'{wow}/_retail_')
svp=f'{fl}/WTF/Account/123#1/SavedVariables'; os.makedirs(svp); sv=f'{svp}/GearCompass.lua'
ad=f'{fl}/Interface/AddOns/GearCompass'; PORT='47999'
STRIP=f'{T}/strip.raw'
p=subprocess.Popen([BIN,'-no-window','-offline','-dir',f'{T}/cfg','-port',PORT,'-strip',STRIP])
U=f'http://127.0.0.1:{PORT}/api/'
def listen(): # like an open window: without one the app closes itself after a while
    while True:
        try:
            for _ in urllib.request.urlopen(U+'events'): pass
        except OSError: time.sleep(.5)
import threading; threading.Thread(target=listen,daemon=True).start()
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
ok(post('install',{}).get('ok') and sorted(os.listdir(ad))==['Alert.lua','AppData.lua','Core.lua','Data.lua','GearCompass.toc','ItemIndex.lua','Live.lua','Look.lua','Runs.lua','Talents.lua','UI.lua','Upgrades.lua','media'],'installs the addon')
try: post('op',{'char':'x','items':[1],'op':'add'},{}); ok(False,'csrf')
except urllib.error.HTTPError as e: ok(e.code==403,'refuses requests from other web pages')
try: urllib.request.urlopen(urllib.request.Request(U+'state',headers={'Host':'evil.example'})); ok(False,'host')
except urllib.error.HTTPError as e: ok(e.code==403,'refuses foreign host names')

SIM='''SIM={version="'''+open(HERE+'/../version.txt').read().strip()+'''",now=%d,level=56,mod=false,equip={[1]=13404,[5]=8126,[7]=9291,[8]=12555,[16]=943,[11]=13098,[12]=9533,[15]=12552,[13]=11815},suffix={[8126]={ITEM_MOD_AGILITY_SHORT=20,ITEM_MOD_STAMINA_SHORT=19,plain=3,name="Myrmidon's Breastplate of the Monkey"}},
 talents={[104773]=1,[104757]=5},spells={},done={4903,4941,4974},log={6566},skills={[165]=285,[185]=300,[129]=300},rep={[529]=5200,[2819]=0,[270]=0},
 bag={[1]={8170,22},[2]={14341,1},[3]={7146,1},[4]={12927,1},[5]={18380,1}},bank={[15417]=9,[12590]=1,[13098]=0,[2244]=1}}'''%int(time.time())
def client(saved,who=''):
    L=lua51.LuaRuntime(unpack_returned_tuples=True,encoding='utf-8')
    L.execute(SIM+who); L.execute(open(f'{HERE}/wowsim.lua').read())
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
    num=0; bad=[]; chances=[]; los=get('state?char='+key_q)['los']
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
            p,avg=ns.chance(inst[0],rows)
            if abs(p-v['chance'])>.006 or abs(avg-v['avg'])>.006 or (i['chance'],i['avg'])!=(v['chance'],v['avg']): bad.append((l['key'],i['key'],'chance',p,avg,v['chance'],v['avg']))
            chances.append(v['avg'])
            if go!=lua or total!=v['total'] or i['ups']!=v['total']: bad.append((l['key'],i['key'],total,v['total'],i['ups'],[(k,go.get(k),lua.get(k)) for k in set(go)|set(lua) if go.get(k)!=lua.get(k)][:4]))
    ns.me.lo=None; print('     compared',num,'items')
    for b in bad[:6]: print('     DIFF',b)
    ok(not bad and num>150,what+': app and addon agree on every item')
    ok(len([x for x in chances if x>0])>9,what+': and on the chance per run: '+str(len([x for x in chances if x>0]))+' of '+str(len(chances)))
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
def stamp(d=0): t=time.localtime(time.time()+d); z=-time.timezone/3600+t.tm_isdst; return time.strftime('%-m/%-d/%Y %H:%M:%S.500',t)+('%+g'%z)
def logs(*l,d=0): open(lg,'a').write(''.join(stamp(d)+'  '+x+'\n' for x in l))
def until(f,n=40):
    for _ in range(n):
        v=get('live')
        if f(v): return v
        time.sleep(.1)
    return v
open(lg,'w').write(stamp()+'  COMBAT_LOG_VERSION,22,ADVANCED_LOG_ENABLED,1,BUILD_VERSION,1.60.1,PROJECT_ID,18\n'); time.sleep(1.3); ok(get('state')['here']=='','no place yet')
logs('SPELL_DAMAGE,Player-1-2,"x",0x511,0x0,Creature-0-4442-329-12345-11032-00001,"Malor",0x10a48,0x0,1,"y",0x1')
v=until(lambda v:v['inst']); ok(get('state')['here']=='Stratholme (Main Gate)','app recognises the wing from the creatures: '+v['inst'])
logs('ZONE_CHANGE,1,"Kalimdor",0'); until(lambda v:not v['inst']); ok(get('state')['here']=='','app notices leaving')
# walking through Upper Blackrock Spire: x is north, y is west
import gzip; plan=json.load(gzip.open(HERE+'/../data/guide.json.gz'))['inst']['Upper Blackrock Spire']; pl=get('floorplan?key=Upper%20Blackrock%20Spire'); ok(len(pl['floors'])==3 and any(z['look'] and z['name']['en']=='The Beast' for z in pl['stops']),'plan of a dungeon for the map'); top=next(f for f in plan['floors'] if f['n']=='Blackrock Stadium'); beast=next(z for z in plan['stops'] if z['n']=='The Beast'); w=top['w']
def world(u,v): return w[2]-v*(w[2]-w[0]), w[3]-u*(w[3]-w[1])
def adv(me,u,v,face=1.5): x,y=world(u,v); return f'{me},0000000000000000,4000,4000,100,200,1000,0,0,0,0,3000,3000,0,{x:.2f},{y:.2f},0,{face},60'
logs('ZONE_CHANGE,229,"Blackrock Spire",1','ENCOUNTER_START,3062,"Pyroguard Emberseer",1,10,229','ENCOUNTER_END,3062,"Pyroguard Emberseer",1,10,1,90000')
v=until(lambda v:3062 in v['down']); ok(v['inst']=='Upper Blackrock Spire' and v['down']==[3062] and v['fight']==0 and v['next']==[3063],'a kill in the log: '+str(v['down'])+', next '+str(v['next']))
way=next(p for p in plan['paths'] if p['f']==top['id'])['p']
logs(*['SPELL_CAST_SUCCESS,Player-1-2,"x, y",0x511,0x0,0000000000000000,nil,0x80000000,0x80000000,331,"Healing Wave",0x8,'+adv('Player-1-2',way[i],way[i+1]) for i in range(0,40,2)],'SWING_DAMAGE,Player-1-9,"z",0x512,0x0,Creature-0-1-229-1-10430-0,"The Beast",0x10a48,0x0,'+adv('Player-1-9',beast['x'],beast['y'])+',5,5,-1,1,0,0,0,nil,nil,nil')
v=until(lambda v:v.get('group')); q=v['pos']; ok(q['f']==top['id'] and q['exact'] and abs(q['x']-way[38])<.002 and abs(q['y']-way[39])<.002 and len(v['trail'][str(top['id'])])>8 and abs(v['group'][0]['x']-beast['x'])<.002 and v['face']==1.5,'places of the log land on the map, the way is remembered, the group too')
# ---- the strip: the app reads what the addon draws
ok(get('live')['on'] and 'live = "dungeon"' in open(f'{ad}/AppData.lua').read() and 'big = false' in open(f'{ad}/AppData.lua').read(),'the live link is on from the start')
# ---- gear with a random ending, and a window that survives an error
L7,ns7=client(open(sv).read()); x=ns7.me.extra[8126]; ok(x and x.agi==20 and x.sta==19 and x.n=="Myrmidon's Breastplate of the Monkey",'random endings: only what the ending adds, and the full name')
sl=next(z for z in get('character?char='+key_q)['slots'] if z['slot']==5); ok('Monkey' in sl['name']['en'],'the app shows the full name: '+sl['name']['en'])
L7.execute('SlashCmdList.GEARCOMPASS("")'); W7=L7.globals().GearCompassFrame; tabs=lambda:[b for b in W7.kids.values() if b.kind=='Button' and b.shown and b.label and b.label.text]
L7.execute('MOANED=0; function geterrorhandler() return function() MOANED=MOANED+1 end end'); keep=ns7.lootRows; ns7.lootRows=L7.eval('function() error("made to fail") end'); ns7.openDungeon()
ok(len(tabs())>=3 and any('made to fail' in str(k.text) for k in W7.kids.values() if k.kind=='FontString') and L7.eval('MOANED')==1,'if the list fails, tabs and buttons stay, and the message says why')
ns7.lootRows=keep; ns7.refresh(); ok(not any('made to fail' in str(k.text) for k in W7.kids.values() if k.kind=='FontString'),'and all is well once it works again')
L6,ns6=client(open(sv).read()); ok(L6.eval('(SIM_RUNTIMERS() or true)') and ns6.isLive(),'whoever logs in shows it for a moment'); L6.execute('for i=1,170 do SIM_RUNTIMERS() end'); ok(L6.globals().GearCompassStrip and not ns6.isLive(),'outside of dungeons there is no strip'); L6.execute('SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_FIRE("LOADING_SCREEN_DISABLED"); SIM_RUNTIMERS()'); L6.execute('SIM_FIRE("LOADING_SCREEN_DISABLED"); for i=1,170 do SIM_RUNTIMERS() end'); L6.execute('SIM_FIRE("LOADING_SCREEN_DISABLED"); SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS()'); ok(not ns6.isLive(),'nor after other loading screens')
def frame(L=None):
    st=(L or L6).globals().GearCompassStrip; W6,H6,b=772,28,bytearray(b'\x60'*(772*28)); k=list(st.kids.values()); ok(len(k)==384,'strip has all squares') if len(k)!=384 else None
    for i,c in enumerate(k):
        g=int(c.set['SetColorTexture'][3]*255+.5); X,Y,n=int(c.points[1][2]),int(-c.points[1][3]),int(c.set['SetSize'][1])
        for y in range(n): o=(Y+y)*W6+X; b[o:o+n]=bytes([g])*n
    open(STRIP+'.t','wb').write(b); os.replace(STRIP+'.t',STRIP)
X=get('state?char='+key_q); ok({l['spec'] for l in X['los']}|{o['key'][1:] for o in X['others']}=={'elemental','enhancement','restoration'},'upgrades can be shown for every specialization of the class: '+str([l['key'] for l in X['los']]+[o['key'] for o in X['others']]))
if not SERVE:
    ok([get('instance?all=1&key=Scholomance&char='+key_q+'&lo='+k)['unit'] for k in ('','2','@elemental','@none')]==['ap','heal','sp','ap'],'and each rates in its own way')
    X=get('state?char='+key_q+'&lo=@elemental'); ok(X['lo']=='@elemental' and X['others']==[] and X['los'][-1]['spn']['de']=='Elementar','the chosen one is among the others then')
dots=lambda L:[(c.points[1][2],-c.points[1][3],c.set['SetSize'][1],tuple(c.set['SetColorTexture'].values())[:2]) for c in L.globals().GearCompassStrip.kids.values()]
ok(dots(L6)==[(i,0,1,(0,0)) for i in range(384)],'the strip is a line of dark blue dots, one pixel high')
post('settings',{'big':True}); L8,ns8=client(open(sv).read()); ok(dots(L8)[383][:3]==(95*3,3*3,3),'and larger where that can not be read'); post('settings',{'big':False}); ok('big = false' in open(f'{ad}/AppData.lua').read(),'which can be taken back')
def play(n=1):
    for _ in range(n): L6.execute('SIM_RUNTIMERS()'); frame(); time.sleep(.09)
def show(f,n=120):
    for _ in range(n):
        play(); v=get('live')
        if f(v): return v
    return v
L6.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM.room="Rookery"; SIM.level=60; SIM.face=3; SIM_FIRE("PLAYER_ENTERING_WORLD")')
v=show(lambda v:v['strip'] and v['inst']); ok(v['strip'] and v['game'] and v['inst']=='Upper Blackrock Spire','the app reads the strip: '+str(v.get('room')))
L6.execute('SIM.room="Schwarzfelsstadion"'); room=next(r for r in plan['rooms'] if r['n']=='Blackrock Stadium'); L6.execute('SIM.room="%s"'%room['de']); v=show(lambda v:v.get('room')); ok(v.get('room',{}).get('en')=='Blackrock Stadium' and v['pos']['f']==top['id'],'the room is known at once, in German too: '+str(v.get('room')))
L6.execute('SIM_FIRE("ENCOUNTER_START",3068,"The Beast",1,10)'); v=show(lambda v:v['fight']); ok(v['fight']==3068 and abs(v['pos']['x']-beast['x'])<.3,'a pull shows at once')
L6.execute('SIM_FIRE("ENCOUNTER_END",3068,"The Beast",1,10,1)'); v=show(lambda v:3068 in v['down']); ok(v['fight']==0 and 3068 in v['down'] and 3062 in v['down'],'and so does the kill: '+str(v['down']))
L6.execute('SIM.log={6566,4862}; SIM.prog={[4862]={{text="Spire Spider Egg: 3/15",numFulfilled=3,numRequired=15}}}'); play(60); q=get('quest?id=4862&char='+key_q); ok(q['s']=='log' and q['prog'][0]['have']==3 and q['prog'][0]['need']==15,'a new quest shows as accepted, with its progress')
L6.execute('SIM.log={6566}; SIM.done[#SIM.done+1]=4862; SIM_FIRE("QUEST_TURNED_IN",4862)'); play(60); ok(get('quest?id=4862&char='+key_q)['s']=='done','and as done once it is handed in')
# the quest book: what the game told is what the lists say
ql=lambda x:get('quests?max=9999&'+x+'&char='+key_q); st={r['id']:r['s'] for r in ql('all=1')['rows']}
ok(len(st)==ql('')['all']>5000,'every quest is in the book')
ok([r['id'] for r in ql('s=log')['rows']]==[6566] and st[6566]=='log' and st[4862]=='done','log and done as in the game')
z=ql('reg=z17'); ok(z['cur']['name']['en']=='The Barrens' and z['pins'] and all(r['s']!='off' for r in z['rows']) and z['off']>0,'a zone with its map, and nothing for the other side in it')
ok({r['s'] for r in ql('reg=z17&all=1')['rows']}>{'off'},'unless asked for')
ok(ql('q='+urllib.parse.quote("Linken's Sword"))['rows'][0]['id']==3914 and ql('q=3914')['total']==1,'found by name and by number')
w=get('who?key=n4949&char='+key_q); ok(w['name']['en']=='Thrall' and w['zones'][0]['name']['en']=='Orgrimmar' and any('start' in r['role'] for r in w['quests']),'the page of Thrall: place and quests')
ok(get('who?key=n0').get('error') and get('who?key=x').get('error') and get('who?key=').get('error') and get('wowhead?kind=x&id=1')=={},'nonsense gets an answer too')
ok([r['id'] for r in get('item?id=11116&char='+key_q)['quests']]==[3884],'an item knows its quest')
ok(any(x['id']==3914 for x in get('search?q=linken&char='+key_q)['quests']),'the search at the side finds quests as well')
L6.execute('SIM.equip[1]=22315; SIM_FIRE("PLAYER_EQUIPMENT_CHANGED")'); play(45); ch=get('character?char='+key_q); ok(next(z for z in ch['slots'] if z['slot']==1).get('id')==22315,'changed gear arrives without a reload')
ns6.add(12968,True); play(45); s=get('state'); ok(any(i['id']==12968 for i in s['items']),'so does what is put on the list')
L6.execute('SIM.rolls={[7]=12968}; GroupLootFrame1.shown=true; GroupLootFrame1.rollID=7; SIM_FIRE("START_LOOT_ROLL",7,60000)'); play(6); al=[k for k in L6.globals().UIParent.kids.values() if k.kind=='Button' and k.shown and k.star]
ok(len(al)==1 and al[0].id==12968 and al[0].points[1][2].nr==L6.globals().GroupLootFrame1.nr and L6.eval('SIM.sound'),'an item from the list is rolled for: banner next to the window'); ok(get('live')['loot']==[12968],'and the app shows it')
L6.execute('SIM_FIRE("CANCEL_LOOT_ROLL",7)'); ok(not al[0].shown,'banner goes with the window'); L6.execute('SIM.bag[7]={12968,1}; SIM_FIRE("BAG_UPDATE_DELAYED")'); play(45)
i=next(i for i in get('state')['items'] if i['id']==12968); ok(i['state']=='owned' and i.get('got'),'won: it is ticked off in the app as well')
L6.execute('SIM.bag[7]=nil; SIM_FIRE("BAG_UPDATE_DELAYED"); SIM_RUNTIMERS()'); ok(ns6.done(12968),'and stays so when it is gone from the bags'); save(L6); time.sleep(.6); i=next(i for i in get('state')['items'] if i['id']==12968); ok(i['state']=='owned','also after a reload')
L6.execute('SIM.lootw={13404,12966}; LootFrame.shown=true; SIM_FIRE("LOOT_OPENED")'); ns6.add(12966,True); L6.execute('SIM_FIRE("LOOT_OPENED")'); ok(sum(1 for k in L6.globals().UIParent.kids.values() if k.kind=='Button' and k.shown and k.star)==1,'loot window: only what is on the list'); L6.execute('SIM_FIRE("LOOT_CLOSED")')
# ---- out, in again, dead, reset: the strip and the map follow the dungeon
here=lambda:get('state')['here']
def hold(f,n=60):
    for _ in range(n):
        play()
        if f(): return True
    return False
v=get('live'); kills=v['down']; ok(ns6.isLive() and 3068 in kills,'inside the strip is there')
L6.execute('SIM.dead=true; SIM.zone=nil; SIM.map=0; SIM_FIRE("PLAYER_ENTERING_WORLD")'); play(70); v=get('live'); ok(ns6.isLive() and v['strip'] and v['inst']=='Upper Blackrock Spire' and v['down']==kills,'on the way back to the body the map stays, with what is done')
L6.execute('SIM.dead=false; SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); play(10); ok(get('live')['down']==kills,'alive again: the run goes on')
L6.execute('SIM.target="Creature-0-4442-229-500-9816-0000"; SIM_FIRE("PLAYER_TARGET_CHANGED")'); play(3)
L6.execute('SIM.zone=nil; SIM.map=0; SIM_FIRE("PLAYER_ENTERING_WORLD")'); ok(hold(lambda:here()==''),'leaving is noticed at once'); play(50); ok(not ns6.isLive(),'and the strip is gone')
L6.execute('SIM.equip[1]=13404; SIM_FIRE("PLAYER_EQUIPMENT_CHANGED")'); play(20)
L6.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); ok(hold(lambda:here()=='Upper Blackrock Spire'),'and so is coming in'); play(40); ok(ns6.isLive() and 3068 in get('live')['down'],'back from the vendor the bosses are still done')
hold(lambda:next(z for z in get('character?char='+key_q)['slots'] if z['slot']==1).get('id')==13404); ch=get('character?char='+key_q); ok(next(z for z in ch['slots'] if z['slot']==1).get('id')==13404,'gear changed outside arrives as well')
save(L6); L8,ns8=client(open(sv).read()); L8.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD"); for i=1,5 do SIM_RUNTIMERS() end'); ok(list(ns8.runCheck()[3].values())==[3068],'a reload does not forget them either')
L6.execute('SIM.target="Creature-0-4442-229-500-9816-0001"; SIM_FIRE("PLAYER_TARGET_CHANGED")'); play(8); ok(3068 in get('live')['down'],'same copy, same run')
L6.execute('SIM.zone=nil; SIM.map=0; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()=='')
L6.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()!=''); L6.execute('SIM.target="Creature-0-4442-229-777-9816-0001"; SIM_FIRE("PLAYER_TARGET_CHANGED")'); play(8); ok(get('live')['down']==[],'another copy of the dungeon starts from nothing')
L6.execute('SIM_FIRE("ENCOUNTER_END",3068,"The Beast",1,10,1)'); play(30); ok(get('live')['down']==[3068],'a kill in the new run')
L6.execute('SIM.zone=nil; SIM.map=0; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()==''); L6.execute('SIM_FIRE("CHAT_MSG_SYSTEM","Stratholme has been reset.")'); ok(ns6.me.run is not None,'another dungeon was reset'); L6.execute('SIM_FIRE("CHAT_MSG_SYSTEM","Blackrock Spire has been reset.")'); ok(ns6.me.run is None,'this one was reset: nothing is kept')
L6.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()!=''); play(6); ok(get('live')['down']==[],'and the app starts anew'); L6.execute('SIM.zone=nil; SIM.map=0; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()==''); play(50)
# ---- between the chunks of the log the place stays what it is; only the circle around it grows, whichever way the player runs
L6.execute('SIM.room=""; SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()!=''); play(8); a0=get('live'); play(10); a1=get('live'); ok(a1['pos']['x']==a0['pos']['x'] and a1['moved']==0 and 'face' not in a1,'standing still: the place stays, and no arrow without a direction')
L6.execute('SIM.speed=7'); play(45); L6.execute('SIM.speed=0'); play(3); a2=get('live')
ok((a2['pos']['x'],a2['pos']['y'])==(a1['pos']['x'],a1['pos']['y']) and 25<a2['moved']<65 and a2['reach']>a1.get('reach',0) and 'face' not in a2,'running: the place does not move by itself, the circle grows (%d yards)'%a2['moved'])
L6.execute('SIM.combat=true; SIM.speed=7'); play(20); a3=get('live'); ok(a3['moved']==a2['moved'],'running about in a fight does not count')
# the log is asked for as often as the game allows, and only the one this addon has started
n0=L6.eval('SIM.logcalls or 0'); t0=L6.eval('GetTime()'); play(300); n1=L6.eval('SIM.logcalls or 0'); t1=L6.eval('GetTime()'); ok(n1-n0>=1 and n1-n0<=(t1-t0)/10+1,'the game is told to write its log: %d times in %d seconds'%(n1-n0,t1-t0))
L6.execute('SIM.combat=false; SIM.speed=0'); play(120); n0=L6.eval('SIM.logcalls'); play(200); ok(L6.eval('SIM.logcalls')<=n0+1,'but not while nothing happens')
L6.execute('SIM.zone=nil; SIM.map=0; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()==''); play(50)
# ---- what drops and who gets it
runs=lambda k='':get('runs'+('?key='+k if k else ''))
old=len(runs()['runs']); ok(old>=2 and runs()['runs'][0]['key']=='Upper Blackrock Spire' and [b['enc'] for b in runs()['runs'][0]['bosses']]==[3068],'the runs so far are in the history, with their kills')
NAMES=json.load(gzip.open(HERE+'/../data/gear.json.gz'))['items']; LK=lambda i,n=None,c='ff0070dd':'|c%s|Hitem:%d::::::::60:::::|h[%s]|h|r'%(c,i,n or NAMES[str(i)]['n'])
L6.execute('SIM.surname="Zozag"; SIM.party={party1={"Grimtotem","Warrior"},party2={"Zulära","Priest","Mond"},party3={"Hexana","Mage"}}; SIM.target=nil')
L6.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()!=''); L6.execute('SIM.target="Creature-0-4442-229-888-9816-0001"; SIM_FIRE("PLAYER_TARGET_CHANGED")')
fire=lambda e,*a:L6.globals().SIM_FIRE(e,*a)
fire('CHAT_MSG_LOOT','Grimtotem receives loot: '+LK(12607,'Brilliant Chromatic Scale','ff1eff00')+'.'); fire('CHAT_MSG_LOOT','You receive loot: '+LK(2589,'Linen Cloth','ffffffff')+'x3.')
fire('ENCOUNTER_START',3063,'Rend',1,10); fire('ENCOUNTER_END',3063,'Rend',1,10,1)
L6.execute('SIM.names={[12590]="%s",[12939]="%s"}'%(NAMES['12590']['n'],NAMES['12939']['n'])); L6.execute('SIM.rolls={[21]=12590,[22]=12939,[23]=12939}'); [fire('START_LOOT_ROLL',r,60000) for r in (21,22,23)]
L6.execute('SIM.lootw={12590,12939,12939}; SIM_FIRE("LOOT_OPENED"); SIM_FIRE("LOOT_CLOSED"); SIM_FIRE("LOOT_OPENED"); SIM.lootw=nil')
def drop(k,item,who=None,cls=None,state=0,roll=None,me=False,passed=False):
    w='nil' if not who else '{playerName="%s",playerClass="%s",isSelf=%s,state=%d,roll=%s,isWinner=true,playerGUID="x"}'%(who,cls,str(me).lower(),state,roll or 'nil')
    L6.execute('SIM.hist[3063]=SIM.hist[3063] or {}; SIM.hist[3063][%d]={lootListKey=%d,itemHyperlink="%s",winner=%s,allPassed=%s}; SIM_FIRE("LOOT_HISTORY_UPDATE_DROP",3063,%d)'%(k,k,LK(item),w,str(passed).lower(),k))
drop(1,12590); drop(2,12939); drop(3,12939)
drop(1,12590,'Te\\"stheld','SHAMAN',0,97,me=True); drop(2,12939,'Zulära-Mond','PRIEST',3,41); drop(3,12939,passed=True)
fire('CHAT_MSG_LOOT','You receive loot: '+LK(12590)+'.'); fire('CHAT_MSG_LOOT','Zulära Mond receives loot: '+LK(12939)+'.')
fire('CHAT_MSG_LOOT','Hexana receives loot: '+LK(8126,"Myrmidon's Breastplate of the Monkey",'ff1eff00')+'.')
L6.globals().SIM_FIRE('ENCOUNTER_LOOT_RECEIVED',3063,12590,LK(12590),1,'Te"stheld Zozag','SHAMAN'); # the same person by the full name
t0=time.time()
ok(hold(lambda:(lambda r:len(r['rest'])==2 and r['bosses'] and len(r['bosses'][0]['drops'])==3 and any(x.get('roll')=='p' for x in r['bosses'][0]['drops']))(runs()['runs'][0]),150),'drops arrive while playing, after %.1f s'%(time.time()-t0)); r=runs()['runs'][0]
dr={(x['id'],x.get('who'),x.get('class'),x.get('me',False),x.get('roll')) for x in r['bosses'][0]['drops']}
ok(len(runs()['runs'])==old+1 and r['bosses'][0]['enc']==3063 and dr=={(12590,'Te"stheld',7,True,'n97'),(12939,'Zulära Mond',5,False,'g41'),(12939,None,None,False,'p')},'who got what, with the roll, each item once: '+str(dr))
ok({(x['id'],x['who'],x['class'],x['name']['en']) for x in r['rest']}=={(12607,'Grimtotem',1,r['rest'][[x['id'] for x in r['rest']].index(12607)]['name']['en']),(8126,'Hexana',8,"Myrmidon's Breastplate of the Monkey")},'other loot, with random endings; cloth is left out: '+str([(x['id'],x['who'],x['name']['en']) for x in r['rest']]))
ok({m['name']:m['class'] for m in r['group']}=={'Te"stheld':7,'Grimtotem':1,'Zulära Mond':5,'Hexana':8},'who was there: '+str([m['name'] for m in r['group']]))
# roles and talents: asked one after the other, only between fights and only of those nearby; and who rolled what
who=lambda:{m['name']:m for m in runs()['runs'][0]['group']}
L6.globals().GC_NS=ns6; L6.execute('SIM.roles={party1="TANK"}; SIM.combat=true; SIM.theirs={}; for u,c in pairs({party1=1,party2=5}) do local l={}; for _,n in ipairs(GC_NS.talents[c][c==1 and 3 or 2]) do l[n]=3 end SIM.theirs[u]=l end')
play(8); ok(not L6.eval('SIM.looked'),'nobody is looked at during a fight'); L6.execute('SIM.combat=false; InspectFrame={IsShown=function() return true end}'); play(8); ok(not L6.eval('SIM.looked'),'nor while the player looks at somebody'); L6.execute('InspectFrame=nil'); play(4)
ok(L6.eval('SIM.looked')==1,'then one at a time'); L6.execute('SIM_INSPECTED("Player-1-Someone")'); play(2); L6.execute('SIM_INSPECTED(); SIM.answer=true'); play(200); n=L6.eval('SIM.looked'); play(200); ok(n<=4 and L6.eval('SIM.looked')==n,'whoever is known is not asked again: '+str(n))
L6.execute('SIM.hist[3063][1].rollInfos={{playerName="Grimtotem",playerClass="WARRIOR",state=0,roll=12},{playerName="Te\\"stheld",isSelf=true,playerClass="SHAMAN",state=0,roll=97},{playerName="Zulära-Mond",playerClass="PRIEST",state=5},{playerName="Hexana",state=4},SECRET}; SIM_FIRE("LOOT_HISTORY_UPDATE_DROP",3063,1)')
ok(hold(lambda:who()['Grimtotem'].get('role')=='T' and who()['Grimtotem']['need']==1 and who()['Zulära Mond'].get('tree')==2,150),'role, talents and rolls arrive while playing'); w=who()
ok([m['name'] for m in runs()['runs'][0]['group']][:2]==['Grimtotem','Zulära Mond'] and w['Grimtotem']['tree']==3 and w['Zulära Mond']['role']=='H' and w['Hexana']['role']=='D' and w['Zulära Mond']['page']=='Zulära Mond' and w['Te"stheld']['page']=='Te"stheld Zozag','tank, healer, the rest, with their pages: '+str([(m['name'],m.get('role'),m.get('pts')) for m in runs()['runs'][0]['group']]))
chat=lambda t:fire('CHAT_MSG_LOOT','|HlootHistory:7|h[Loot]|h: '+t); K12607=LK(12607,'Brilliant Chromatic Scale','ff1eff00'); chat('Greed Roll - 88 for %s by Grimtotem'%K12607); chat('Greed Roll - 33 for %s by Hexana'%K12607); chat('Zulära Mond passed on: '+K12607); chat('You passed on: '+K12607); chat('Need Roll - 5 for %s by Nobody'%LK(16255,'Unknown Thing'))
ok(hold(lambda:who()['Hexana']['greed']==1 and who()['Te"stheld']['pass']==1 and who()['Grimtotem']['greed']==1,150) and [x.get('roll') for x in who()['Grimtotem']['got']]==['g88'],'rolls for other loot come from the chat')
ok((w['Grimtotem']['need'],w['Te"stheld']['need'],w['Zulära Mond']['pass'],w['Zulära Mond']['greed'],w['Hexana']['pass'])==(1,1,1,1,0) and [x['id'] for x in w['Te"stheld']['got']]==[12590] and w['Te"stheld']['top']==97,'who rolled how often, and got what')
r=runs()['runs'][0]
ok(get('live')['run']['id']==r['id'],'the live page has the drops too')
T=runs('Upper%20Blackrock%20Spire')['tally']; ok(T['runs']==old+1 and T['kills']['3068']>=2 and T['items']['3063']['12939']['n']==2 and T['items']['3063']['12590']['mine']==1,'what the runs add up to: '+str(T['kills']))
ok(get('instance?key=Upper%20Blackrock%20Spire&char='+key_q)['tally']['runs']==old+1,'the page of the dungeon has it')
same=lambda:json.dumps([{**x,'end':0} for x in runs()['runs']]); keep=same(); save(L6); time.sleep(.8); ok(same()==keep,'the same runs from the saved file change nothing')
L8,ns8=client(open(sv).read()); L8.execute('SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); L8.globals().SIM_FIRE('CHAT_MSG_LOOT','Hexana receives loot: '+LK(12605)+'.'); save(L8); time.sleep(.8); q=runs(); ok(len(q['runs'])==old+1 and any(b['kind']=='rare' and b['drops'][0]['id']==12605 for b in q['runs'][0]['bosses']),'after a reload the run goes on, and rare ones are found by their loot')
L9=lua51.LuaRuntime(unpack_returned_tuples=True,encoding='utf-8'); L9.execute(SIM+' SIM.deLoot=true'); L9.execute(open(HERE+'/wowsim.lua').read()); ns9=L9.table(); ld9=L9.eval('function(src,name,ns) local f=assert(loadstring(src,name)); return f("GearCompass",ns) end')
[ld9(open(f'{ad}/{f}',encoding='utf-8').read(),'@'+f,ns9) for f in [l.strip() for l in open(f'{ad}/GearCompass.toc') if l.strip() and l[0]!='#']]
L9.execute('SIM_FIRE("ADDON_LOADED","GearCompass"); SIM_FIRE("PLAYER_LOGIN"); SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")'); L9.globals().SIM_FIRE('CHAT_MSG_LOOT','Hexana bekommt Beute: '+LK(12605)+'.'); L9.globals().SIM_FIRE('CHAT_MSG_LOOT','Ihr erhaltet Beute: '+LK(12590)+'x2.')
ok([str(x).split('|')[3:6] for x in ns9.me.runs[1].d.values()]==[['Hexana','','1'],['Te"stheld','SHAMAN','2']],'the German game says it differently: '+str(list(ns9.me.runs[1].d.values())))
# the game may keep any of this secret: touching such a value is an error, so nothing may be done with it
L9=lua51.LuaRuntime(unpack_returned_tuples=True,encoding='utf-8'); L9.execute(SIM); L9.execute('''SECRET=setmetatable({},{__index=function() error("secret") end,__concat=function() error("secret") end,__eq=function() error("secret") end,__lt=function() error("secret") end,__add=function() error("secret") end,__call=function() error("secret") end});''')
L9.execute(open(HERE+'/wowsim.lua').read()); L9.execute('function issecretvalue(v) return rawequal(v,SECRET) end'); ns9=L9.table(); ld9=L9.eval('function(src,name,ns) local f=assert(loadstring(src,name)); return f("GearCompass",ns) end')
[ld9(open(f'{ad}/{f}',encoding='utf-8').read(),'@'+f,ns9) for f in [l.strip() for l in open(f'{ad}/GearCompass.toc') if l.strip() and l[0]!='#']]
L9.execute('''GearCompass_AppData={live="dungeon"}; SIM_FIRE("ADDON_LOADED","GearCompass"); SIM_FIRE("PLAYER_LOGIN"); SIM.party={party1={"A","Mage"}}; SIM.zone="Blackrock Spire"; SIM.map=229; SIM_FIRE("PLAYER_ENTERING_WORLD")
 SIM_FIRE("ENCOUNTER_END",3063,SECRET,1,10,1); SIM_FIRE("ENCOUNTER_END",SECRET,SECRET,1,10,SECRET); SIM_FIRE("ENCOUNTER_START",SECRET)
 SIM_FIRE("CHAT_MSG_LOOT",SECRET); SIM_FIRE("CHAT_MSG_SYSTEM",SECRET); SIM_FIRE("START_LOOT_ROLL",SECRET); SIM_FIRE("LOOT_HISTORY_UPDATE_DROP",SECRET,1); SIM_FIRE("ENCOUNTER_LOOT_RECEIVED",3063,SECRET,SECRET,SECRET,SECRET,SECRET)
 local link="|cff0070dd|Hitem:12939::::::::60:::::|h[x]|h|r"
 SIM.hist[3063]={{lootListKey=1,itemHyperlink=link,winner=SECRET,allPassed=SECRET},{lootListKey=2,itemHyperlink=link,winner={playerName=SECRET,playerClass=SECRET,isSelf=SECRET,state=SECRET,roll=SECRET}},{lootListKey=SECRET,itemHyperlink=SECRET}}
 SIM_FIRE("LOOT_HISTORY_UPDATE_ENCOUNTER",3063)
 SIM.lootw={1}; GetLootSlotLink=function() return SECRET end; GetLootSourceInfo=function() return SECRET end; SIM_FIRE("LOOT_OPENED"); GetNumLootItems=function() return SECRET end; SIM_FIRE("LOOT_OPENED")
 GetUnitSpeed=function() return SECRET end; IsPlayerMoving=function() return SECRET end; UnitName=function() return SECRET,SECRET end; UnitClass=function() return SECRET,SECRET end; UnitGUID=function() return SECRET end; SIM_FIRE("PLAYER_TARGET_CHANGED")
 SIM_FIRE("ENCOUNTER_END",3068,"x",1,10,1); for i=1,30 do SIM_RUNTIMERS() end''')
r9=ns9.me.runs[1]; ok(len(ns9.me.runs)==1 and [k.split(':')[0] for k in r9.k.values()]==['3063','3068'] and len(r9.d)==2 and ns9.isLive(),'secret values break nothing, what is open is written down: '+str(list(r9.d.values())))
gone=runs()['runs'][-1]['id']; ok(post('forget',{'run':gone}).get('ok') and all(x['id']!=gone for x in runs()['runs']) and 'error' in post('forget',{'run':'x'}),'a run can be taken out'); save(L6); time.sleep(.6); ok(all(x['id']!=gone for x in runs()['runs']),'and stays out')
L6.execute('SIM.zone=nil; SIM.map=0; SIM.party={}; SIM_FIRE("PLAYER_ENTERING_WORLD")'); hold(lambda:here()==''); play(50)
# ---- somebody else logs in: the app goes along, whether the game has saved or not
os.remove(STRIP); two='Zweit-Everlook'; T0=int(time.time()); mage=lambda n,x='':'SIM.name="Zweit"; SIM.cls={"Mage","MAGE",8}; SIM.level=23; SIM.equip={}; SIM.now=%d;'%(T0+n)+x
at=lambda c,seen:get(f'state?char={urllib.parse.quote(c)}&seen={seen}'); s=get('state'); t0=s['turn']; ok(s['char']==key and at(key,t0)['char']==key,'first the one is there')
def on(L,f,n=80): # the game goes on, with the strip on the screen
    for k in range(n):
        L.execute('SIM_RUNTIMERS()'); frame(L); time.sleep(.09)
        if f(): return k+1
    return 0
L10,ns10=client(open(sv).read(),mage(500)); on(L10,lambda:False,12); s=at(key,t0); ok(ns10.isLive() and s['char']==key and s['turn']==t0 and len(s['chars'])==1,'a new character is not known before the game has saved')
os.remove(STRIP); L10.execute('SIM_RUNTIMERS()'); save(L10); s=wait(lambda s:len(s['chars'])==2); t1=s['turn']; ok(t1==t0+1 and s['char']==two and at(key,t0)['char']==two,'after a reload the app is with the new one')
ok(at(key,t1)['char']==key and get('state?char='+key_q)['char']==key,'who then looks at the other one can do so'); save(L10); time.sleep(.6); ok(get('state')['turn']==t1,'the same file again changes nothing')
time.sleep(2.2); L11,ns11=client(open(sv).read(),'SIM.level=60'); k=on(L11,lambda:get('state')['turn']!=t1); s=at(two,t1); ok(k and s['char']==key and s['turn']==t1+1,f'the first one logs in again: the app knows without a file, after {k} frames'); on(L11,lambda:False,60); ok(get('state')['turn']==t1+1,'once, not with every text')
os.remove(STRIP); time.sleep(2.2); L12,ns12=client(open(sv).read(),mage(900)); k=on(L12,lambda:get('state')['turn']!=t1+1); ok(k and get('state')['char']==two,f'and back to the second, after {k} frames'); on(L12,lambda:False,40)
eq=lambda c:[z.get('id') for z in get('character?char='+urllib.parse.quote(c))['slots'] if z.get('id')]; ok(eq(two)==[] and len(eq(key))>5,'nobody wears what belongs to the other')
L12.execute('for i=1,3 do SIM_RUNTIMERS() end'); save(L12); s=wait(lambda s:s['turn']==t1+3); ok(s['turn']==t1+3 and at(key,t1+2)['char']==two,'every reload brings the app back to who is playing')
os.remove(STRIP); L13,ns13=client(open(sv).read(),'SIM.now=%d;'%(T0+1500)); L13.execute('for i=1,3 do SIM_RUNTIMERS() end'); save(L13); s=wait(lambda s:s['char']==key); ok(s['char']==key,'also where the strip can not be read')
ok(post('settings',{'liveAlways':True}).get('ok') and 'live = "always"' in open(f'{ad}/AppData.lua').read(),'the strip can stay outside too'); L8,ns8=client(open(sv).read()); L8.execute('for i=1,5 do SIM_RUNTIMERS() end'); ok(ns8.isLive(),'and then it does'); post('settings',{'liveAlways':False})
ok(post('settings',{'auto':False}).get('ok') and get('state')['auto']==False and post('settings',{'auto':True}).get('ok') and get('state')['auto'],'opening by itself can be switched off')
ok(post('settings',{'live':False}).get('ok') and 'live = false' in open(f'{ad}/AppData.lua').read(),'the live link can be switched off')
if SERVE: post('settings',{'live':True}); logs('ENCOUNTER_START,3063,"Rend",1,10,229')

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
