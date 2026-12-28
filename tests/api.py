"""Checks every function of the game the addon calls against the list the Forever client itself exports.
usage: python3 tests/api.py <api.json>   (docs/api.json of a WoW: Forever API export)"""
import json,re,sys,os,glob
HERE=os.path.dirname(os.path.abspath(__file__)); d=json.load(open(sys.argv[1])); G=d['globals']
methods={f['name'] for s in d['systems'] for f in s.get('functions',[])}|{'New'}
for k,v in G.items():
    if isinstance(v,list): methods|=set(v)
LUA=set('and break do else elseif end false for function if in local nil not or repeat return then true until while assert error getmetatable setmetatable ipairs pairs next pcall print rawget rawset select tonumber tostring type unpack xpcall math string table coroutine bit self _G'.split())
own={}; bad=[]
src={os.path.basename(p):re.sub(r'--\[\[.*?\]\]|--[^\n]*','',open(p,encoding='utf-8').read(),flags=re.S) for p in glob.glob(HERE+'/../addon/GearCompass/*.lua') if os.path.basename(p) not in('Data.lua','ItemIndex.lua','AppData.lua')}
strip=lambda s:re.sub(r'"(?:\\.|[^"\\\n])*"','""',s)
defs=set(re.findall(r'function\s+[\w.]*[.:](\w+)',' '.join(src.values())))|set(re.findall(r'\bns\.(\w+)\s*=',' '.join(src.values())))|set(re.findall(r'[\w\]]\.(\w+)\s*=\s*function',' '.join(src.values())))
STR='format gsub match gmatch sub byte lower upper find rep len'.split()
for n,s in src.items():
    t=strip(s); loc=set()
    for m in re.findall(r'\blocal\s+(?:function\s+)?([\w\s,]+?)(?:=|\(|\n|$|\bend\b)',t): loc|=set(re.findall(r'\w+',m))
    for m in re.findall(r'function[^(]*\(([^)]*)\)',t): loc|=set(re.findall(r'\w+',m))
    for m in re.findall(r'\bfor\s+([\w\s,]+?)\s+(?:in|=)',t): loc|=set(re.findall(r'\w+',m))
    for a,b in re.findall(r'\b(C_\w+)\.(\w+)',t):
        if a not in G: bad.append((n,a,'no such table'))
        elif isinstance(G[a],list) and b not in G[a]: bad.append((n,a+'.'+b,'no such function'))
    for a in set(re.findall(r'(?<![\w.:"])([A-Za-z_]\w*)\s*(?=\()',t))|set(re.findall(r'\btry\((\w+)\s*[,)]',t)):
        if a not in LUA and a not in loc and a not in G and not re.search(r'function\s+'+a+r'\b',' '.join(src.values())): bad.append((n,a,'no such global'))
    for a in set(re.findall(r'[\w\])]:(\w+)\s*[({"]',t)):
        if a not in methods and a not in defs and a not in STR: bad.append((n,':'+a,'no such method'))
    for e in set(re.findall(r'\bon\.([A-Z][A-Z_]+)\b|"([A-Z]+_[A-Z_]+)"',s)):
        own.setdefault(''.join(e),n)
for x in sorted(set(bad)): print('%-14s %-44s %s'%x)
ev=json.dumps(d['systems']); print('events the export does not know:',[e for e in own if e not in ev and not e.startswith(('ITEM_MOD','ANCHOR'))][:30])
print(len(src),'files,',len(set(bad)),'findings, client build',d['meta'].get('build') or d['meta'])
