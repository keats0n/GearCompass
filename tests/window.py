# The live map opens with the dungeon and goes with it. Usage: window.py <log file> <strip file> [url]   (a served app, see e2e.py --serve)
import sys,time,os
from playwright.sync_api import sync_playwright
LOG,STRIP=sys.argv[1:3]; U=sys.argv[3] if len(sys.argv)>3 else 'http://127.0.0.1:47999/'
bad=0
def ok(c,w):
    global bad; bad+=not c; print('ok  ' if c else 'BAD ',w)
def log(*l):
    t=time.localtime(); z=-time.timezone/3600+t.tm_isdst; s=time.strftime('%-m/%-d/%Y %H:%M:%S.900',t)+('%+g'%z)
    open(LOG,'a').write(''.join(s+'  '+x+'\n' for x in l))
IN='ZONE_CHANGE,329,"Stratholme",1'; OUT='ZONE_CHANGE,1,"Kalimdor",0'
if os.path.exists(STRIP): os.rename(STRIP,STRIP+'.off')
time.sleep(12); log(OUT); time.sleep(2)
with sync_playwright() as p:
    b=p.chromium.launch(); err=[]; pg=b.new_page(viewport={'width':1440,'height':900}); pg.on('pageerror',lambda e:err.append(str(e)))
    def app(r): r.fulfill(body=open(os.path.dirname(os.path.abspath(__file__))+'/../web/app.js',encoding='utf-8').read().replace('load().then(async','window.GC={go,open,live(k){liveKey=k;return go("live")},at:()=>[view,at,liveKey,sel,instKey]};load().then(async'),content_type='text/javascript')
    pg.route('**/app.js',app); at=lambda:pg.evaluate('GC.at()')
    def go(js): pg.evaluate('async()=>{await ('+js+')}'); pg.wait_for_timeout(300)
    def into(): time.sleep(1.1); log(IN); pg.wait_for_timeout(2300)
    def out(): time.sleep(1.1); log(OUT); pg.wait_for_timeout(2300)
    pg.goto(U); pg.wait_for_timeout(1300); ok(at()[0]=='home','starts at home')
    into(); ok(at()[0]=='live' and pg.locator('.lmap').count()==1,'in: the map opens'); out(); ok(at()[:2]==['home',0],'out: back to the start page')
    go('GC.open(12640)'); was=at(); into(); ok(at()[0]=='live','from an item'); out(); ok(at()==was,'back to the item')
    into(); go('GC.go("character")'); go('GC.go("live")'); ok(at()[1]==was[1]+3,'moving around inside'); out(); ok(at()==was,'still back to the item')
    into(); go('GC.go("character")'); out(); ok(at()[0]=='character','someone reading another page is left alone')
    go('GC.live("Scholomance")'); into(); ok(at()[0]=='live' and at()[2] is None,'the map of another dungeon gives way'); out(); ok(at()[2]=='Scholomance','and comes back')
    go('GC.live(null)'); into(); out(); ok(at()[0]=='live','a map opened by hand stays'); pg.screenshot(path='/tmp/w_wait.png')
    go('GC.go("home")'); pg.locator('input').first.click(); pg.keyboard.type('tru'); into(); ok(at()[0]!='live','typing is not interrupted'); pg.evaluate('document.activeElement.blur()'); pg.wait_for_timeout(2600); ok(at()[0]=='live','but then the map comes')
    pg2=b.new_page(); pg2.route('**/app.js',app); pg2.goto(U); pg2.wait_for_timeout(1800); ok(pg2.evaluate('GC.at()')[0]=='live','app started inside a dungeon: the map is there'); pg2.close(); out()
    go('GC.go("settings")'); pg.wait_for_timeout(300); pg.screenshot(path='/tmp/w_set.png',full_page=True)
    pg.evaluate("fetch('/api/settings',{method:'POST',headers:{'X-GearCompass':'1','Content-Type':'application/json'},body:JSON.stringify({auto:false})})"); pg.wait_for_timeout(500); into(); ok(at()[0]=='settings','switched off: nothing opens'); out()
    pg.evaluate("fetch('/api/settings',{method:'POST',headers:{'X-GearCompass':'1','Content-Type':'application/json'},body:JSON.stringify({auto:true})})"); pg.wait_for_timeout(300)
    # a window of its own: the app stays where it is, and the window goes with the dungeon
    say=lambda **k: pg.evaluate("b=>fetch('/api/settings',{method:'POST',headers:{'X-GearCompass':'1','Content-Type':'application/json'},body:JSON.stringify(b)})",k); say(popout=True); go('GC.go("home")')
    c=b.new_context(viewport={'width':1360,'height':860}); p3=c.new_page(); p3.route('**/app.js',app); p3.evaluate('u=>location.replace(u)',U+'live?auto'); p3.wait_for_timeout(1800); ok(p3.evaluate('document.documentElement.classList.contains("solo")') and p3.locator('.tabs').is_hidden(),'the popout shows nothing but the map')
    into(); ok(at()[0]=='home' and p3.locator('.lmap').count()==1,'popout: the map is there, the app stays on its page'); p3.screenshot(path='/tmp/w_pop.png')
    r=pg.evaluate("fetch('/api/popout',{method:'POST',headers:{'X-GearCompass':'1','Content-Type':'application/json'},body:'{}'}).then(r=>r.json())"); ok(r.get('error')=='open','no second one')
    time.sleep(1.1); log(OUT); pg.wait_for_timeout(5000); ok(p3.is_closed(),'and it closes on leaving'); say(popout=False)
    ok(not err,'no errors '+str(err[:3])); b.close()
if os.path.exists(STRIP+'.off'): os.rename(STRIP+'.off',STRIP)
print('ALL OK' if not bad else f'{bad} BAD'); sys.exit(bad>0)
