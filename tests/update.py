"""Updates a running app from a stand-in for GitHub: old version -> check -> one click -> new version on the same port."""
import subprocess, os, json, time, shutil, hashlib, threading, http.server, urllib.request, functools, sys
R=os.path.dirname(os.path.dirname(os.path.abspath(__file__))); T='/tmp/gcupd'; shutil.rmtree(T,ignore_errors=True); os.makedirs(T+'/app')
W=T+'/web/me/GearCompass/releases'; os.makedirs(W+'/latest/download'); os.makedirs(W+'/download/v9.0.0')
src=T+'/src'; shutil.copytree(R,src); F='-X main.githubBase=http://127.0.0.1:48555/ -X main.rawBase=http://127.0.0.1:48555/raw/ -X main.repo=me/GearCompass'
subprocess.check_call(['go','build','-ldflags',F,'-o',T+'/app/GearCompass',R],cwd=R)
open(src+'/version.txt','w').write('9.0.0'); subprocess.check_call(['go','build','-ldflags',F,'-o',W+'/download/v9.0.0/GearCompass.exe','.'],cwd=src)
b=open(W+'/download/v9.0.0/GearCompass.exe','rb').read()
def latest(sha): json.dump({'version':'9.0.0','sha256':sha,'notes':{'de':'Neu','en':'New'}},open(W+'/latest/download/latest.json','w'))
class H(http.server.SimpleHTTPRequestHandler):
    slow=0
    def log_message(*a): pass
    def do_GET(s):
        if s.path.endswith('.exe'): time.sleep(H.slow)
        super().do_GET()
s=http.server.ThreadingHTTPServer(('127.0.0.1',48555),functools.partial(H,directory=T+'/web')); threading.Thread(target=s.serve_forever,daemon=True).start()
U='http://127.0.0.1:48556/api/'
def get(): return json.load(urllib.request.urlopen(U+'state',timeout=3))
def post(p): urllib.request.urlopen(urllib.request.Request(U+p,b'{}',{'X-GearCompass':'1'}),timeout=3)
def wait(f,n=80):
    for _ in range(n):
        try:
            x=get()
            if f(x): return x
        except Exception: pass
        time.sleep(.25)
    raise SystemExit('FAIL timeout')
latest('0'*64)
subprocess.Popen([T+'/app/GearCompass','-no-window','-dir',T+'/cfg','-port','48556'])
x=wait(lambda x:x['update']); old=x['version']; print('ok   offers',x['update']['version'],'to',old)
post('update'); x=wait(lambda x:x['updErr']); assert get()['version']==old and 'checksum' in x['updErr']; print('ok   refuses a file with the wrong checksum')
latest(hashlib.sha256(b).hexdigest()); post('check'); time.sleep(1); post('update')
x=wait(lambda x:x['version']=='9.0.0'); print('ok   one click later the new version runs on the same port'); assert not x['update']
time.sleep(4); print('ok   files:',sorted(os.listdir(T+'/app'))); assert os.listdir(T+'/app')==['GearCompass']
subprocess.Popen([T+'/app/GearCompass','-no-window','-dir',T+'/cfg','-port','48556']).wait(10); assert get()['version']=='9.0.0'; print('ok   a second start does not open a second app')
post('quit'); time.sleep(1)
# the window is closed while the update still loads: it gets finished, and nothing stays behind
os.makedirs(T+'/bin'); open(T+'/bin/xdg-open','w').write('#!/bin/sh\n'); os.chmod(T+'/bin/xdg-open',0o755)
subprocess.check_call(['go','build','-ldflags',F,'-o',T+'/app/GearCompass',R],cwd=R); H.slow=7
def running():
    l=[]
    for i in os.listdir('/proc'):
        try: l+=[i] if i.isdigit() and os.readlink(f'/proc/{i}/exe').startswith(T+'/app/') else []
        except OSError: pass
    return l
for closes in(True,False):
    p=subprocess.Popen([T+'/app/GearCompass','-dir',T+'/cfg','-port','48556'],env={**os.environ,'PATH':T+'/bin:'+os.environ['PATH']})
    time.sleep(1); w=urllib.request.urlopen(U+'events'); x=wait(lambda x:x['update']); post('update'); t=time.time()
    if closes: w.close()
    p.wait(20); assert time.time()-t>6
    if closes:
        time.sleep(1); assert hashlib.sha256(open(T+'/app/GearCompass','rb').read()).digest()==hashlib.sha256(b).digest() and sorted(os.listdir(T+'/app'))==['GearCompass','GearCompass.old'] and not running(); print('ok   closed while it loads: the new version is in place, and nothing keeps running')
        subprocess.check_call(['go','build','-ldflags',F,'-o',T+'/app/GearCompass',R],cwd=R)
    else:
        assert wait(lambda x:x['version']=='9.0.0'); w=urllib.request.urlopen(U+'events'); time.sleep(5); assert get()['version']=='9.0.0'; w.close(); time.sleep(5)
        try: get(); raise SystemExit('FAIL still there')
        except OSError: print('ok   the window stays with the new version, and closing it ends that one too')
print('ALL OK')
