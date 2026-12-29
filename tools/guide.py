#!/usr/bin/env python3
"""Builds data/guide.json.gz: maps, routes, rooms and pictures of the dungeons, and all about the quests. Sources are read as text, nothing of them is run.
usage: guide.py <kb> <ForeverDungeonRoutes> <classic-db>
 kb: see prep.py (QuestieDB in qdb, wow-listfile in lfdata)
 ForeverDungeonRoutes: github.com/Checkov23/ForeverDungeonRoutes (GPL-3.0-or-later). Routes, rooms, places of the
   bosses, and which picture files of the game make up a map. Not used: the maps by Santiago Reyes.
 classic-db: github.com/cmangos/classic-db (GPL-3.0). Which model a creature has."""
import sys, os, re, json, gzip, math, collections
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from luadata import tables, Reader
KB, FDR, CDB = sys.argv[1:4]
OUT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
R = FDR + '/ForeverDungeonRoutes/Data/'
load = lambda n: json.load(gzip.open(f'{OUT}/data/{n}.json.gz'))
gear, loot, qd, farm, de = load('gear'), load('loot'), load('quests'), load('farm'), load('de')
W, H = 1002, 668  # a map of the game
r4 = lambda x: round(x, 4)

# ------------------------------------------------------------------ dungeons
dungeons = {d['key']: d for d in tables(R + 'Dungeons.lua', 'DR.Dungeons')['']}
floors = tables(R + 'Floors.lua', 'DR.Floors')['']
pictures = tables(R + 'Pictures.lua', 'DR.Floors')
mini = tables(R + 'Minimaps.lua', 'DR.MinimapArt')['']
north = tables(R + 'Minimaps.lua', 'DR.MinimapArtNorth')['']
routes = tables(R + 'DefaultRoutes.lua', 'DR.DefaultRoutes')
rooms = tables(R + 'Rooms.lua', 'DR.Rooms')['']
rooms.update(tables(R + 'Pictures.lua', 'DR.Rooms'))
KEY = {'Ragefire Chasm': 'ragefire', 'Hall of Thanes': 'hallofthanes', 'Ruins of Lordaeron': 'ruinsoflordaeron', 'Wailing Caverns': 'wailingcaverns', 'Deadmines': 'deadmines',
       'Shadowfang Keep': 'shadowfang', 'Blackfathom Deeps': 'blackfathom', 'Stormwind Stockades': 'stockade', 'Excavation Site: Wetlands': 'excavationsite', 'City of Dalaran': 'dalaran',
       'Gnomeregan': 'gnomeregan', 'Razorfen Kraul': 'razorfenkraul', 'Scarlet Monastery - Graveyard': 'sm_graveyard', 'Scarlet Monastery - Library': 'sm_library', 'The Drowned City': 'drownedcity',
       'Scarlet Monastery - Armory': 'sm_armory', 'Razorfen Downs': 'razorfendowns', 'Scarlet Monastery - Cathedral': 'sm_cathedral', "Krol'dok Stronghold": 'kroldok', 'Uldaman': 'uldaman',
       "Zul'Farrak": 'zulfarrak', 'Maraudon': 'maraudon', 'Alcaz Prison': 'alcazprison', 'Sunken Temple': 'sunkentemple', 'Blackrock Depths': 'blackrockdepths', 'Dire Maul (East)': 'diremaul_east',
       'Blackmaw Hold': 'blackmawhold', 'Lower Blackrock Spire': 'lowerblackrock', 'Dire Maul (North)': 'diremaul_north', 'Dire Maul (West)': 'diremaul_west', 'Scholomance': 'scholomance',
       'Stratholme (Main Gate)': 'stratholme', 'Stratholme (Service Gate)': 'stratholme', "The Shaper's Terrace": 'shapersterrace', 'Upper Blackrock Spire': 'upperblackrock',
       'Hyjal Summit': 'hyjalsummit', "Onyxia's Lair": 'onyxia', 'The Barrow Deeps': 'barrowdeeps'}
# the picture the game shows while it loads the dungeon (file names: wow-listfile)
LOAD = {389: 131862, 3065: 7963781, 2999: 7963782, 43: 131882, 36: 131833, 33: 131869, 48: 131823, 34: 131870, 2998: 7963777, 2959: 7963775, 90: 131841, 47: 131865, 189: 131852, 2970: 7963741,
        129: 131864, 3039: 7963780, 70: 131876, 209: 131885, 349: 131850, 2994: 7963734, 109: 131872, 230: 131824, 429: 131835, 2974: 7963784, 229: 131825, 289: 131868, 329: 131871, 3001: 7963783,
        2981: 7963778, 249: 131863, 3052: 7963774}
