#!/usr/bin/env python3
"""Paints the landscapes behind the headings. Everything is generated here: sky, light, ridges, buildings, mist."""
import os, math, numpy as np, cairocffi as cairo
from PIL import Image, ImageFilter
OUT=os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))),'web','art'); W,H=1280,340
def fbm(rng,w,h,b=1.8,sx=1,sy=2.5):
    f=np.fft.fftfreq(h)[:,None]*sy; g=np.fft.rfftfreq(w)[None]*sx; r=np.hypot(f,g); r[0,0]=1
    z=np.fft.irfft2(np.fft.rfft2(rng.normal(size=(h,w)))*r**-b*(r>0),s=(h,w)); z-=z.min(); return z/z.max()
def ridge(rng,base,amp,rough):
    x=np.arange(W); y=np.zeros(W)
    for o in range(1,8):
        n=2**o; k=rng.normal(size=n+2); y+=np.interp(x,np.linspace(0,W,n+2),k)*amp*rough**(o-1)
    return base+y-y.mean()
class P:
    def __init__(s): s.sf=cairo.ImageSurface(cairo.FORMAT_A8,W,H); s.c=cairo.Context(s.sf); s.c.set_source_rgba(0,0,0,1)
    def poly(s,p): 
        s.c.move_to(*p[0]); [s.c.line_to(*q) for q in p[1:]]; s.c.close_path(); s.c.fill()
    def land(s,y): s.poly([(0,H)]+[(i,float(y[i])) for i in range(0,W,2)]+[(W,float(y[-1])),(W,H)])
    def hole(s,f): s.c.set_operator(cairo.OPERATOR_DEST_OUT); f(); s.c.set_operator(cairo.OPERATOR_OVER)
    def tower(s,x,b,w,h,roof=1.4,batt=False):
        s.poly([(x-w/2,b+90),(x-w*.44,b-h),(x+w*.44,b-h),(x+w/2,b+90)])
        s.poly([(x-w*.6,b-h),(x-w*.6,b-h-w*.16),(x+w*.6,b-h-w*.16),(x+w*.6,b-h)])
        if batt: [s.poly([(x+i*w*.27-w*.09,b-h-w*.16),(x+i*w*.27-w*.09,b-h-w*.38),(x+i*w*.27+w*.09,b-h-w*.38),(x+i*w*.27+w*.09,b-h-w*.16)]) for i in(-2,-1,0,1,2)]
        elif roof: s.poly([(x-w*.62,b-h-w*.14),(x-w*.12,b-h-w*roof*.62),(x,b-h-w*roof*1.25),(x+w*.12,b-h-w*roof*.62),(x+w*.62,b-h-w*.14)])
    def pine(s,x,b,h):
        for i in range(6):
            t=i/6; w=h*.27*(1-t*.86); y=b-h*t*.86; s.poly([(x-w,y),(x-w*.15,y-h*.2),(x,y-h*.27),(x+w*.15,y-h*.2),(x+w,y)])
        s.poly([(x-h*.02,b+40),(x-h*.02,b),(x+h*.02,b),(x+h*.02,b+40)])
    def oak(s,rng,x,b,h):
        c=s.c; c.move_to(x-h*.13,b+60); c.curve_to(x-h*.05,b-h*.1,x-h*.07,b-h*.3,x-h*.05,b-h*.55); c.line_to(x+h*.05,b-h*.55); c.curve_to(x+h*.07,b-h*.3,x+h*.05,b-h*.1,x+h*.13,b+60); c.fill()
        for i in range(26):
            a=rng.uniform(0,2*math.pi); r=rng.uniform(0,.36)*h; c.arc(x+math.cos(a)*r*1.25,b-h*.74+math.sin(a)*r*.6,rng.uniform(.07,.16)*h,0,7); c.fill()
    def column(s,x,b,w,h,broken=False):
        s.poly([(x-w*.5,b+60),(x-w*.4,b-h),(x+w*.4,b-h-(w*.6 if broken else 0)),(x+w*.5,b+60)]); 
        if not broken: s.poly([(x-w*.75,b-h),(x-w*.6,b-h-w*.4),(x+w*.6,b-h-w*.4),(x+w*.75,b-h)])
    def arch(s,x,b,w,h):
        c=s.c; c.set_line_width(w*.17); c.move_to(x-w/2,b+60); c.line_to(x-w/2,b-h*.5); c.curve_to(x-w/2,b-h*.95,x-w*.1,b-h,x,b-h*1.12); c.curve_to(x+w*.1,b-h,x+w/2,b-h*.95,x+w/2,b-h*.5); c.line_to(x+w/2,b+60); c.stroke()
    def spike(s,x,b,h,w,lean=0): s.poly([(x-w,b+30),(x+lean,b-h),(x+w,b+30)])
    def mask(s): 
        a=np.frombuffer(s.sf.get_data(),np.uint8).reshape(H,s.sf.get_stride())[:,:W]; return a.astype(np.float32)/255
