"""Draws the addon's windows from the positions, pictures and fonts the addon itself sets.
usage: preview.py <app binary> <folder for the pictures> [en]"""
import os, re, sys, json
from PIL import Image, ImageDraw, ImageFont
HERE=os.path.dirname(os.path.abspath(__file__)); ROOT=os.path.dirname(HERE); OUT=sys.argv[2]; LANG=sys.argv[3] if len(sys.argv)>3 else 'de'
src=open(HERE+'/e2e.py',encoding='utf-8').read(); src=src[:src.index("names=[i['key'] for i in get('instances")]
g={'__file__':HERE+'/e2e.py'}; exec(compile(src,'e2e.py','exec'),g); g['p'].kill()
Z=2; MED=ROOT+'/addon/GearCompass/media/'; LAYER={'BACKGROUND':0,'BORDER':1,'ARTWORK':2,'OVERLAY':3,'HIGHLIGHT':4}; HOVER=None
FR={'TOP':(.5,1),'BOTTOM':(.5,0),'LEFT':(0,.5),'RIGHT':(1,.5),'CENTER':(.5,.5),'TOPLEFT':(0,1),'TOPRIGHT':(1,1),'BOTTOMLEFT':(0,0),'BOTTOMRIGHT':(1,0)}
warn=[]; pics={}; fonts={}
def L_(t): return [t[i] for i in range(1,(t['n'] or len(t))+1)] if t is not None else []
def font(o):
    f=o.set['SetFontObject']; f=f[1] if f else None
    if isinstance(f,str): f=LUA.globals()[f]
    if f is None: return None,(1,1,1)
    p,s=L_(f.set['SetFont'])[:2] if f.set['SetFont'] else (None,12); k=(p.split('\\')[-1],s)
    if k not in fonts: fonts[k]=ImageFont.truetype(MED+k[0],round(s*Z*8)/8)
    c=o.set['SetTextColor'] or f.set['SetTextColor']; return fonts[k],(c[1],c[2],c[3])
def plain(t): return re.sub(r'\|cff\w{6}|\|r','',str(t))
def runs(t,c):
    out=[]; col=c
    for m in re.split(r'(\|cff\w{6}|\|r)',str(t)):
        if m.startswith('|cff'): col=tuple(int(m[i:i+2],16)/255 for i in(4,6,8))
        elif m=='|r': col=c
        elif m: out.append((m,col))
    return out
def wrapped(o,w):
    """lines as the game breaks them, colors still in it where a line fits as it is"""
    f,_=font(o); out=[]
    for t in str(o.text).split('\n'):
        if not (o.set['SetWordWrap'] and o.set['SetWordWrap'][1]) or not w or f.getlength(plain(t))/Z<=w: out.append(t); continue
        ls=['']
        for x in plain(t).split():
            n=(ls[-1]+' '+x).strip()
            if f.getlength(n)/Z>w and ls[-1]: ls.append(x)
            else: ls[-1]=n
        out+=ls
    return out
def lh(o): f,_=font(o); return sum(f.getmetrics())/Z
def rect(o,seen=()):
    """left, bottom, right, top; y points up as in the game"""
    if o is None or o.nr==LUA.globals().UIParent.nr: return (0,0,1366,768)
    k=o.nr
    if k in R: return R[k]
    X,Y={},{}
    for p in o.points.values():
        a=L_(p); pt=a[0]; rel=o.parent; rp=pt; xy=[x for x in a[1:] if isinstance(x,(int,float))]
        if len(a)>1 and not isinstance(a[1],(int,float)):
            rel=a[1] or rel
            if len(a)>2 and isinstance(a[2],str): rp=a[2]
        x,y=(xy+[0,0])[:2]; r=rect(rel); fx,fy=FR[rp]
        X[FR[pt][0]]=r[0]+(r[2]-r[0])*fx+x; Y[FR[pt][1]]=r[1]+(r[3]-r[1])*fy+y
    s=o.set['SetSize']; w,h=(s[1],s[2]) if s else (None,None)
    if o.set['SetWidth']: w=o.set['SetWidth'][1]
    if o.set['SetHeight']: h=o.set['SetHeight'][1]
    def span(P,size):
        ks=sorted(P)
        if len(ks)>=2: return P[ks[0]],P[ks[-1]],(P[ks[-1]]-P[ks[0]])/(ks[-1]-ks[0]),ks[0]
        return P[ks[0]],None,size,ks[0]
    if o.parent and o.parent.kind=='ScrollFrame' and o.parent.at: Y={k:v+o.parent.at for k,v in Y.items()}
    if not X and o.parent and o.parent.kind=='ScrollFrame': X,Y={0:rect(o.parent)[0]},{1:rect(o.parent)[3]+(o.parent.at or 0)}
    if not X: return (0,0,0,0)
    def fin(P,size):
        a,b,n,k0=span(P,size); return a-k0*n,a-k0*n+n
    if o.kind=='FontString':
        if len(X)<2 and w is None: w=max(font(o)[0].getlength(x) for x in plain(o.text).split('\n'))/Z if o.text else 0
        x0,x1=fin(X,w); ls=wrapped(o,x1-x0); need=lh(o)*len(ls)
        if len(Y)>1:
            y0,y1=fin(Y,None)
            if o.text and y1-y0<need-1: warn.append(f'text squeezed: {plain(o.text)[:40]} {y1-y0:.0f}<{need:.0f}')
        else: y0,y1=fin(Y,need)
    else: x0,x1=fin(X,w or 0); y0,y1=fin(Y,h or 0)
    R[k]=(x0,y0,x1,y1); return R[k]