# the zone with the entrance (area number)
ZONE = {389: 1637, 3065: 1537, 2999: 85, 43: 17, 36: 40, 33: 130, 48: 331, 34: 1519, 2998: 11, 2959: 36, 90: 1, 47: 17, 189: 85, 2970: 33, 129: 17, 3039: 45, 70: 3, 209: 440, 349: 405, 2994: 15, 109: 8,
        230: 51, 429: 357, 2974: 16, 229: 51, 289: 28, 329: 139, 3001: 490, 2981: 616, 249: 15, 3052: 616}


def to_north(fid):
    """Some maps are turned against north. Gives a function from the drawn map to the map with north on top."""
    p, n = pictures.get(fid), north.get(fid)
    if not n:
        return None, None
    a, b, c, d, e, f = p['frame']
    det = a * e - b * d
    x0, y0, x1, y1 = n['world']

    def conv(u, v):
        x, y = (e * (u - c) - b * (v - f)) / det, (a * (v - f) - d * (u - c)) / det
        return (y1 - y) / (y1 - y0), (x1 - x) / (x1 - x0)
    return conv, n


def floor(fid):
    f = floors.get(fid) or pictures[fid]
    conv, n = to_north(fid)
    o = {'id': fid, 'n': f['name'], 'de': f.get('nameDE', f['name'])}
    if n:
        o['w'] = n['world']
        pieces = [n[i] for i in sorted(k for k in n if isinstance(k, int))]
    else:
        if f.get('world'):
            o['w'] = f['world']
        if f.get('tiles'):
            o['t'] = f['tiles']
        pieces = mini.get(fid) or []
    if pieces:
        o['m'] = [[round(x, 4) if isinstance(x, float) else x for x in p] for p in pieces]
    return o, conv or (lambda u, v: (u, v))


# Places that are wrong in the routes, in the coordinates of the world (x north, y west): spawns of classic-db.
# Found by holding all bosses against classic-db (tools/places.py); the others that differ walk about or run off.
MOVED = {('Ragefire Chasm', 'Oggleflint'): (-147.548, 38.7127), ('Maraudon', 'Meshlok the Harvester'): (632.101, -92.409)}

inst, odd = {}, []
for I in loot['instances']:
    key = KEY[I['name']]
    D, route = dungeons[key], routes[key]
    if isinstance(route, list):
        want_route = {'Maraudon': 'default:both', 'Stratholme (Service Gate)': 'default:undead'}.get(I['name'], route[0]['id'])
        route = next(x for x in route if x['id'] == want_route)
    fl, conv = [], {}
    for fid in D['floors']:
        o, conv[fid] = floor(fid)
        fl.append(o)
    paths = []
    for p in route['paths']:
        c, q = conv[p['floor']], p['pts']
        paths.append({'f': p['floor'], 'k': p['kind'], 'p': [r4(z) for i in range(0, len(q), 2) for z in c(q[i], q[i + 1])]})
    ours = {b.get('encounter'): b for b in I['bosses'] if b.get('encounter')}
    stops = []
    for s in route['stops']:
        x, y = conv[s['floor']](s['x'], s['y'])
        e = s.get('encounters') or []
        o = {'f': s['floor'], 'x': r4(x), 'y': r4(y), 'k': s['kind'], 'e': e, 'n': s.get('name') or s.get('title') or '', 'de': s.get('nameDE') or s.get('titleDE') or s.get('name') or s.get('title') or ''}
        if (I['name'], o['n']) in MOVED:
            (wx, wy), w = MOVED[I['name'], o['n']], next(f['w'] for f in fl if f['id'] == s['floor'])
            o['x'], o['y'] = r4((w[3] - wy) / (w[3] - w[1])), r4((w[2] - wx) / (w[2] - w[0]))
        if s.get('note'):
            o['t'], o['td'] = s['note'], s.get('noteDE', s['note'])
        for k in ('optional', 'to', 'target'):
            if s.get(k):
                o[k] = s[k]
        stops.append(o)
    known, named = {e for s in stops for e in s['e']}, {s['n'].lower(): s for s in stops}
    for b in I['bosses']:  # rare ones have no fight of their own in the game's list
        s = named.get(b['name'].lower())
        if s and b.get('encounter') and not s['e']:
            s['e'] = [b['encounter']]
            known.add(b['encounter'])
    miss = [b['name'] for b in I['bosses'] if b['kind'] in ('boss', 'rare') and b.get('encounter') not in known and b['name'].lower() not in named]
    if miss:
        odd.append((I['name'], miss))
    rs = []
    for m in rooms.get(key, []):
        boxes = []
        for fid, u, v, w, h, a in m['boxes']:
            if fid not in conv:
                continue
            co, si, quad = math.cos(a), math.sin(a), []
            for sx, sy in ((-1, -1), (1, -1), (1, 1), (-1, 1)):
                px, py = sx * w / 2, sy * h / 2
                quad += [r4(z) for z in conv[fid](u + (px * co - py * si) / W, v + (px * si + py * co) / H)]
            boxes.append([fid] + quad)
        if boxes:
            rs.append({'n': m['name'], 'de': m.get('nameDE', m['name']), 'b': boxes})
    inst[I['name']] = {'load': LOAD[I['map']], 'zone': ZONE[I['map']], 'floors': fl, 'paths': paths, 'stops': stops, 'rooms': rs}
