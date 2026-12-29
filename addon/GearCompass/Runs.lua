local _, ns = ...
local secret, plain = ns.secret, ns.plain
-- What happens in dungeons and raids, run by run: which boss went down when, what dropped and who got it. The app keeps
-- it for good, here only the latest runs stay. Live.lua draws from it as well.
local KEEP = 40 -- runs per character
local AGAIN = 1800 -- seconds outside after which it is another run
local fight, kills, lastMap = 0, {}, nil
local unsure = true -- just came in: is it still the same run?
local cur -- the run being written, once something has happened in it
local known = {} -- what is known about each of its drops, to bring together what several messages say
local changed = 0

local function val(v) if v == nil or secret(v) then return nil end return v end

local function dungeon()
  local _, kind = GetInstanceInfo()
  return secret(kind) or kind == "party" or kind == "raid"
end
ns.inDungeon = dungeon

-- A run goes on after a death outside, a reload or a trip to the vendor. It is another one once the instance was reset,
-- after half an hour, or when its creatures come from another copy than before. That can only happen while you are
-- outside, so it is asked once after coming in.
local function keep(uid)
  if not ns.me or not lastMap or lastMap == 0 or not dungeon() then return end
  local run, now = ns.me.run, GetServerTime()
  if not run or run.map ~= lastMap then run = { map = lastMap, s = now }; ns.me.run = run end
  local name = val((GetInstanceInfo()))
  if name then run.name = name end
  run.s = run.s or now
  run.t, run.k, run.uid = now, table.concat(kills, ","), uid or run.uid
  if cur then cur.e = now end
  return run
end
ns.keepRun = keep

local function read(row)
  local id, enc, t, who, class, n, roll, name = row:match("^(%d+)|(%d*)|(%d*)|([^|]*)|([^|]*)|(%d*)|([^|]*)|(.*)$")
  local function some(s) if s ~= "" then return s end end
  return { id = tonumber(id), enc = tonumber(enc) or 0, t = tonumber(t) or 0, who = some(who or ""), class = some(class or ""), n = tonumber(n) or 1, by = {},
    roll = some(roll or ""), name = some(name or "") }
end