def paint(name,seed,sky,light,layers,mist,spark=None,clouds=.35):
    rng=np.random.default_rng(seed); yy,xx=np.mgrid[0:H,0:W].astype(np.float32)
    t=(yy/H)[...,None]; A,B,C=[np.array(c,np.float32) for c in sky]
    im=np.where(t<.55,A+(B-A)*(t/.55),B+(C-B)*((t-.55)/.45))
    lx,ly,rad,lc,disc=light; d=np.hypot(xx-lx,(yy-ly)*1.1); lc=np.array(lc,np.float32)
    cl=fbm(rng,W,H)[...,None]; im=im*(1-clouds+clouds*2*cl)+lc*np.exp(-(d/rad)**1.25)[...,None]*(.55+.6*cl)
    if disc: im=im*(1-(q:=np.clip((disc-d)/2,0,1))[...,None])+np.clip(lc*1.05+np.array([20,28,34],np.float32),0,255)*q[...,None]
    n=len(layers)
    for i,(col,draw) in enumerate(layers):
        p=P(); draw(p,rng); m=p.mask(); col=np.array(col,np.float32)
        soft=np.asarray(Image.fromarray((m*255).astype('uint8')).filter(ImageFilter.GaussianBlur(5)),np.float32)/255
        rim=np.clip(m-np.roll(np.roll(soft,3 if lx>W/2 else -3,1),3,0),0,1)*np.exp(-d/(rad*2.6))
        tex=.82+.36*fbm(rng,W,H,1.3,1,1)
        body=col*tex[...,None]+lc*(rim*.9)[...,None]
        im=im*(1-m[...,None])+body*m[...,None]
        k=(1-(i+1)/n)*.5+.08; fog=np.exp(-((yy-H*(.8+.05*i))/(H*.2))**2)*(.35+1.1*fbm(rng,W,H,1.7,1,4))
        im=im+(np.array(mist,np.float32)-im)*np.clip(fog*k,0,.8)[...,None]
    if spark:
        s=np.zeros((H,W),np.float32)
        for _ in range(90): x,y=int(rng.uniform(2,W-3)),int(H*rng.uniform(.15,.97)); s[y:y+2,x:x+2]=rng.uniform(.3,1)
        g=np.asarray(Image.fromarray((s*255).astype('uint8')).filter(ImageFilter.GaussianBlur(3)),np.float32)/255*5
        im+=np.array(spark,np.float32)*(s+g)[...,None]
    im+=rng.normal(size=(H,W,1))*2.2
    Image.fromarray(im.clip(0,255).astype('uint8')).save(f'{OUT}/{name}.jpg',quality=80,optimize=False)
    Image.fromarray(im.clip(0,255).astype('uint8')).resize((320,85),Image.LANCZOS).save(f'{OUT}/{name}_s.jpg',quality=78)
R=ridge
def pines(p,rng,b,n,lo,hi): [p.pine(x,b+rng.uniform(-6,12),rng.uniform(lo,hi)) for x in rng.uniform(0,W,n)]
def volcano(p,rng): p.land(R(rng,250,16,.6)); p.poly([(620,330),(800,140),(850,96),(872,104),(905,98),(930,108),(975,150),(1190,330)])
def forge(p,rng):
    p.land(R(rng,275,12,.6)); [p.tower(x,280,w,h,0,True) for x,w,h in((760,64,95),(850,44,150),(930,80,115),(1040,50,165),(1120,60,90))]; p.poly([(700,300),(700,225),(1170,225),(1170,300)])
