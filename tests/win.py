from playwright.sync_api import sync_playwright
import re,urllib.request,json
U='http://127.0.0.1:47826/'
def st(p):
    try: r=urllib.request.urlopen(U+p); b=r.read(); return r.status,len(b),r.headers.get('Content-Type')
    except Exception as e: return str(e)
for p in ['icon/2770','icon/14256','map/361?de','map/361?en','map/16?de','map/616?de','map/16593?de','map/16591?de','map/16651?de','map/33?de']+['slot/'+x for x in 'head neck shoulder chest wrists hands waist legs feet finger trinket mainhand ranged'.split()]: print(p,st(p))
print(json.loads(urllib.request.urlopen(U+'api/tip?id=12640&lang=de').read()).get('wowhead','KEIN TOOLTIP')[:120])
s=json.loads(urllib.request.urlopen(U+'api/state').read()); print({k:s[k] for k in('wowDir','version','addon','dataErr','loading','repo')})
with sync_playwright() as p:
    b=p.chromium.launch(channel='msedge'); pg=b.new_page(viewport={'width':1400,'height':900},locale='de-DE'); err=[]; pg.on('pageerror',lambda e:err.append(str(e))); pg.goto(U); pg.wait_for_timeout(1500)
    pg.get_by_role('button',name='DE',exact=True).click(); pg.wait_for_timeout(500); pg.screenshot(path='out/1home.png')
    r=pg.evaluate("fetch('/api/install',{method:'POST',headers:{'X-GearCompass':'1'},body:'{}'}).then(r=>r.json())"); print('install',r)
    def go(q,x):
        pg.locator('.find input').fill(q); pg.wait_for_timeout(700); pg.locator('.hit button.row',has_text=re.compile('^'+x)).first.click(); pg.wait_for_timeout(5000)
    pg.get_by_role('button',name='BiS-Listen').click(); pg.wait_for_timeout(6000); pg.locator('.slots button').nth(2).click(); pg.wait_for_timeout(1500); pg.screenshot(path='out/6bis.png')
    pg.locator('.ico:visible').nth(1).hover(); pg.wait_for_timeout(3000); pg.screenshot(path='out/7tip.png')
    go('lebende krone','Lebende Krone'); pg.mouse.move(700,880); pg.wait_for_timeout(1000); pg.screenshot(path='out/8crown.png',full_page=True)
    print('Fehler',err)
