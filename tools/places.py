#!/usr/bin/env python3
"""Holds the places of the bosses on our maps against the spawns of classic-db and names those far apart.
usage: places.py <classic-db> [yards]"""
import sys, os, re, json, gzip, math, glob
OUT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
load = lambda n: json.load(gzip.open(f'{OUT}/data/{n}.json.gz'))
far = float(sys.argv[2]) if len(sys.argv) > 2 else 60
guide, loot, spawn = load('guide')['inst'], load('loot'), {}
for line in gzip.open(glob.glob(sys.argv[1] + '/Full_DB/*.sql.gz')[0], 'rt', encoding='utf-8', errors='replace'):
    if line.startswith('INSERT INTO `creature` '):
        for m in re.finditer(r'\((\d+),(\d+),(\d+),\d+,([-\d.]+),([-\d.]+),[-\d.]+,[-\d.]+,\d+,\d+,[-\d.]+,(\d+)\)', line):
            spawn.setdefault(int(m[2]), []).append((int(m[3]), float(m[4]), float(m[5]), int(m[6])))
n = 0
for I in loot['instances']:
    g = guide[I['name']]
    for b in I['bosses']:
        s = next((s for s in g['stops'] if b.get('encounter') in s['e'] or s['n'].lower() == b['name'].lower()), None)
        w = s and next(f for f in g['floors'] if f['id'] == s['f']).get('w')
        at = [p for c in b.get('creatures', []) for p in spawn.get(c, []) if p[0] == I['map']]
        if not w or not at:
            continue
        n += 1
        x, y = w[2] - s['y'] * (w[2] - w[0]), w[3] - s['x'] * (w[3] - w[1])
        p = min(at, key=lambda p: math.hypot(x - p[1], y - p[2]))
        d = math.hypot(x - p[1], y - p[2])
        if d > far:
            print(f"{d:4.0f} yards  {I['name']}, {b['name']} ({['stands', 'wanders', 'walks a way'][p[3]]}): map {s['x']}, {s['y']}, spawn {(w[3] - p[2]) / (w[3] - w[1]):.4f}, {(w[2] - p[1]) / (w[2] - w[0]):.4f}")
print(n, 'bosses compared')