print('instances', len(inst), 'bosses without a place:', odd)
print('stop kinds', collections.Counter(s['k'] for i in inst.values() for s in i['stops']), 'floors without a picture', [f['id'] for i in inst.values() for f in i['floors'] if 'm' not in f and 't' not in f])
zones = {**gear['zones'], **farm['zones']}
print('zones', {k: (zones.get(str(v)) or qd['zones'].get(str(v)) or {}).get('n') or (qd['zones'].get(str(v)) or {}).get('name') for k, v in ZONE.items()})

# ------------------------------------------------------------------ quests
sys.argv = ['x', KB]
src = open(os.path.join(OUT, 'tools/prep.py'), encoding='utf-8').read()


def questie(name, what):
    s = open(f'{KB}/qdb/data/Forever/{name}.lua', encoding='utf-8').read()
    return Reader(re.search(what + r'\s*=\s*\[\[\s*return\s*(.*?)\]\]', s, re.S)[1], 0).value()


def german(name):
    s = open(f'{KB}/qdb/l10n/Forever/lookup{name}/deDE.lua', encoding='utf-8').read()
    return Reader(re.search(r'loadstring\(\s*\[\[\s*return\s*(.*?)\]\]', s, re.S)[1], 0).value()


def at(t, i):
    """a field of a row; rows without gaps come as lists"""
    if isinstance(t, list):
        return t[i - 1] if len(t) >= i else None
    return t.get(i) if isinstance(t, dict) else None


def seq(t):
    return t if isinstance(t, list) else [t[k] for k in sorted(t)] if isinstance(t, dict) else []


qq, qn, qo, qi = questie('foreverQuestDB', 'questData'), questie('foreverNpcDB', 'npcData'), questie('foreverObjectDB', 'objectData'), questie('foreverItemDB', 'itemData')
dq, dn, dob = german('Quests'), german('Npcs'), german('Objects')
quests = qd['quests']
want = {str(s['id']) for x in ('items', 'recipes', 'ritems', 'materials') for i in gear[x].values() for s in (i.get('src') or []) if isinstance(s, dict) and s.get('t') == 'quest'}
want |= set(quests)
want |= {str(x) for x in (6502, 6602, 4743, 5505, 5511, 92458, 96984, 97252)} | set(gear['quests'])
todo = list(want)
while todo:
    q = quests.get(todo.pop()) or {}
    for n in map(str, q.get('requires', []) + q.get('requires_any', [])):
        if n not in want:
            want.add(n)
            todo.append(n)
want = {k for k in want if k in quests or int(k) in qq}
NUM = r'(\d+)\s+(?:x\s+)?'
ok = {k for k, z in gear['zones'].items() if z.get('m')} | set(farm['zones'])
npcs, objs, Q = {}, {}, {}
# German names and titles of the classic world
LOC = {}
for kind in ('creature', 'gameobject'):
    p = f'{CDB}/locales/German/locales_{kind}_german.sql'
    LOC[kind] = {}
    col = {}
    for l in open(p, encoding='utf-8', errors='replace'):
        m = re.match(r"INSERT INTO `\w+` \((.*?)\) VALUES", l)
        if m:
            col = {c: i for i, c in enumerate(re.findall(r'`(\w+)`', m[1]))}
            continue
        m = re.match(r"\s*\((\d+),\s*(.*)\)[,;]\s*$", l)
        if m and col:
            v = [m[1]] + [None if x[0] == 'N' else x[1:-1].replace("''", "'").replace("\\'", "'").replace('\\"', '"') for x in re.findall(r"NULL|'(?:[^'\\]|\\.|'')*'", m[2])]
            g = lambda c: v[col[c]] if c in col and len(v) == len(col) else None
            LOC[kind][m[1]] = (g('name_loc3') or '', g('subname_loc3') or '')