def crypt(p,rng):
    p.land(R(rng,268,10,.6)); [p.tower(x,272,w,h,r) for x,w,h,r in((700,30,90,1.8),(760,46,130,1.7),(840,36,185,2.2),(905,64,120,1.4),(985,34,165,2.3),(1050,44,105,1.7))]; p.poly([(690,300),(690,215),(1060,215),(1060,300)])
def graves(p,rng):
    p.land(R(rng,306,7,.6))
    for x in rng.uniform(300,W,17): h=rng.uniform(16,30); p.c.arc(x,306-h,8,math.pi,0); p.c.line_to(x+8,325); p.c.line_to(x-8,325); p.c.fill()
    for x in (420,1210): 
        for a in range(9): p.c.set_line_width(5-a*.5); p.c.move_to(x,318-a*13); p.c.curve_to(x+(-1)**a*14,300-a*13,x+(-1)**a*30,285-a*14,x+(-1)**a*(44-a*2),262-a*14); p.c.stroke()
        p.spike(x,315,150,7,6)
def keep(p,rng):
    p.land(R(rng,262,12,.6)); [p.tower(x,268,w,h,r,b) for x,w,h,r,b in((720,56,80,0,True),(830,40,140,1.5,False),(930,90,110,0,True),(1040,42,150,1.5,False),(1130,58,75,0,True))]; p.poly([(720,300),(720,226),(1130,226),(1130,300)])
def arcane(p,rng):
    p.land(R(rng,282,8,.5))
    for x,w,h in((690,26,110),(760,34,170),(840,30,130),(915,48,215),(995,30,150),(1065,36,190),(1140,24,120)): p.tower(x,285,w,h,2.3); p.c.arc(x,285-h-w*3.2,3.5,0,7); p.c.fill()
def ruins(p,rng):
    p.land(R(rng,292,7,.6)); p.arch(800,296,120,150); p.arch(960,296,120,150); p.arch(1120,296,120,130)
    [p.column(x,296,22,h,b) for x,h,b in((700,120,True),(620,80,True),(1210,150,False),(520,50,True))]
def temple(p,rng):
    p.land(R(rng,290,6,.5)); [p.poly([(910-w,290-i*26),(910-w+14,264-i*26),(910+w-14,264-i*26),(910+w,290-i*26)]) for i,w in enumerate((240,196,152,108,64))]; p.poly([(872,165),(872,128),(860,128),(910,104),(960,128),(948,128),(948,165)])
def dunes(p,rng): p.land(R(rng,304,14,.35))
def palis(p,rng):
    p.land(R(rng,284,10,.6)); [p.spike(x,292,rng.uniform(58,86),8,rng.uniform(-6,6)) for x in range(640,1200,15)]
    for x in(740,920,1100): p.poly([(x-46,300),(x-34,190),(x+34,190),(x+46,300)]); p.poly([(x-58,196),(x,140),(x+58,196)]); p.spike(x-34,180,46,5,-14); p.spike(x+34,180,46,5,14)
def cavetop(p,rng):
    p.poly([(0,0)]+[(i,30+22*math.sin(i/90)+rng.uniform(0,12)) for i in range(0,W+20,20)]+[(W,0)])
    for x in rng.uniform(0,W,46): h=rng.uniform(26,120); w=rng.uniform(6,18); p.poly([(x-w,16),(x+rng.uniform(-3,3),30+h),(x+w,16)])
def cavefloor(p,rng): p.land(R(rng,296,9,.6)); [p.spike(x,312,rng.uniform(20,86),rng.uniform(8,20)) for x in rng.uniform(0,W,28)]
def crystals(p,rng):
    for x in rng.uniform(560,1220,22): h=rng.uniform(40,130); a=rng.uniform(-24,24); w=rng.uniform(6,15); p.poly([(x-w,310),(x-w+a*.8,310-h*.82),(x+a,310-h),(x+w+a*.8,310-h*.78),(x+w,310)])
def oaks(p,rng):
    p.land(R(rng,304,8,.6)); c=p.c
    for x,w in((60,58),(330,30),(620,40),(1030,52),(1235,74)): # trunks of giant trees, higher than the picture
        c.move_to(x-w*1.7,330); c.curve_to(x-w*.7,300,x-w*.55,240,x-w*.46,120); c.line_to(x-w*.6,-5); c.line_to(x+w*.55,-5); c.line_to(x+w*.44,120); c.curve_to(x+w*.55,240,x+w*.8,300,x+w*1.8,330); c.fill()
        for k in(-1,1): c.set_line_width(w*.2); c.move_to(x+k*w*.3,110); c.curve_to(x+k*w*1.2,70,x+k*w*1.6,50,x+k*w*2.6,rng.uniform(5,40)); c.stroke()
    for x in np.arange(0,W,26): c.arc(x,rng.uniform(-14,6),rng.uniform(16,34),0,7); c.fill()
