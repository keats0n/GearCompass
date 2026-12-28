#!/usr/bin/env python3
"""Turns the look of the PC app (web/) into files the game can read: TGA pictures with sides of 2^n, and TTF fonts."""
import io, json, os, re, numpy as np, cairosvg
from PIL import Image, ImageFilter, ImageDraw
from fontTools.ttLib import TTFont
ROOT=os.path.dirname(os.path.dirname(os.path.abspath(__file__))); WEB=ROOT+'/web/'; OUT=ROOT+'/addon/GearCompass/media/'
os.makedirs(OUT,exist_ok=True); js=open(WEB+'app.js',encoding='utf-8').read()
def save(im,n): im.save(OUT+n+'.tga')
def svg(s,w,h): return Image.open(io.BytesIO(cairosvg.svg2png(bytestring=s.encode(),output_width=w,output_height=h))).convert('RGBA')
def table(name): return dict(re.findall(r'(\w+):"([^"]*)"',re.search(r'const '+name+r'=\{(.*?)\};',js,re.S)[1]))

# landscapes, darkened on the left and at the bottom where text stands
for f in sorted(os.listdir(WEB+'art')):
    if f.endswith('_s.jpg'): continue
    a=np.asarray(Image.open(WEB+'art/'+f).convert('RGB').crop((0,10,1280,330)).resize((512,128),Image.LANCZOS),np.float32)
    x=np.linspace(0,1,512)[None,:,None]; y=np.linspace(0,1,128)[:,None,None]
    k=(1-.72*np.clip(1-x/.62,0,1)**.8)*(1-.62*np.clip((y-.45)/.55,0,1))
    save(Image.fromarray((a*k+np.array([7,5,4])*(1-k)).clip(0,255).astype(np.uint8)),'scene_'+f[:-4])

# ground of the window: the stone of the app with a soft vignette
s=Image.open(WEB+'stone.jpg').convert('RGB'); g=Image.new('RGB',(512,512))
for i in range(0,512,s.width):
    for j in range(0,512,s.height): g.paste(s,(i,j))
yy,xx=np.mgrid[-1:1:512j,-1:1:512j]; k=(1.25-.45*np.clip((xx**2+yy**2)/2,0,1))[...,None]
save(Image.fromarray((np.asarray(g,np.float32)*k).clip(0,255).astype(np.uint8)),'ground')

save(svg(open(WEB+'frame.svg').read(),128,128),'frame')
save(svg(open(WEB+'icon.svg').read(),128,128),'logo')

