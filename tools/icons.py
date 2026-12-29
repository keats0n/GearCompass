#!/usr/bin/env python3
"""Which picture every item has, for what the item data does not cover: quest items, letters, heads, keys, food.
usage: icons.py <kb dir with forever-db> ; reads data/icons.json.gz and data/gear.json.gz, writes data/itemicons.json.gz"""
import sys,os,re,json,gzip
KB=sys.argv[1]; D=os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))),'data')
rd=lambda n:json.load(gzip.open(os.path.join(D,n+'.json.gz')))
gear,names=rd('gear'),rd('icons'); have={i for k in('items','ritems','materials') for i,x in gear[k].items() if x.get('ic')}
s=open(os.path.join(KB,'forever-db/ForeverDB/ForeverDB.lua'),encoding='utf-8').read(); out={}
for part in re.findall(r'local t = D\.item\n(.*?)\nend\)',s,re.S): # t[id]={name,quality,level,item level,class,subclass,slot,icon,...}
    for m in re.finditer(r'^t\[(\d+)\]=\{"(?:\\.|[^"\\])*"((?:,(?:nil|-?\d+))*)',part,re.M):
        f=m[2].split(',')[1:]
        if len(f)>=7 and f[6] in names and m[1] not in have: out[m[1]]=int(f[6])
# what forever-db has no picture for, looked up on Wowhead
byname={v:int(k) for k,v in names.items()}
for i,n in {262890:'inv_misc_note_02',6212:'inv_misc_head_troll_01',17684:'inv_jewelry_talisman_07',10454:'inv_stone_03',6181:'inv_misc_bone_humanskull_01',279519:'ability_druid_forceofnature',17413:'inv_misc_book_09'}.items():
    if str(i) not in have: out.setdefault(str(i),byname[n])
b=json.dumps(out,separators=(',',':')).encode(); open(os.path.join(D,'itemicons.json.gz'),'wb').write(gzip.compress(b,9,mtime=0))
print(len(out),'items',len(gzip.compress(b,9)),'bytes')
