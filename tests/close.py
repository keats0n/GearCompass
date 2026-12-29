"""The app goes with its last window, and only then. Needs Playwright.
usage: python3 tests/close.py <app binary>"""
import os,sys,time,shutil,subprocess,urllib.request
from playwright.sync_api import sync_playwright
BIN=sys.argv[1]; T='/tmp/gcclose'; shutil.rmtree(T,ignore_errors=True); os.makedirs(T+'/bin'); PORT='48557'; U=f'http://127.0.0.1:{PORT}/'
# a stand-in for the browser: it only writes down what it was asked to open
open(T+'/bin/xdg-open','w').write(f'#!/bin/sh\necho "$1" >> {T}/opened\n'); os.chmod(T+'/bin/xdg-open',0o755)
env={**os.environ,'PATH':T+'/bin:'+os.environ['PATH']}
start=lambda:subprocess.Popen([BIN,'-offline','-dir',T+'/cfg','-port',PORT],env=env)
opened=lambda:len(open(T+'/opened').read().split()) if os.path.exists(T+'/opened') else 0
def ok(c,m):
    print('ok  ' if c else 'FAIL',m,flush=True)
    if not c: subprocess.run(['pkill','-f',T+'/cfg']); sys.exit(1)
def up():
    try: return urllib.request.urlopen(U+'api/ping',timeout=1).status==200
    except OSError: return False
def ready():
    for _ in range(60):
        if up(): return True
        time.sleep(.1)
def gone(p,n): # seconds until it is gone, without asking it anything
    t=time.time()
    while time.time()-t<n:
        if p.poll() is not None: return time.time()-t
        time.sleep(.05)
with sync_playwright() as pw:
    b=pw.chromium.launch(); page=lambda q='':(lambda g:(g.goto(U+q),g.wait_for_timeout(900),g)[2])(b.new_page())
    p=start(); ok(ready(),'starts'); time.sleep(6); ok(p.poll() is None and opened()==1,'waits for the browser to open its window')
    g=page(); time.sleep(5); ok(p.poll() is None,'stays while the window is open')
    c=g.context.new_cdp_session(g)
    for slow in(1,1,6,20):
        c.send('Emulation.setCPUThrottlingRate',{'rate':slow}); g.reload(); time.sleep(.4)
    g.wait_for_timeout(4500); ok(p.poll() is None,'loading the page again is not closing it, on a slow computer neither')
    g.close(); s=gone(p,12); ok(s and 2<s<5,f'the window is closed, and {s and round(s,1)} s later the app is gone')
    p=start(); ready(); g,l=page(),page('live'); g.close(); ok(not gone(p,6),'the live map in a window of its own keeps it running'); l.close(); s=gone(p,12); ok(s and s<5,'and it goes with that one')
    p=start(); ready(); g=page(); g.close(); time.sleep(.5); n=opened(); q=start(); ok(gone(q,8) is not None and opened()==n+1 and not gone(p,7),'started again right after closing: it stays and waits for the new window')
    g=page(); g.close(); s=gone(p,12); ok(s and s<5,'and goes with it again')
    for d in(2.7,2.85,2.95,3.05,3.15,3.3,3.6): # at the very moment it goes
        p=start(); ready(); g=page(); g.close(); time.sleep(d); n=opened(); q=start(); time.sleep(4.5)
        alive=[x for x in(p,q) if x.poll() is None]; ok(up() and len(alive)==1 and opened()==n+1,f'started again {d} s after closing: exactly one app and one window ({"the same" if alive and alive[0] is p else "a new one"})')
        g=page(); g.close(); s=gone(alive[0],12); ok(s and s<5,'  and it goes')
print('ALL OK')