print('german', {k: len(v) for k, v in LOC.items()})
AREAMAP = {z['n']: int(k) for k, z in gear['instances'].items()}
AREAMAP = {a: AREAMAP.get({'The Stockade': 'Stormwind Stockade', 'The Deadmines': 'Deadmines'}.get(z['n'], z['n']), 109 if z['n'] == "The Temple of Atal'Hakkar" else 531 if z['n'] == "Ahn'Qiraj" else 0) for a, z in gear['zones'].items()}
AREAMAP['2717'] = 409


def spots(sp):
    o = {}
    for a, l in (sp or {}).items() if isinstance(sp, dict) else enumerate(sp or [], 1):
        pts = [(round(at(p, 1) * 10), round(at(p, 2) * 10)) for p in seq(l) if isinstance(p, (dict, list)) and (at(p, 1) or -1) >= 0]
        n = len(pts)
        for cell in (10, 20, 30, 45):
            if len(pts) <= 30:
                break
            c = {}
            for x, y in pts:
                c.setdefault((x // cell, y // cell), (x, y))
            pts = list(c.values())
        if pts and str(a) in ok:
            o[str(a)] = [n] + [v for p in pts for v in p]
    return o


def npc(i):
    k, q = str(i), qn.get(i)
    if k in npcs:
        return True
    if not q:
        return False
    name = at(q, 1)
    d = de['npcs'].get(k) or (at(dn.get(i), 1) if isinstance(dn.get(i), (dict, list)) else dn.get(i)) or LOC['creature'].get(k, ('',))[0]
    e = {'n': name, 'de': d if d != name else '', 'lo': at(q, 4) or 0, 'hi': at(q, 5) or 0, 'r': at(q, 6) or 0, 'f': at(q, 13) or '', 's': spots(at(q, 7)), 't': at(q, 14) or '', 'td': LOC['creature'].get(k, ('', ''))[1]}
    if not e['s'] and isinstance(at(q, 7), dict):
        e['i'] = next((AREAMAP[str(z)] for z in at(q, 7) if AREAMAP.get(str(z))), 0)
    npcs[k] = {a: b for a, b in e.items() if b not in ('', 0, {}) or a == 'n'}
    return True


def obj(i):
    k, q = str(i), qo.get(i)
    if k in objs or not q:
        return k in objs
    d = dob.get(i)
    objs[k] = {a: b for a, b in {'n': at(q, 1), 'de': (d if isinstance(d, str) and d != at(q, 1) else '') or LOC['gameobject'].get(k, ('',))[0], 's': spots(at(q, 4))}.items() if b or a == 'n'}
    return True


iname = lambda i: at(qi.get(i), 1) or ''
for k in sorted(want, key=int):
    q, f = qq.get(int(k)), quests.get(k, {})
    o = {}
    refs = lambda t: [p + str(x) for j, p in ((1, 'n'), (2, 'o'), (3, 'i')) for x in seq(at(t, j))]
    if q:
        text = ' '.join(x for x in seq(at(q, 8)) if x).strip()
        g = dq.get(int(k))
        gt = at(g, 2) if g else None
        gt = ' '.join(x for x in seq(gt) if isinstance(x, str) and x).strip() if isinstance(gt, (dict, list)) else gt or ''
        if text:
            o['en'] = text
        if gt and gt != text:
            o['de'] = gt
        ob = at(q, 10) or {}
        rep = at(ob, 4)
        if rep and at(rep, 1) and k not in de['questx']:
            o['rep'] = [at(rep, 1), at(rep, 2)]
        l = []
        for j, kind in ((1, 'npc'), (2, 'object'), (3, 'item')):
            for x in seq(at(ob, j)):
                i = at(x, 1) if isinstance(x, (dict, list)) else x
                if not isinstance(i, int):
                    continue
                n = 1
                nm = iname(i) if kind == 'item' else at((qn if kind == 'npc' else qo).get(i), 1) or ''
                m = re.search(NUM + re.escape(nm[:-1] if nm.endswith('s') else nm), text, re.I) if nm else None
                if m:
                    n = int(m[1])
                l.append([kind, i, n])
        kc = at(ob, 5)
        for x in seq(kc):  # any of several creatures counts
            ids = [i for i in seq(at(x, 1)) if isinstance(i, int)]
            if ids:
                l.append(['npc', ids[0], 1])
        if l and not f.get('objectives'):
            o['ob'] = l
        s, e = refs(at(q, 2)), refs(at(q, 3))
        if s and not f.get('starts'):
            o['s'] = s
        if e and not f.get('ends'):
            o['e'] = e
        for x in s + e:
            (npc if x[0] == 'n' else obj if x[0] == 'o' else lambda i: 0)(int(x[1:]))
        # what else Questie knows: the item handed out, quests that rule each other out, professions and reputation to have,
        # items that help, the quest it is a part of, and quests done together
        num = lambda i: at(q, i) if isinstance(at(q, i), int) and at(q, i) > 0 else 0
        pair = lambda i: [at(at(q, i), 1), at(at(q, i), 2)] if at(q, i) and at(at(q, i), 1) else None
        ids = lambda i: [x for x in seq(at(q, i)) if isinstance(x, int) and x > 0]
        for key, v in (('give', num(11)), ('ex', ids(16)), ('sk', pair(18)), ('rmin', pair(19)), ('rmax', pair(20)), ('need', ids(21)), ('par', num(25)), ('grp', ids(15))):
            if v:
                o[key] = v
        tr = at(q, 9)
        if tr and isinstance(at(tr, 2), dict):
            sp = spots(at(tr, 2))
            if sp:
                o['go'] = {'n': at(tr, 1), 's': sp}
        for kind, i, n in l:
            (npc if kind == 'npc' else obj if kind == 'object' else lambda i: 0)(i)
            if kind == 'item':
                it = qi.get(i)
                for j, fn in ((2, npc), (3, obj)):
                    for x in seq(at(it, j))[:24]:
                        fn(x)
                src_ = [['n', x] for x in seq(at(it, 2))[:24]] + [['o', x] for x in seq(at(it, 3))[:24]]
                if src_:
                    o.setdefault('from', {})[str(i)] = [a + str(b) for a, b in src_]
    for i in [x[1] for x in f.get('objectives', []) if x[0] == 'item'] + [x for x in o.get('need', [])]:
        it = qi.get(i)
        if str(i) in o.get('from', {}) or not it:
            continue
        src_ = [['n', x] for x in seq(at(it, 2))[:24]] + [['o', x] for x in seq(at(it, 3))[:24]]
        for a, b in src_:
            (npc if a == 'n' else obj)(b)
        if src_:
            o.setdefault('from', {})[str(i)] = [a + str(b) for a, b in src_]
    for x in f.get('starts', []) + f.get('ends', []):
        (npc if x[0] == 'n' else obj if x[0] == 'o' else lambda i: 0)(int(x[1:]))
    for x in f.get('objectives', []):
        if x[0] in ('npc', 'talk'):
            npc(x[1])
        elif x[0] == 'object':
            obj(x[1])
    if o:
        Q[k] = o

# ------------------------------------------------------------------ models
look = {}
used = set(npcs) | set(farm['npcs']) | set(gear['npcs'])
sql = next(x for x in sorted(os.listdir(CDB + '/Full_DB')) if x.endswith('.sql.gz'))
ROW = re.compile(r"\((\d+),'((?:[^'\\]|\\.|'')*)',(?:'((?:[^'\\]|\\.|'')*)'|NULL),(\d+),(\d+),(\d+),(\d+),(\d+),(\d+),")
for l in gzip.open(f'{CDB}/Full_DB/{sql}', 'rt', encoding='utf-8', errors='replace'):
    if l.startswith('INSERT INTO `creature_template`'):
        for m in ROW.finditer(l):
            if m[1] in used and int(m[6]):
                look[m[1]] = int(m[6])
for I in loot['instances']:
    for b in I['bosses']:
        if b.get('portrait'):
            for c in b.get('creatures', []):
                look[str(c)] = b['portrait']
print('quests', len(want), len(Q), 'with text', sum('en' in q for q in Q.values()), 'german', sum('de' in q for q in Q.values()), 'npcs', len(npcs), 'objects', len(objs), 'models', len(look), 'of', len(used))
print('8573', Q.get('8573'), '\nbosses without a model', [(I['name'], b['name']) for I in loot['instances'] for b in I['bosses'] if b['kind'] in ('boss', 'rare') and not b.get('portrait')][:20])
b = json.dumps({'inst': inst, 'quests': Q, 'npcs': npcs, 'objects': objs, 'look': look}, ensure_ascii=False, separators=(',', ':')).encode()
with open(f'{OUT}/data/guide.json.gz', 'wb') as f, gzip.GzipFile(fileobj=f, mode='wb', mtime=0, compresslevel=9) as g:
    g.write(b)
print('guide', len(b), os.path.getsize(f'{OUT}/data/guide.json.gz'))