# class crests, four in a row, in the order of the class ids
CREST,CCOL=table('CREST'),table('CCOL')
def mix(c): return '#%02x%02x%02x'%tuple(round(int(c[i:i+2],16)*.42+b*.58) for i,b in zip((1,3,5),(18,12,8)))
at=Image.new('RGBA',(512,512))
for c,d in CREST.items():
    q=svg(f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="-10 -6 84 84"><path fill="#d9a94f" stroke="#1a1108" stroke-width="1.5" d="M32-3l31 9v28c0 19-13 31-31 39C14 65 1 53 1 34V6z"/>
<path fill="{mix(CCOL[c])}" stroke="#3a2710" stroke-width="1.5" d="M32 3l25 7v24c0 15-10 25-25 32C17 59 7 49 7 34V10z"/><path fill="#000" fill-opacity=".2" d="M32 3l25 7v24c0 15-10 25-25 32z"/>
<path fill="#fff3cf" fill-opacity=".92" fill-rule="evenodd" stroke="#fff3cf" stroke-width="2.6" stroke-linejoin="round" stroke-linecap="round" d="{d}"/></svg>''',128,128)
    i=int(c)-1; at.paste(q,(i%4*128,i//4*128))
save(at,'crests')

# small signs: white, coloured in the game
M=table('MARK'); M['close']='M5 5l14 14M19 5L5 19'; M['find']='M10 4a6 6 0 010 12 6 6 0 010-12zM14.500 14.500L20 20'
at=Image.new('RGBA',(256,128))
for i,n in enumerate(['boss','rare','trash','shared','quest','chest','close','find']):
    line=n in('trash','shared','close','find'); st=f'fill="{"none" if line else "#fff"}" fill-rule="evenodd" stroke="#fff" stroke-width="{2.4 if line else .4}" stroke-linecap="round" stroke-linejoin="round"'
    at.paste(svg(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path {st} d="{M[n]}"/></svg>',64,64),(i%4*64,i//4*64))
save(at,'signs')

# star: empty and filled
P='M12 2.500l2.900 6.200 6.800.8-5 4.700 1.300 6.700-6-3.300-6 3.300 1.300-6.700-5-4.700 6.800-.8z'; at=Image.new('RGBA',(128,64))
at.paste(svg(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#fff" fill-opacity=".1" stroke="#fff" stroke-width="1.700" stroke-linejoin="round" d="{P}"/></svg>',64,64),(0,0))
at.paste(svg(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><defs><linearGradient id="g" x2="0" y2="1"><stop stop-color="#fff0b0"/><stop offset=".5" stop-color="#ffc94a"/><stop offset="1" stop-color="#d98a1c"/></linearGradient></defs><path fill="url(#g)" stroke="#5a3a08" stroke-width="1.300" stroke-linejoin="round" d="{P}"/></svg>',64,64),(64,0))
save(at,'stars')
# arrow that points at the window for loot
save(svg('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><path fill="#d9a94f" stroke="#1a1108" stroke-width="1.500" stroke-linejoin="round" d="M4 3l24 13L4 29l7-13z"/></svg>',32,32),'arrow')

# glossy buttons, a fade for tints and lines, the diamond under the open tab
def gloss(stops,n):
    a=np.zeros((32,64,4),np.uint8); p,c=zip(*stops)
    for i in range(3): a[...,i]=np.interp(np.linspace(0,1,32),p,[q[i] for q in c])[:,None]
    a[...,3]=255; a[1:2,:,:3]=np.minimum(255,a[1:2,:,:3].astype(int)+60); save(Image.fromarray(a),n)
gloss([(0,(181,48,30)),(.47,(125,26,16)),(.53,(92,16,10)),(1,(122,26,16))],'red')
gloss([(0,(52,43,31)),(.47,(35,28,20)),(.53,(22,17,12)),(1,(31,25,18))],'dark')
a=np.zeros((64,8,4),np.uint8); a[...,:3]=(7,5,4); a[...,3]=(235*np.linspace(0,1,64)**1.1).astype(np.uint8)[:,None]; save(Image.fromarray(a),'rise') # dark at the foot of a card
save(svg('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="26" fill="none" stroke="#1a1108" stroke-width="8"/><circle cx="32" cy="32" r="26" fill="none" stroke="#d9a94f" stroke-width="4.500"/><circle cx="32" cy="32" r="23.500" fill="none" stroke="#fff0b8" stroke-opacity=".35" stroke-width="1"/></svg>',64,64),'ring')
a=np.full((8,128,4),255,np.uint8); a[...,3]=(255*np.linspace(1,0,128)**1.3).astype(np.uint8); save(Image.fromarray(a),'fade')
save(svg('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><defs><linearGradient id="g" x2="1" y2="1"><stop stop-color="#ffe7a3"/><stop offset="1" stop-color="#a87a30"/></linearGradient></defs><path fill="url(#g)" stroke="#1a1108" stroke-width="2" d="M16 3l13 13-13 13L3 16z"/></svg>',32,32),'diamond')

# fonts: the game applies no font features, so lining figures become the normal ones
for src,dst in(('head','head'),('body','text'),('bodyb','bold')):
    t=TTFont(WEB+src+'.woff2'); t.flavor=None
    if 'GSUB' in t:
        G=t['GSUB'].table
        for r in G.FeatureList.FeatureRecord:
            if r.FeatureTag=='lnum':
                m={}
                for i in r.Feature.LookupListIndex:
                    for st in G.LookupList.Lookup[i].SubTable: m.update(getattr(getattr(st,'ExtSubTable',st),'mapping',{}))
                for c in t['cmap'].tables:
                    for u,g in list(c.cmap.items()):
                        if 48<=u<=57 and g in m: c.cmap[u]=m[g]
    t.save(OUT+dst+'.ttf'); print(dst,[c for c in 'äöüßÄÖÜéâ„“–+%×‹›…\'' if ord(c) not in t.getBestCmap()],t.getBestCmap()[ord('3')])