def ship(p,rng):
    p.land(R(rng,306,5,.6)); p.poly([(780,300),(750,246),(790,256),(1010,262),(1080,232),(1052,302)]); 
    p.c.set_line_width(6); [(p.c.move_to(x,262),p.c.line_to(x+l,120+o),p.c.stroke()) for x,l,o in((850,-14,0),(940,-20,-16),(1010,-10,18))]; p.c.set_line_width(3); [(p.c.move_to(x-44,y+10),p.c.line_to(x+44,y-4),p.c.stroke()) for x,y in((842,160),(930,140),(1006,176))]
far=lambda b,a: (lambda p,rng: p.land(R(rng,b,a,.62)))
wood=lambda b,n,lo,hi: (lambda p,rng:(p.land(R(rng,b,8,.6)),pines(p,rng,b,n,lo,hi)))
S={
'fire':(3,((26,10,12),(110,34,16),(228,104,30)),(885,120,210,(255,120,40),0),[((92,34,24),far(214,30)),((62,24,20),volcano),((34,15,14),forge),((15,8,8),cavefloor)],(170,62,24),(255,150,50)),
'crypt':(5,((10,18,24),(26,52,54),(92,122,92)),(1010,84,170,(150,215,160),30),[((36,62,62),far(222,22)),((22,38,40),crypt),((9,16,17),graves)],(86,130,104),(120,230,150)),
'keep':(8,((18,22,42),(60,56,86),(196,132,96)),(560,196,250,(255,176,110),0),[((74,66,88),far(206,34)),((44,40,56),keep),((18,18,26),wood(300,34,40,92))],(150,112,110),None),
'arcane':(11,((22,12,52),(74,36,122),(206,124,190)),(915,90,230,(200,140,255),0),[((74,46,120),far(236,20)),((42,26,78),arcane),((16,10,34),far(306,8))],(150,92,190),(220,170,255)),
'ruins':(13,((8,24,40),(24,66,88),(112,150,142)),(960,96,190,(170,225,235),34),[((34,72,84),far(214,26)),((20,44,54),wood(262,40,46,100)),((10,22,28),ruins)],(104,160,160),(170,240,230)),
'forest':(17,((8,28,26),(26,76,58),(150,176,104)),(880,130,230,(220,240,150),0),[((44,86,66),wood(232,46,50,110)),((24,52,40),wood(268,30,70,140)),((9,20,16),oaks)],(120,160,104),(210,250,150)),
'snow':(19,((30,50,82),(104,136,172),(224,214,210)),(1040,90,220,(255,232,206),0),[((142,164,192),far(186,52)),((92,114,146),far(232,30)),((38,54,74),wood(292,44,44,104))],(196,208,222),(255,255,255)),
'desert':(23,((62,52,78),(206,132,78),(250,206,130)),(910,150,240,(255,216,130),42),[((178,112,76),far(236,16)),((110,64,46),temple),((58,34,28),dunes)],(236,176,112),None),
'camp':(29,((40,20,28),(142,60,40),(236,156,82)),(735,168,250,(255,170,84),34),[((130,66,48),far(218,30)),((66,34,30),palis),((26,14,14),dunes)],(196,112,70),(255,170,80)),
'cave':(31,((8,10,22),(24,38,66),(56,96,124)),(900,230,210,(90,190,235),0),[((34,58,84),far(238,16)),((58,128,166),crystals),((14,20,32),cavefloor),((8,11,20),cavetop)],(56,110,150),(130,220,255)),
'sea':(37,((6,26,42),(14,78,96),(96,170,156)),(900,10,300,(150,240,220),0),[((22,82,94),far(236,18)),((14,50,62),ship),((6,22,30),cavefloor)],(70,160,150),(180,255,235)),
}
os.makedirs(OUT,exist_ok=True)
for k,v in S.items(): paint(k,*v)
