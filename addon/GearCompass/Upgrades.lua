local _, ns = ...
local L = ns.L
local try, secret = ns.try, ns.secret

-- ------------------------------------------------------------------ rating
-- The app works out what each item is worth for the specializations. Here it is only compared with what is worn right now.
local SLOTS = { [1] = { 1 }, [2] = { 2 }, [3] = { 3 }, [5] = { 5 }, [20] = { 5 }, [6] = { 6 }, [7] = { 7 }, [8] = { 8 }, [9] = { 9 }, [10] = { 10 },
  [11] = { 11, 12 }, [12] = { 13, 14 }, [16] = { 15 }, [15] = { 18 }, [25] = { 18 }, [26] = { 18 }, [28] = { 18 } }
local HAND = { [13] = true, [14] = true, [17] = true, [21] = true, [22] = true, [23] = true }

local function data() return GearCompass_Data or { inst = {}, chars = {} } end
function ns.specs()
  local me = ns.me
  return me and data().chars[me.name .. "-" .. me.realm] or nil
end

-- what upgrades can be worked out for: the worn gear or a saved set, each with its specialization.
-- The app says which numbers belong to which; a set it does not know yet gets those of the worn gear.
function ns.loadouts()
  local d = ns.specs()
  if not d then return {} end
  local out, on = {}, false
  local main = d[d.at[""] or 0]
  for _, s in ipairs(ns.me.sets or {}) do
    local l = { key = "=" .. s.n, name = s.n, set = s, on = s.on and not on, spec = d[d.at["=" .. s.n] or 0] }
    on = on or l.on
    out[#out + 1] = l
  end
  main = main or out[1] and out[1].spec or d[1]
  for _, l in ipairs(out) do if not l.spec then l.spec, l.new = main, true end end
  if not on then table.insert(out, 1, { key = "", on = true, spec = main }) end
  if d.at["2"] then out[#out + 1] = { key = "2", spec = d[d.at["2"]] } end
  return out
end

-- the chosen one, or what is worn
function ns.loadout()
  local all, worn = ns.loadouts(), nil
  for _, l in ipairs(all) do
    if ns.me.lo and l.key == ns.me.lo then return l end
    if l.on then worn = worn or l end
  end
  return worn
end
function ns.spec() local l = ns.loadout(); return l and l.spec end
function ns.loadoutName(l)
  return l.name or l.key == "" and #(ns.me.sets or {}) > 0 and L.worn or l.spec[ns.lang()]
end

-- worn gear, bags and bank as they would be with a set on
local function wearing(me, set)
  local equip, bag, bank = {}, {}, {}
  for id, n in pairs(me.bag or {}) do bag[id] = n end
  for id, n in pairs(me.bank or {}) do bank[id] = n end
  for _, id in pairs(me.equip) do bag[id] = (bag[id] or 0) + 1 end
  for s = 1, 19 do
    local id
    if set.skip[s] then id = me.equip[s] else id = set.it[s] end
    if id then
      local there = true
      if (bag[id] or 0) > 0 then bag[id] = bag[id] - 1
      elseif (bank[id] or 0) > 0 then bank[id] = bank[id] - 1
      elseif next(me.bank or {}) then there = false end -- sold or thrown away
      if there then equip[s] = id end
    end
  end
  for _, m in ipairs({ bag, bank }) do for id, n in pairs(m) do if n <= 0 then m[id] = nil end end end
  return equip, bag, bank
end

local function table_of(spec)
  if not spec.t then
    spec.t = {}
    for id, lvl, a, b in spec.v:gmatch("(%d+):(%d+):(%-?[%d%.]+):(%-?[%d%.]+);") do
      spec.t[tonumber(id)] = { tonumber(lvl), tonumber(a), tonumber(b) }
    end
    spec.v = ""
  end
  return spec.t
end

local R -- the comparison for the current gear; made anew when gear, bags or specialization change
function ns.changed()
  R = nil
  if ns.refresh then ns.refresh() end
end

local function rater()
  local me, lo = ns.me, ns.loadout()
  local spec = lo and lo.spec
  if not me or not spec or not me.equip then return nil end
  if R and R.key == lo.key and R.spec == spec then return R end
  local t, level = table_of(spec), UnitLevel("player")
  R = { key = lo.key, spec = spec, t = t, modes = {}, worn = {}, n = {}, owned = {} }
  for k in pairs(spec.hands) do R.modes[k] = true end
  local equip, bag, bank = me.equip, me.bag or {}, me.bank or {}
  if lo.set and not lo.on then equip, bag, bank = wearing(me, lo.set) end
  R.equip = equip
  local function extra(id)
    local x = 0
    for k, v in pairs(me.extra and me.extra[id] or {}) do
      if type(v) == "number" then x = x + (spec.w[k] or 0) * v end -- "n" is the full name
    end
    return x
  end
  function R.val(id) local v = t[id]; return v and v[2] + extra(id) or extra(id), v and v[3] + extra(id) or extra(id) end
  function R.usable(id) return t[id] and t[id][1] <= level end
  function R.inv(id) local e = ns.entry(id); return e and e.slot or 0 end
  for _, id in pairs(equip) do R.worn[id] = (R.worn[id] or 0) + 1 end
  for _, m in ipairs({ R.worn, bag, bank }) do for id, c in pairs(m) do R.n[id] = (R.n[id] or 0) + c end end
  local mh, oh = equip[16], equip[17]
  if mh and R.inv(mh) == 17 then R.modes["2h"] = true end
  if oh then
    local i = R.inv(oh)
    if i == 14 then R.modes.shield = true elseif i == 23 then R.modes.off = true elseif i == 13 or i == 22 then R.modes.dual = true end
  end
  for id in pairs(R.n) do if R.usable(id) then R.owned[#R.owned + 1] = id end end
  table.sort(R.owned)
  R.mh, R.oh = mh, oh
  R.hands = (mh and (R.val(mh)) or 0) + (oh and select(2, R.val(oh)) or 0)

  local function offOK(o)
    local i = R.inv(o)
    if i == 13 or i == 22 then return R.modes.dual end
    if i == 14 then return R.modes.shield end
    if i == 23 then return R.modes.off or R.modes.shield end
  end
  -- the best set of weapons that uses the given item
  function R.set(id)
    local inv, best, bm, bo = R.inv(id), -1, nil, nil
    local function test(m, o)
      local v = (m and (R.val(m)) or 0) + (o and select(2, R.val(o)) or 0)
      if v > best then best, bm, bo = v, m, o end
    end
    if inv == 17 then
      if R.modes["2h"] then test(id) end
      return best, bm, bo
    end
    if (inv == 13 or inv == 21) and (R.modes.dual or R.modes.shield or R.modes.off) then
      test(id)
      for _, o in ipairs(R.owned) do if offOK(o) and (o ~= id or R.n[o] > 1) then test(id, o) end end
    end
    if offOK(id) then
      for _, m in ipairs(R.owned) do
        local i = R.inv(m)
        if (i == 13 or i == 21) and (m ~= id or R.n[m] > 1) then test(m, id) end
      end
    end
    return best, bm, bo
  end
  R.best, R.bm, R.bo = R.hands, mh, oh
  for _, id in ipairs(R.owned) do
    if HAND[R.inv(id)] then
      local v, m, o = R.set(id)
      if v > R.best + 0.01 then R.best, R.bm, R.bo = v, m, o end
    end
  end
  return R
end

-- returns the gain in the unit of the specialization, the item it replaces, and an owned item that is already better
function ns.gain(id)
  local r = rater()
  if not r or not r.usable(id) or (r.n[id] or 0) > 0 then return nil end
  if ns.me.list[id] and ns.me.list[id].g then return nil end -- received, wherever it is now
  local inv, equip = r.inv(id), r.equip
  local function round(x) return math.floor(x / r.spec.per * 10 + 0.5001) / 10 end
  if HAND[inv] then
    local v, m = r.set(id)
    local g = round(v - r.hands)
    if v < 0 or g <= 0 then return nil end
    local over, beaten = r.mh, nil
    if m == r.mh or not r.mh then over = r.oh end
    if v <= r.best + 0.01 then beaten = r.bm; if beaten == r.mh then beaten = r.bo end end
    return g, over, beaten
  end
  local sl = SLOTS[inv]
  if not sl then return nil end
  local x, low, lowV = (r.val(id)), nil, nil
  for _, s in ipairs(sl) do
    local w = equip[s]
    local v = w and (r.val(w)) or 0
    if not low or v < lowV or (not w and equip[low]) then low, lowV = s, v end
  end
  local g = round(x - lowV)
  if g <= 0 then return nil end
  local top = {}
  for _, o in ipairs(r.owned) do
    local s = SLOTS[r.inv(o)]
    if s and s[1] == sl[1] then for _ = 1, math.min(r.n[o], #sl) do top[#top + 1] = o end end
  end
  table.sort(top, function(a, b) local va, vb = (r.val(a)), (r.val(b)); if va ~= vb then return va > vb end; return a < b end)
  local beaten
  local last = top[#sl]
  if last and (r.val(last)) >= x - 0.01 and not r.worn[last] then beaten = last
  elseif #sl == 1 and top[1] and not r.worn[top[1]] and (r.val(top[1])) >= x - 0.01 then beaten = top[1] end
  return g, equip[low], beaten
end

-- ------------------------------------------------------------------ what a dungeon has for you
function ns.instances() return data().inst end
function ns.instancesOn(map)
  local out = {}
  for _, i in ipairs(data().inst) do if i.map == map then out[#out + 1] = i end end
  return out
end

-- where something drops: the best chance in the dungeons, from the data of the app
local source
function ns.source(id)
  if not source then
    source = {}
    for _, i in ipairs(data().inst) do
      for n, b in ipairs(i.b) do
        for k = 1, #b, 2 do
          local s = source[b[k]]
          if not s or b[k + 1] > s.chance then source[b[k]] = { inst = i, boss = b, n = n, chance = b[k + 1] } end
        end
      end
    end
  end
  return source[id]
end

-- How likely a run drops an upgrade, and how many on average. The same sum as in chance.go: a boss is part of the run at a
-- rate of r and drops d pieces of its list (-1 stands for set pieces that come from a token); shares known from few kills
-- are pulled towards an even one.
function ns.chance(i, rows)
  local want, none, avg = {}, 1, 0
  for _, x in ipairs(rows) do if x.id and x.gain and not x.beaten then want[x.id] = true end end
  for _, b in ipairs(i.b) do
    if b.r then
      local n, hit, seen = 0, 0, {}
      for k = 1, #b, 2 do if b[k + 1] >= 0 and not seen[b[k]] then seen[b[k]] = b[k + 1] / 100; n = n + 1 end end
      for id, c in pairs(seen) do if want[id] then hit = hit + (c * b.s + b.d / math.max(3, n) * 4) / (b.s + 4) end end
      hit = math.min(hit, b.d)
      none, avg = none * (1 - b.r * (1 - (1 - hit / b.d) ^ b.d)), avg + b.r * hit
    end
  end
  return 1 - none, avg
end
-- the wing of a dungeon that is worth the most, with its chance
function ns.bestWing(list)
  local best, name
  for _, i in ipairs(list) do
    local p, avg = ns.chance(i, (ns.lootRows({ i })))
    if avg > (best and best[2] or 0) then best, name = { p, avg }, ns.wing(i) end
  end
  return name, best and ns.chanceText(best[1], best[2], true)
end
-- in words: the chance, or the average once it is nearly certain
function ns.chanceText(p, avg, short)
  if avg < 0.005 then return nil end
  if p >= 0.95 then return (short and L.avgS or L.avg):format(ns.num(math.floor(avg * 10 + 0.5) / 10)) end
  return (short and L.chS or L.ch):format(p < 0.05 and 5 or math.floor(p * 20 + 0.5) * 5)
end

function ns.instance(name) for _, i in ipairs(data().inst) do if i.en == name then return i end end end

function ns.order() return GearCompassDB.order or "ups" end
function ns.levels(i) return i.raid and L.raid or i.min == i.max and L.lv1:format(i.min) or L.lv:format(i.min, i.max) end

local function done(id) return try(C_QuestLog.IsQuestFlaggedCompleted, id) == true end

function ns.wing(i) local n = i[ns.lang()]; return n:match("%((.-)%)") or n:match(" %- (.+)$") or n end
-- name of the place; a dungeon with several wings is named without them
function ns.place(list)
  local n = list[1][ns.lang()]
  return #list == 1 and n or (n:gsub("%s*[%-%(].*$", ""))
end

-- rows for the window: { head = text, kind, wing } or { id, gain, over, beaten, chance }
function ns.lootRows(list)
  local rows, total, top = {}, 0, {}
  local lang, seen = ns.lang(), {}
  local side = UnitFactionGroup("player") == "Alliance" and 1 or 2
  local bit = 2 ^ ((ns.me.class or 1) - 1)
  local function add(head, ids, step, chances, kind, wing)
    local part = {}
    for i = 1, #ids, step do
      local id = ids[i]
      local g, over, beaten = ns.gain(id)
      local goal = ns.has(id) and not ns.done(id)
      if g or goal then
        part[#part + 1] = { id = id, gain = g, over = over, beaten = beaten, goal = goal, chance = chances and ids[i + 1] or 0, from = wing and head .. ", " .. wing or head }
        if g and not beaten and not seen[id] then total = total + 1; top[#top + 1] = part[#part] end
        seen[id] = true
      end
    end
    if #part > 0 then
      table.sort(part, function(a, b)
        local x, y = (a.gain or 0) * (a.beaten and 0.0001 or 1), (b.gain or 0) * (b.beaten and 0.0001 or 1)
        if x ~= y then return x > y end
        return a.id < b.id
      end)
      rows[#rows + 1] = { head = head, kind = kind, wing = wing, look = ids.look }
      for _, p in ipairs(part) do rows[#rows + 1] = p end
    end
  end
  for _, i in ipairs(list) do
    local wing = #list > 1 and ns.wing(i) or nil
    for _, b in ipairs(i.b) do
      add(b.k == "trash" and L.trash or b.k == "shared" and L.shared or b[lang], b, 2, true, b.k, wing)
    end
  end
  if list[1] then
    for _, q in ipairs(list[1].q) do
      local class = q.cl == 0 or q.cl % (bit * 2) >= bit
      if class and (q.side == 0 or q.side == side) and q.min <= UnitLevel("player") and (q.rep or not done(q.id)) then
        add(L.quest:format(q[lang]), q, 1, nil, "quest")
      end
    end
  end
  table.sort(top, function(a, b) if a.gain ~= b.gain then return a.gain > b.gain end; return a.id < b.id end)
  return rows, total, top
end

function ns.unit() local s = ns.spec(); return s and L[s.unit] or "" end

-- ------------------------------------------------------------------ entering and leaving
-- The PC app can only follow along through the combat log. Right after the loading screen the client ignores a start
-- for some seconds, and it reports its state late, so the start is repeated until it is confirmed.
local mine, tries = false, { 0, 3, 6, 10, 15, 20, 30 }
local function logging() return try(LoggingCombat) and true or false end
local function startLog()
  if ns.app.log == false or logging() then return end
  mine = true
  for _, s in ipairs(tries) do
    C_Timer.After(s, function() if mine and not logging() then try(LoggingCombat, true) end end)
  end
end

-- The game keeps the log to itself for a minute or two before it writes it to the disk. Asking for the log again while it
-- is on makes it write what it has. The game allows five calls in ten seconds for all addons together, so this asks once
-- in ten, and only where this addon has started the log: somebody's own log stays as it is.
local asked = 0
function ns.writeLog()
  local now = GetTime()
  if not mine or now - asked < 10 then return false end
  asked = now
  try(LoggingCombat, true)
  return true
end

-- the hint on entering: one line per item, so nothing can run out of the box
local banner
local function buildBanner()
  banner = CreateFrame("Button", nil, UIParent)
  banner:SetSize(400, 100)
  banner:SetPoint("TOP", 0, -130)
  banner:SetFrameStrata("HIGH")
  local base = ns.flat(banner, "BACKGROUND", 0, 0.05, 0.04, 0.03, 0.96)
  base:SetAllPoints()
  banner.bg = ns.pic(banner, nil, "BACKGROUND", 1)
  banner.bg:SetAllPoints()
  banner.bg:SetTexCoord(0, 0.8, 0, 1)
  local dim = ns.flat(banner, "BACKGROUND", 2, 0.03, 0.02, 0.015, 0.45)
  dim:SetAllPoints()
  ns.frame(banner, 24)
  banner.title = ns.text(banner, "head")
  banner.title:SetPoint("TOPLEFT", 14, -12)
  banner.title:SetPoint("TOPRIGHT", -44, -12)
  local close = ns.closeButton(banner, 18)
  close:SetPoint("TOPRIGHT", -20, -12)
  close:SetScript("OnClick", function() banner:Hide() end)
  banner.rows = {}
  for i = 1, 3 do
    local f = CreateFrame("Frame", nil, banner)
    f:SetSize(376, 36)
    f:SetPoint("TOPLEFT", 12, 2 - i * 38)
    f.icon = ns.icon(f, 32)
    f.icon.edge:SetPoint("LEFT", 2, 0)
    f.gain = ns.text(f, "gain", "RIGHT")
    f.gain:SetPoint("TOPRIGHT", -4, -2)
    f.name = ns.text(f, "bold")
    f.name:SetPoint("TOPLEFT", 42, -2)
    f.name:SetPoint("TOPRIGHT", f.gain, "TOPLEFT", -8, 0)
    f.from = ns.text(f, "small")
    f.from:SetPoint("BOTTOMLEFT", 42, 2)
    f.unit = ns.text(f, "small", "RIGHT")
    f.unit:SetPoint("BOTTOMRIGHT", -4, 2)
    f.from:SetPoint("BOTTOMRIGHT", f.unit, "BOTTOMLEFT", -8, 0)
    banner.rows[i] = f
  end
  banner.foot = ns.text(banner, "small", "CENTER")
  banner.foot:SetPoint("BOTTOM", 0, 10)
  banner:SetScript("OnClick", function(self) self:Hide(); ns.openDungeon() end)
end

local function showBanner(list, total, top)
  if not banner then buildBanner() end
  banner.bg:SetTexture("Interface\\AddOns\\GearCompass\\media\\" .. ns.scene(list[1].map) .. ".tga")
  banner.title:SetText((total == 1 and L.oneIn or L.upgrades):format(total == 1 and ns.place(list) or total, ns.place(list)))
  local n = math.min(3, #top)
  for i, f in ipairs(banner.rows) do
    f:SetShown(i <= n)
    if i <= n then
      local name, q = ns.item(top[i].id)
      f.icon:set(top[i].id, q)
      f.name:SetText(name)
      f.name:SetTextColor(ns.tone(q))
      f.gain:SetText("+" .. ns.num(top[i].gain))
      f.unit:SetText(ns.unit())
      f.from:SetText(top[i].from)
    end
  end
  banner.foot:SetText(L.showall)
  banner:SetHeight(36 + n * 38 + 28)
  banner:Show()
  local mark = {}
  banner.mark = mark
  local function away()
    if banner.mark ~= mark or not banner:IsShown() then return end
    if banner:IsMouseOver() then C_Timer.After(2, away) else banner:Hide() end
  end
  C_Timer.After(15, away)
end

function ns.entered(map)
  startLog()
  ns.here = map
  local list = ns.instancesOn(map)
  if #list == 0 or not ns.spec() then return end
  local _, total, top = ns.lootRows(list)
  if total > 0 and not InCombatLockdown() then showBanner(list, total, top) end
  if ns.refresh then ns.refresh() end
end
function ns.left()
  ns.here = nil
  if banner then banner:Hide() end
  if mine then
    mine = false
    try(LoggingCombat, false)
    C_Timer.After(10, function() if not mine and not ns.here and logging() then try(LoggingCombat, false) end end)
  end
end
