"""The window goes along when somebody else logs in or the interface is loaded again. Usage: python3 tests/switch.py <binary>"""
import sys,os,json,time,shutil,subprocess,urllib.request
from playwright.sync_api import sync_playwright
BIN=sys.argv[1]; T='/tmp/gcswitch'; shutil.rmtree(T,ignore_errors=True); PORT='47997'; U=f'http://127.0.0.1:{PORT}/'
fl=f'{T}/World of Warcraft/_forever_'; svp=f'{fl}/WTF/Account/1#1/SavedVariables'; os.makedirs(svp); os.makedirs(f'{fl}/Interface/AddOns'); os.makedirs(f'{T}/cfg')
json.dump({'wowDir':fl,'lang':'de'},open(f'{T}/cfg/config.json','w'))
bad=0; t0=int(time.time())
def ok(c,w):
    global bad; bad+=not c; print('ok  ' if c else 'BAD ',w)
WHO={'Anna-X':[7,60,13404,-900],'Bert-X':[8,23,943,-800],'Cora-X':[1,40,12640,-700]}
def save(*now):
    for k in now: WHO[k][3]=int(time.time())-t0
    db=''.join(f'["{k}"]={{["name"]="{k[:-2]}",["realm"]="X",["class"]={c},["level"]={l},["faction"]="Horde",["updated"]={t0+u},["equip"]={{}},["list"]={{[{i}]={{["t"]=1}}}},["lists"]={{"{k[:-2]}s Liste"}}}},' for k,(c,l,i,u) in WHO.items())
    open(svp+'/x','w').write('GearCompassDB = {["lastOp"]=0,["chars"]={'+db+'}}\n'); os.replace(svp+'/x',svp+'/GearCompass.lua')
save(); p=subprocess.Popen([BIN,'-no-window','-offline','-dir',f'{T}/cfg','-port',PORT])
try:
    with sync_playwright() as pw:
        b=pw.chromium.launch(); err=[]; pg=b.new_page(viewport={'width':1280,'height':860}); pg.on('pageerror',lambda e:err.append(str(e)))
        for _ in range(50):
            try: urllib.request.urlopen(U+'api/state'); break
            except OSError: time.sleep(.1)
        pg.goto(U); pg.wait_for_timeout(900); box=pg.locator('header.top select'); cur=lambda:box.evaluate('e=>e.value'); toast=lambda:pg.locator('#toast.on').inner_text() if pg.locator('#toast.on').count() else ''
        tab=lambda n:(pg.locator('nav.tabs button',has_text=n).first.click(),pg.wait_for_timeout(500))
        ok(cur()=='Cora-X','starts with the one the game saved last')
        ok(toast()=='','and says nothing about it')
        for page in ('Start','To Get','Dungeons','Quests','Live','BiS','Charakter'):
            to='Anna-X' if cur()!='Anna-X' else 'Bert-X'; tab(page) if pg.locator('nav.tabs button',has_text=page).count() else ok(False,'no page '+page)
            time.sleep(1.05); save(to); pg.wait_for_timeout(1100); ok(cur()==to and toast()=='Gewechselt zu '+to[:-2],f'{page}: goes to {to}, "{toast()}"')
            if page=='Dungeons': pg.screenshot(path='/tmp/switch.png')
        tab('To Get'); box.select_option('Cora-X'); pg.wait_for_timeout(700); ok(cur()=='Cora-X' and 'Coras Liste' in pg.locator('#app').inner_text(),'by hand to another')
        time.sleep(1.2); save(); pg.wait_for_timeout(900); ok(cur()=='Cora-X','stays there while nothing happens in the game')
        pg.evaluate("fetch('/api/settings',{method:'POST',headers:{'X-GearCompass':'1','Content-Type':'application/json'},body:JSON.stringify({theme:'folio'})})"); pg.wait_for_timeout(500); ok(cur()=='Cora-X','also when a setting is changed')
        time.sleep(1.05); save('Anna-X'); pg.wait_for_timeout(1000); ok(cur()=='Anna-X' and 'Annas Liste' in pg.locator('#app').inner_text() and 'Coras Liste' not in pg.locator('#app').inner_text(),'a reload brings it back, with the lists')
        time.sleep(1.05); save('Anna-X'); pg.wait_for_timeout(1000); ok(cur()=='Anna-X' and toast()=='Neuer Stand aus dem Spiel','the same one again: just new data')
        p2=b.new_page(); p2.on('pageerror',lambda e:err.append(str(e))); p2.goto(U); p2.wait_for_timeout(800); ok(p2.locator('header.top select').evaluate('e=>e.value')=='Anna-X','a new window starts with who is playing')
        time.sleep(1.05); save('Bert-X'); pg.wait_for_timeout(1200); ok(cur()=='Bert-X' and p2.locator('header.top select').evaluate('e=>e.value')=='Bert-X','all windows go along')
        tab('BiS'); pg.wait_for_timeout(300); ok('Magier' in pg.locator('main').inner_text(),'the BiS list is that of the class'); pg.screenshot(path='/tmp/switch2.png')
        time.sleep(1.05); save('Anna-X'); pg.wait_for_timeout(1000); tab('Charakter'); m=pg.locator('main h2.more button.linkish'); ok(m.count()==1,'from the character to the BiS list'); m.click(); pg.wait_for_timeout(500); sh=pg.locator('main').inner_text(); time.sleep(1.05); save('Bert-X'); pg.wait_for_timeout(1200); x=pg.locator('main').inner_text(); ok(cur()=='Bert-X' and 'Verstärk' in sh and 'Verstärk' not in x and 'Feuer' in x,'and that goes along too')
        tab('To Get'); pg.get_by_text('Neue Liste').first.click(); pg.wait_for_timeout(300); ok(pg.locator('dialog.ask').count()==1,'a question is open'); time.sleep(1.05); save('Anna-X'); pg.wait_for_timeout(1200); ok(cur()=='Anna-X' and pg.locator('dialog.ask').count()==0,'and closes, so that the answer does not go to somebody else')
        pg.goto(U); pg.wait_for_timeout(700); ok(cur()=='Anna-X','loaded again it is still there')
        ok(not err,'no errors '+str(err[:3])); b.close()
finally: p.kill()
print('ALL OK' if not bad else f'{bad} BAD'); sys.exit(bad>0)