function ns.runCheck()
  local _, kind, _, _, _, _, _, map = GetInstanceInfo()
  if secret(map) or type(map) ~= "number" then map = 0 end
  if map ~= lastMap then
    lastMap, fight, kills, unsure, cur, known = map, 0, {}, true, nil, {}
    if ns.me and dungeon() then
      local run = ns.me.run
      if run and run.s and run.map == map and GetServerTime() - (run.t or 0) <= AGAIN then
        for id in tostring(run.k or ""):gmatch("%d+") do kills[#kills + 1] = tonumber(id) end
        for _, r in ipairs(ns.me.runs or {}) do if r.s == run.s and r.m == map then cur = r end end
        for i, row in ipairs(cur and cur.d or {}) do known[i] = read(row) end
      else
        ns.me.run = nil
      end
    end
    changed = changed + 1
  end
  return map, secret(kind) or kind ~= "none", fight, kills
end

local function another() -- the instance is a new one
  ns.me.run, kills, cur, known = nil, {}, nil, {}
  changed = changed + 1
end

-- Characters have a surname here. The game gives it as a second value where other versions give the realm, writes
-- "Ana Smith" in the chat and "Ana-Smith" elsewhere, and leaves it out now and then. One person has to stay one person:
-- others are "Ana Smith", the player is just the first name, as everywhere else in this addon.
local function short(name, second)
  name, second = val(name), val(second)
  if type(name) ~= "string" or name == "" then return nil end
  name = name:gsub("[|:,\n]", "")
  local first, rest = name:match("^([^%s%-]+)[%s%-]+(.+)$")
  first = first or name
  rest = rest or type(second) == "string" and second ~= "" and second:gsub("[|:,\n]", "") or nil
  local me = ns.me
  if rest and me and (me.realm or "") ~= "" and rest:gsub("%s", "") == me.realm:gsub("%s", "") then rest = nil end
  if me and first == me.name then
    local ok, _, mine = pcall(UnitName, "player")
    mine = ok and val(mine) or nil
    if not rest or type(mine) ~= "string" or mine == "" or mine == rest then return first end
  end
  if not rest and cur and cur.g then rest = ("," .. cur.g):match("," .. first:gsub("%p", "%%%0") .. " ([^:,]+):") end
  return rest and first .. " " .. rest or first
end

local function group(run)
  local l, seen = {}, {}
  for w in (run.g or ""):gmatch("[^,]+") do l[#l + 1] = w; seen[w:match("^[^:]*")] = true end
  local function one(unit)
    if not plain(UnitExists, unit) then return end
    local ok, name, realm = pcall(UnitName, unit)
    local okc, _, class = pcall(UnitClass, unit)
    name = ok and val(name)
    if not name or name == UNKNOWNOBJECT then return end
    name = short(name, ok and realm or nil)
    if name and not seen[name] then seen[name] = true; l[#l + 1] = name .. ":" .. (okc and val(class) or "") end
  end
  one("player")
  local raid = plain(IsInRaid)
  for i = 1, raid and 40 or 4 do one((raid and "raid" or "party") .. i) end
  run.g = table.concat(l, ",")
end
local function classOf(who)
  return who and cur and cur.g and ("," .. cur.g):match("," .. who:gsub("%p", "%%%0") .. ":(%u+)") or nil
end

local function entry()
  if not ns.me then return end
  ns.runCheck()
  if not cur then
    local run = keep()
    if not run then return end
    cur = { s = run.s, e = run.t, m = run.map, n = run.name, k = {}, d = {} }
    ns.me.runs = ns.me.runs or {}
    table.insert(ns.me.runs, cur)
    while #ns.me.runs > KEEP do table.remove(ns.me.runs, 1) end
  end
  cur.e = GetServerTime()
  group(cur)
  return cur
end

local COLORS = { ["9d9d9d"] = 0, ffffff = 1, ["1eff00"] = 2, ["0070dd"] = 3, a335ee = 4, ff8000 = 5 }
local function quality(link, id)
  local q = tonumber(link:match("|cnIQ(%d)")) or COLORS[(link:match("|c%x%x(%x%x%x%x%x%x)") or ""):lower()]
  if q then return q end
  local _, x = ns.item(id)
  return x or 1
end

-- Several messages tell of the same item: the roll, the loot window, the game's loot history and the chat. kind is where
-- this one comes from, key what tells two of the same kind apart.
local function drop(kind, key, link, v)
  link = val(link)
  if type(link) ~= "string" or not dungeon() then return end
  local id = ns.parseItem(link)
  if not id or quality(link, id) < 2 or not entry() then return end
  local now, o, at = GetServerTime(), nil, nil
  v.enc = v.enc or 0
  local function fits(x)
    return x.id == id and now - x.t < 600 and (not v.who or not x.who or x.who == v.who) and (v.enc == 0 or x.enc == 0 or x.enc == v.enc)
  end
  if key then for i, x in ipairs(known) do if x.id == id and x.by[kind] == key then o, at = x, i break end end end
  if not o then
    -- somebody known first, then one that nobody has yet
    for pass = 1, 2 do
      for i, x in ipairs(known) do
        if not o and fits(x) and (not x.by[kind] or kind == "corpse" and not key) and (pass == 2 or v.who and x.who == v.who) then o, at = x, i end
      end
    end
  end
  if not o then
    o = { id = id, enc = 0, t = now, n = 1, by = {} }
    known[#known + 1] = o
    at = #known
  end
  o.by[kind] = key or true
  if v.enc ~= 0 then o.enc = v.enc end
  o.who = v.who or o.who
  o.class = v.class or o.class or classOf(o.who)
  o.n = math.max(o.n or 1, v.n or 1)
  o.roll = v.roll or o.roll
  local name = link:match("|h%[(.-)%]|h")
  local e = ns.entry(id)
  if name and not (e and (e.en == name or e.de == name)) then o.name = name end -- a random ending, or not in our data
  local row = table.concat({ id, o.enc, o.t, o.who or "", o.class or "", o.n, o.roll or "", (o.name or ""):gsub("[|\n]", "") .. "" }, "|")
  if cur.d[at] ~= row then cur.d[at] = row; changed = changed + 1 end
end

-- the game's sentences as patterns, in whatever language it runs
local function pattern(s)
  if type(s) ~= "string" then return nil end
  s = s:gsub("[%(%)%.%+%-%*%?%[%]%^%$]", "%%%0"):gsub("%%%d?%%?%$?s", "(.+)"):gsub("%%%d?%%?%$?d", "(%%d+)")
  return "^" .. s .. "$"
end
local PAT

local on = {}
function on.CHAT_MSG_LOOT(text)
  text = val(text)
  if type(text) ~= "string" or not dungeon() then return end
  if not PAT then
    PAT = {}
    for _, p in ipairs({ { LOOT_ITEM_SELF_MULTIPLE, true }, { LOOT_ITEM_SELF, true }, { LOOT_ITEM_MULTIPLE }, { LOOT_ITEM } }) do
      if pattern(p[1]) then PAT[#PAT + 1] = { pattern(p[1]), p[2] } end
    end
  end
  for _, p in ipairs(PAT) do
    local c = { text:match(p[1]) }
    if c[1] then
      local link, who, n
      for _, x in ipairs(c) do
        if x:find("|Hitem:", 1, true) then link = x elseif x:match("^%d+$") then n = tonumber(x) else who = x end
      end
      if p[2] then who = ns.me and ns.me.name else who = short(who) end
      if link and who then drop("chat", nil, link, { who = who, n = n }) end
      return
    end
  end
end
function on.START_LOOT_ROLL(roll)
  roll = val(roll)
  if roll then drop("roll", roll, plain(GetLootRollItemLink, roll), {}) end
end
function on.LOOT_OPENED()
  local count = {}
  for i = 1, plain(GetNumLootItems) or 0 do
    local link, guid = plain(GetLootSlotLink, i), GetLootSourceInfo and plain(GetLootSourceInfo, i)
    local id = type(link) == "string" and ns.parseItem(link)
    if id then
      count[id] = (count[id] or 0) + 1
      drop("corpse", type(guid) == "string" and guid .. count[id] or nil, link, {})
    end
  end
end
function on.ENCOUNTER_LOOT_RECEIVED(enc, _, link, n, who, class)
  drop("personal", nil, link, { enc = val(enc), n = val(n), who = short(who), class = val(class) })
end

local STATE
local function history(enc, d)
  if type(d) ~= "table" then return end
  if not STATE then
    local E = Enum and Enum.EncounterLootDropRollState or {}
    STATE = {}
    for k, s in pairs({ NeedMainSpec = "n", NeedOffSpec = "o", Transmog = "t", Greed = "g" }) do if E[k] then STATE[E[k]] = s end end
  end
  local key, w = val(d.lootListKey), val(d.winner)
  if not key then return end
  local v = { enc = enc }
  if type(w) == "table" then
    v.who, v.class = short(w.playerName), val(w.playerClass)
    if val(w.isSelf) == true then v.who = ns.me and ns.me.name or v.who end
    local s, r = val(w.state), val(w.roll)
    if s and STATE[s] then v.roll = STATE[s] .. (type(r) == "number" and r or "") end
  elseif val(d.allPassed) == true then
    v.roll = "p"
  end
  drop("history", enc .. ":" .. key, d.itemHyperlink, v)
end
function on.LOOT_HISTORY_UPDATE_DROP(enc, key)
  enc, key = val(enc), val(key)
  if enc and key and C_LootHistory then history(enc, plain(C_LootHistory.GetSortedInfoForDrop, enc, key)) end
end
function on.LOOT_HISTORY_UPDATE_ENCOUNTER(enc)
  enc = val(enc)
  local l = enc and C_LootHistory and plain(C_LootHistory.GetSortedDropsForEncounter, enc)
  for _, d in ipairs(type(l) == "table" and l or {}) do history(enc, d) end
end

function on.ENCOUNTER_START(id) id = val(id); if type(id) == "number" then ns.runCheck(); fight = id end end
function on.ENCOUNTER_END(id, _, _, _, won)
  id, won = val(id), val(won)
  if type(id) == "number" and (won == 1 or won == true) then
    ns.runCheck()
    local seen
    for _, k in ipairs(kills) do seen = seen or k == id end
    if not seen then
      kills[#kills + 1] = id
      if entry() then
        cur.k[#cur.k + 1] = id .. ":" .. cur.e
        changed = changed + 1
      end
      keep()
    end
  end
  fight = 0
end
function on.CHAT_MSG_SYSTEM(text) -- "Stratholme has been reset."
  local run = ns.me and ns.me.run
  if not run or not run.name or not val(text) or type(INSTANCE_RESET_SUCCESS) ~= "string" then return end
  if text == INSTANCE_RESET_SUCCESS:format(run.name) and not dungeon() then ns.me.run = nil end
end
function on.PLAYER_TARGET_CHANGED()
  local guid = plain(UnitGUID, "target")
  if not unsure or type(guid) ~= "string" or not dungeon() then return end
  ns.runCheck()
  local map, uid = guid:match("^Creature%-%d+%-%d+%-(%d+)%-(%d+)%-")
  if not uid or tonumber(map) ~= lastMap then return end
  local run = ns.me and ns.me.run
  if run and run.uid and run.uid ~= uid then another() end
  unsure = false
  keep(uid)
end
function on.PLAYER_ENTERING_WORLD() ns.runCheck() end
on.ZONE_CHANGED_NEW_AREA = on.PLAYER_ENTERING_WORLD
function on.PLAYER_LEAVING_WORLD() if ns.me and ns.me.run then keep() end end

-- the run as the app reads it from the strip: a head, and the drops that came last
local told, text = -1, nil
function ns.runText()
  if not cur or not ns.me then return nil end
  if told ~= changed then
    told = changed
    local from = math.max(0, #cur.d - 15)
    text = table.concat({ ns.me.name .. "-" .. ns.me.realm, cur.s .. "|" .. cur.e .. "|" .. cur.m .. "|" .. (cur.n or ""), table.concat(cur.k, ","), cur.g or "", tostring(from),
      table.concat(cur.d, "\n", from + 1) }, "\n")
  end
  return text
end

function ns.setupRuns()
  local f = CreateFrame("Frame")
  f:SetScript("OnEvent", function(_, e, ...) on[e](...) end)
  for e in pairs(on) do pcall(f.RegisterEvent, f, e) end
  local function minute() if ns.me and ns.me.run then keep() end C_Timer.After(20, minute) end
  C_Timer.After(20, minute)
end
