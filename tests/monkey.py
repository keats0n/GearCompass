"""Plays with the addon at random: other characters, other gear (many pieces with random endings), and clicks on everything.
Any Lua error fails, also those the window catches itself.
usage: python3 tests/monkey.py <app binary> [rounds] [seed]"""
import os,sys,re,json,gzip,random
HERE=os.path.dirname(os.path.abspath(__file__)); N=int(sys.argv[2]) if len(sys.argv)>2 else 12; SEED=int(sys.argv[3]) if len(sys.argv)>3 else 1
src=open(HERE+'/e2e.py',encoding='utf-8').read(); src=src[:src.index("names=[i['key'] for i in get('instances")]
g={'__file__':HERE+'/e2e.py'}; exec(compile(src,'e2e.py','exec'),g); g['p'].kill()
items=json.load(gzip.open(HERE+'/../data/gear.json.gz'))['items']; loot=json.load(gzip.open(HERE+'/../data/loot.json.gz'))['instances']; maps=sorted({i['map'] for i in loot})
SLOT={1:[1],2:[2],3:[3],5:[5,20],6:[6],7:[7],8:[8],9:[9],10:[10],11:[11],12:[11],13:[12],14:[12],15:[16],16:[13,17,21],17:[14,22,23,13],18:[15,25,26,28]}
by={}; [by.setdefault(v['s'],[]).append(int(k)) for k,v in items.items()]
STATS=['ITEM_MOD_AGILITY_SHORT','ITEM_MOD_STAMINA_SHORT','ITEM_MOD_INTELLECT_SHORT','ITEM_MOD_STRENGTH_SHORT','ITEM_MOD_SPIRIT_SHORT']
CLASS=[(1,'WARRIOR'),(2,'PALADIN'),(3,'HUNTER'),(4,'ROGUE'),(5,'PRIEST'),(7,'SHAMAN'),(8,'MAGE'),(9,'WARLOCK'),(11,'DRUID')]
CLICK='''ERRORS={}; function geterrorhandler() return function(e) ERRORS[#ERRORS+1]=e end end
function MONKEY(n, seed)
  math.randomseed(seed)
  local did={}
  for i=1,n do
    local l={}
    local function walk(o)
      if not o.shown then return end
      if o.scripts and (o.scripts.OnClick or o.scripts.OnEnter) then l[#l+1]=o end
      for _,k in pairs(o.kids) do walk(k) end
    end
    walk(UIParent)
    table.sort(l,function(a,b) return a.nr<b.nr end)
    if #l==0 then return "nothing to click" end
    local o=l[math.random(#l)]
    local what=(o.kind or "?").." "..tostring(o.label and o.label.text or o.name and type(o.name)=="table" and o.name.text or o.id or "")
    did[#did+1]=what
    local ok,e=pcall(function()
      if o.scripts.OnEnter then SIM.over=o; o.scripts.OnEnter(o) end
      if o.scripts.OnClick and what~="Button Sync with app" and what~="Button Mit App abgleichen" then o.scripts.OnClick(o, math.random(4)==1 and "RightButton" or "LeftButton") end
      if o.scripts.OnLeave then o.scripts.OnLeave(o) end
      SIM.over=nil
      if i%7==0 then SIM_RUNTIMERS() end
      if i%23==0 then GearCompassSearch:SetText(({"","sch","ring","zzz","12"})[math.random(5)]) end
    end)
    if not ok then return tostring(e).."\\n  after: "..table.concat(did," > ",math.max(1,#did-6)) end
    if #ERRORS>0 then return ERRORS[1].."\\n  after: "..table.concat(did," > ",math.max(1,#did-6)) end
    if not GearCompassFrame.shown then SlashCmdList.GEARCOMPASS("") end
  end
end'''
def lua(t): return '{'+','.join(f'[{k}]={v}' for k,v in t.items())+'}'
bad=0
for r in range(N):
    R=random.Random(SEED*1000+r); c,cn=R.choice(CLASS); lvl=R.choice([1,8,19,34,47,60,60,60])
    eq={s:R.choice(sum((by.get(i,[]) for i in inv),[])) for s,inv in SLOT.items() if R.random()<.85}
    bag={i+1:'{%d,%d}'%(R.choice(sum(by.values(),[])),R.choice([1,1,3])) for i in range(R.choice([0,5,30]))}
    some=list(eq.values())+[int(re.match(r'\{(\d+)',v)[1]) for v in bag.values()]
    suf={i:'{'+','.join(f'{s}={R.randint(1,30)}' for s in R.sample(STATS,R.choice([1,2])))+(',plain=%d'%R.randint(1,9) if R.random()<.4 else '')+',name="Item %d of the Eagle"}'%i for i in some if R.random()<.5}
    L,ns=g['client'](open(g['sv'],encoding='utf-8').read() if R.random()<.7 else None); L.execute(CLICK)
    L.execute(f'SIM.level={lvl}; SIM.equip={lua(eq)}; SIM.suffix={lua(suf)}; SIM.bag={lua(bag)}; function UnitClassBase() return "{cn}",{c} end; function UnitClass() return "{cn}","{cn}",{c} end; SIM_FIRE("PLAYER_EQUIPMENT_CHANGED"); SIM_FIRE("BAG_UPDATE_DELAYED"); SIM_RUNTIMERS(); GearCompassDB.lang="{R.choice(["de","en"])}"')
    if R.random()<.6: L.execute(f'SIM.zone="x"; SIM.map={R.choice(maps)}; SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS()')
    if R.random()<.5: L.execute('SIM.sets={{name="A",icon=136052,items={[1]=%d,[5]=%d}},{name="B",icon=136055,on=true,items=SIM.equip}}; SIM_FIRE("EQUIPMENT_SETS_CHANGED"); SIM_RUNTIMERS()'%(R.choice(by[1]),R.choice(by[5])))
    L.execute('SlashCmdList.GEARCOMPASS("")'); e=L.eval('ERRORS[1]') or L.eval(f'MONKEY(260,{SEED*100+r})')
    if e: bad+=1; print(f'FAIL round {r}: {cn} {lvl}\n  {e}')
print('ALL OK' if not bad else f'{bad} of {N} rounds failed',N,'characters'); sys.exit(1 if bad else 0)