def pic(p):
    if p not in pics:
        n=p.split('\\')[-1]; pics[p]=Image.open(MED+n).convert('RGBA') if os.path.exists(MED+n) else None
        if pics[p] is None: warn.append('missing picture '+p)
    return pics[p]
def draw(root,size,off,back):
    im=Image.new('RGBA',(size[0]*Z,size[1]*Z)); im.paste(back.resize(im.size),(0,0)); ox,oy=off
    def box(r): return (round((r[0]-ox)*Z),round((oy-r[3])*Z),round((r[2]-ox)*Z),round((oy-r[1])*Z))
    items=[]
    def walk(o,clip,alpha,lvl):
        if not o.shown: return
        lvl=o.set['SetFrameLevel'][1] if o.set['SetFrameLevel'] else lvl
        for c in list(o.kids.values()):
            if c.kind in('Texture','FontString'):
                if c.shown and (c.layer!='HIGHLIGHT' or HOVER and o.nr==HOVER.nr): items.append(((lvl,LAYER[c.layer],c.sub,c.kind=='FontString',c.nr),c,clip))
            else:
                sc=clip
                if o.kind=='ScrollFrame': sc=rect(o)
                walk(c,sc,alpha,lvl+1)
    if root.kind: walk(root,None,1,0)
    for _,o,clip in sorted(items,key=lambda t:t[0]):
        b=box(rect(o)); w,h=b[2]-b[0],b[3]-b[1]; lay=Image.new('RGBA',im.size); cl=box(clip) if clip else None
        if o.kind=='FontString':
            if not o.text: continue
            f,c=font(o); ls=wrapped(o,w/Z); al=(o.set['SetJustifyH'] or {1:'CENTER'})[1]; asc=sum(f.getmetrics()); y=b[1]+(h-asc*len(ls))/2; d=ImageDraw.Draw(lay)
            for l in ls:
                rs=runs(l,c); tot=sum(f.getlength(t) for t,_ in rs)
                if tot>w+2:
                    cut.append(plain(l)); keep=w-f.getlength('...'); n=[]
                    for t,q in rs:
                        while t and f.getlength(t)>keep: t=t[:-1]
                        keep-=f.getlength(t); n.append((t,q))
                        if keep<4: break
                    rs=n+[('...',rs[-1][1])]; tot=sum(f.getlength(t) for t,_ in rs)
                x=b[0] if al=='LEFT' else b[2]-tot if al=='RIGHT' else b[0]+(w-tot)/2
                for t,q in rs:
                    d.text((x+Z,y+Z),t,font=f,fill=(0,0,0,230)); d.text((x,y),t,font=f,fill=tuple(round(v*255) for v in q)+(255,)); x+=f.getlength(t)
                y+=asc
        else:
            if w<=0 or h<=0: continue
            v=o.set['SetVertexColor']; v=[v[i] if v[i] is not None else 1 for i in(1,2,3,4)] if v else [1]*4
            q,t=o.set['SetColorTexture'],o.set['SetTexture']
            if q: s=Image.new('RGBA',(w,h),tuple(round((q[i] if q[i] is not None else 1)*255) for i in(1,2,3,4)))
            elif t and isinstance(t[1],str):
                s=pic(t[1])
                if s is None: continue
                c=o.set['SetTexCoord']
                if c: s=s.crop((round(c[1]*s.width),round(c[3]*s.height),round(c[2]*s.width),round(c[4]*s.height)))
                s=s.resize((w,h),Image.LANCZOS)
            elif o.face: # the face of a boss, only the game has it
                s=Image.new('RGBA',(w,h)); d=ImageDraw.Draw(s); d.ellipse((0,0,w-1,h-1),fill=(70,52,40,255)); f=ImageFont.truetype(MED+'bold.ttf',int(h*.6)); d.text((w/2,h/2),'?',font=f,anchor='mm',fill=(190,150,90,255))
            elif t and t[1] in ART: # picture of a dungeon: the painted one of the app stands in
                s=Image.open(ROOT+'/web/art/'+ART[t[1]]+'.jpg').convert('RGBA'); c=o.set['SetTexCoord']
                k=w/h; W2=min(s.width,round(s.height*k)); H2=min(s.height,round(s.width/k)); x0=s.width-W2; s=s.crop((x0,(s.height-H2)//2,x0+W2,(s.height-H2)//2+H2)).resize((w,h),Image.LANCZOS)
            elif t: # item icon, only the game has it
                s=Image.new('RGBA',(w,h),(52,46,38,255)); d=ImageDraw.Draw(s); f=ImageFont.truetype(MED+'bold.ttf',int(h*.6)); d.text((w/2,h/2),'?',font=f,anchor='mm',fill=(150,125,75,255))
            else: continue
            ch=s.split(); s=Image.merge('RGBA',[c.point(lambda z,k=v[i]:min(255,round(z*k))) for i,c in enumerate(ch)]); lay.paste(s,(b[0],b[1]))
        if cl: m=Image.new('L',im.size,0); ImageDraw.Draw(m).rectangle((cl[0],cl[1],cl[2]-1,cl[3]-1),fill=255); lay.putalpha(Image.composite(lay.getchannel('A'),Image.new('L',im.size,0),m))
        im.alpha_composite(lay)
    return im
import gzip
_sc=dict(re.findall(r'(\d+):"(\w+)"',re.search(r'const SCENE=\{(.*?)\};',open(ROOT+'/web/app.js',encoding='utf-8').read(),re.S)[1])); _in=json.load(gzip.open(ROOT+'/data/loot.json.gz'))['instances']; _g=json.load(gzip.open(ROOT+'/data/guide.json.gz'))['inst']
ART={_g[i['name']]['load']:_sc.get(str(i['map']),'keep') for i in _in}
back=Image.new('RGBA',(8,8),(38,42,40,255)); R={}; cut=[]
LUA,ns=g['client'](open(g['sv'],encoding='utf-8').read()); G=LUA.globals()
def shot(name,root,m=14):
    R.clear(); r=rect(root); im=draw(root,(round(r[2]-r[0])+2*m,round(r[3]-r[1])+2*m),(r[0]-m,r[3]+m),back); im.convert('RGB').save(f'{OUT}/{name}.png')
if LANG=='en': G.GearCompassDB.lang='en'
LUA.execute('function UnitLevel() return 60 end; SlashCmdList.GEARCOMPASS("")'); W=G.GearCompassFrame; shot('goals',W)
row=lambda t:next(k for f in W.kids.values() if f.kind=='ScrollFrame' for c in f.kids.values() for k in c.kids.values() if k.shown and k.name and k.name.text and t in k.name.text)
bar=next(k for k in W.kids.values() if k.kind=='ScrollFrame'); bar.to(bar,99999); shot('goals2',W); bar.to(bar,0)
LUA.execute('GearCompassSearch:SetText("sch")'); shot('search',W); LUA.execute('GearCompassSearch:SetText("")')
ns.newList('Pre-Raid'); ns.newList('Mats Schneiderei'); ns.add(14256,True,'Mats Schneiderei'); ns.refresh()
for b in list(W.kids.values()):
    if b.label and b.label.text in ('Alle Listen','All lists'): b.scripts.OnClick(b); shot('lists',W); b.scripts.OnClick(b)
ns.add(14047,True,'Mats Schneiderei'); ns.add(4338,True,'Mats Schneiderei'); ns.me.cur='Mats Schneiderei'; ns.amount(14256,20); ns.refresh(); r=row('Teufelsstoff' if LANG=='de' else 'Felcloth'); r.scripts.OnClick(r); shot('edit',W); r.scripts.OnClick(r); ns.me.cur=None; ns.refresh()
ns.openDungeon(); shot('choice',W)
LUA.execute('N0=0; SIM.zone="x"; SIM.map=329; SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS()')
bn=[k for k in G.UIParent.kids.values() if k.kind=='Button' and k.shown]; [shot('banner',b) for b in bn[-1:]]
ns.openDungeon(); shot('dungeon',W)
rowsOf=lambda: [k for f in W.kids.values() if f.kind=='ScrollFrame' for c in f.kids.values() for k in c.kids.values() if k.shown and k.hl]
rs=[k for k in rowsOf() if k.id]; rs[2].scripts.OnClick(rs[2],'LeftButton'); G.SIM.over=rs[1]; rs[1].scripts.OnClick(rs[1],'LeftButton'); shot('hover',W); G.SIM.over=None; rs[1].scripts.OnClick(rs[1],'LeftButton'); rs[1].scripts.OnLeave(rs[1])
hd=next(k for k in rowsOf() if k.look); hd.scripts.OnEnter(hd); bf=next((k for k in W.kids.values() if k.model),None); shot('boss',bf); hd.scripts.OnLeave(hd)
LUA.execute('SIM.rolls={[7]=12966}; GroupLootFrame1.shown=true; GroupLootFrame1.rollID=7'); ns.add(12966,True); LUA.execute('SIM_FIRE("START_LOOT_ROLL",7,60000); SIM_RUNTIMERS()'); al=[k for k in G.UIParent.kids.values() if k.kind=='Button' and k.shown and k.arrow]; shot('alert',al[0],30); LUA.execute('SIM_FIRE("CANCEL_LOOT_ROLL",7)')
LUA.execute('SIM.sets={{name="Resto",icon=136052,items={[1]=13404,[16]=2244}},{name="enhance",icon=136055,on=true,items=SIM.equip}}; SIM_FIRE("EQUIPMENT_SETS_CHANGED"); SIM_RUNTIMERS()'); ns.openDungeon()
sb=next(b for b in W.kids.values() if b.kind=='Button' and b.label and 'enhance' in str(b.label.text)); sb.scripts.OnClick(sb); shot('sets',W); sb.scripts.OnClick(sb)
for lo in list(ns.loadouts().values()): # every dungeon, every set
    ns.me.lo=lo.key; ns.changed()
    for m in sorted({i.map for i in ns.instances().values()}):
        LUA.execute(f'SIM.zone=nil; SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS(); SIM.level=60; SIM.zone="x"; SIM.map={m}; SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS()'); ns.openDungeon()
        R.clear(); stack=[W]+bn
        while stack:
            o=stack.pop()
            if not o.shown: continue
            stack+=list(o.kids.values())
            if o.kind=='FontString' and o.text:
                r=rect(o)
                for l in wrapped(o,r[2]-r[0]):
                    if font(o)[0].getlength(plain(l))/Z>r[2]-r[0]+1: cut.append(plain(l))
LUA.execute('SIM.zone="x"; SIM.map=329')
LUA.execute('local l=GearCompassDB.chars; for _,c in pairs(l) do c.list={} end'); ns.toggle(); ns.toggle()
def click(txt):
    for b in W.kids.values():
        if b.label and b.label.text==txt: b.scripts.OnClick(b)
click('To Get'); shot('empty',W)
# the game still runs with the old files: no fonts, no pictures, but a hint and no error
L2=g['lua51'].LuaRuntime(unpack_returned_tuples=True,encoding='utf-8')
w=open(HERE+'/wowsim.lua',encoding='utf-8').read(); a='return true end\n  function m:GetFont()'; assert a in w
L2.execute(g['SIM']); L2.execute(w.replace(a,'self.set.SetFont = nil; return false end\n  function m:GetFont()'))
L2.execute(open(g['sv'],encoding='utf-8').read()); n2=L2.table(); ld=L2.eval('function(src,name,ns) return assert(loadstring(src,name))("GearCompass",ns) end')
for f in [l.strip() for l in open(g['ad']+'/GearCompass.toc') if l.strip() and l[0]!='#']: ld(open(g['ad']+'/'+f,encoding='utf-8').read(),'@'+f,n2)
L2.execute('SIM_FIRE("ADDON_LOADED","GearCompass"); SIM_FIRE("PLAYER_LOGIN"); SIM_FIRE("PLAYER_ENTERING_WORLD"); SIM_RUNTIMERS(); SlashCmdList.GEARCOMPASS("")')
print('old files:',[k.text for k in L2.globals().GearCompassFrame.kids.values() if k.kind=='FontString' and k.text],n2.media)
print('banner',len(bn)); print('\n'.join(sorted(set(warn))) or 'no layout problems'); print('cut off:',sorted(set(cut)))
