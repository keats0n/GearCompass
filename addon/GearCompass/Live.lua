local _, ns = ...
local try, secret = ns.try, ns.secret
-- The live link to the app: 96 x 4 dark squares in the upper left corner of the screen, a bit each. The app looks at
-- that corner; nothing can come back this way. Keep it in step with strip.go, where the layout is described.
local COLS, ROWS, SIZE, BYTES = 96, 4, 3, 48
local DARK, LIGHT = 0.05, 0.34 -- far enough apart to be read, close enough not to flicker
local floor = math.floor
local strip, cells, shown = nil, {}, {}
local seq, turn = 0, 0
local texts, queue = {}, {}
local fight, kills, lastMap = 0, {}, nil
local always -- also outside of dungeons
local before
local inDungeon, linger = false, 0
local unsure = true -- just came in: is it still the same run?

local function crc(b, from, to)
  local c = 65535
  for i = from, to do
    c = bit.bxor(c, b[i] * 256)
    for _ = 1, 8 do
      if c >= 32768 then c = bit.bxor(c * 2 % 65536, 0x1021) else c = c * 2 end
    end
  end
  return c
end

local function paint(b)
  for i = 1, BYTES do
    local v = b[i]
    if shown[i] ~= v then
      shown[i] = v
      for k = 0, 7 do
        local c = floor(v / 2 ^ (7 - k)) % 2 == 1 and LIGHT or DARK
        cells[(i - 1) * 8 + k + 1]:SetColorTexture(c, c, c, 1)
      end
    end
  end
end

local function send(ch, data)
  seq = (seq + 1) % 256
  local b = { 0xA6, 0x35, 1, seq, ch }
  for i = 1, 41 do b[5 + i] = data[i] or 0 end
  local c = crc(b, 3, 46)
  b[47], b[48] = floor(c / 256), c % 256
  paint(b)
end

-- the same number as roomHash in strip.go
function ns.hash(s)
  local h = 5381
  for i = 1, #s do h = (h * 33 + s:byte(i)) % 4294967296 end
  return h
end

local function plain(f, ...)
  local v = try(f, ...)
  if v == nil or secret(v) then return nil end
  return v
end

-- The bosses that are done are remembered: a run goes on after a death outside, a reload or a trip to the vendor.
-- It is another one once the instance was reset, after half an hour, or when its creatures come from another copy
-- than before. That can only happen while you are outside, so it is asked once after coming in.
local function dungeon()
  local _, kind = GetInstanceInfo()
  return secret(kind) or kind == "party" or kind == "raid"
end
function ns.runKills(map)
  local run, out = ns.me and ns.me.run, {}
  if not run or run.map ~= map or not dungeon() or GetServerTime() - (run.t or 0) > 1800 then return out end
  for id in tostring(run.k or ""):gmatch("%d+") do out[#out + 1] = tonumber(id) end
  return out
end
local function keepRun(uid)
  if not ns.me or not lastMap or lastMap == 0 or not dungeon() then return end
  local run = ns.me.run
  if not run or run.map ~= lastMap then run = { map = lastMap }; ns.me.run = run end
  local name = GetInstanceInfo()
  if not secret(name) then run.name = name end
  run.t, run.k, run.uid = GetServerTime(), table.concat(kills, ","), uid or run.uid
end

local function status()
  local _, kind, _, _, _, _, _, map = GetInstanceInfo()
  if secret(map) or type(map) ~= "number" then map = 0 end
  if map ~= lastMap then lastMap, fight, kills, unsure = map, 0, ns.runKills(map), true end
  local inside = secret(kind) or kind ~= "none"
  local room = plain(GetMinimapZoneText) or ""
  if type(room) ~= "string" then room = "" end
  local h = room ~= "" and ns.hash(room) or 0
  local face = plain(GetPlayerFacing)
  local flags = (inside and 1 or 0) + (plain(UnitAffectingCombat, "player") and 2 or 0) + (plain(UnitIsDeadOrGhost, "player") and 4 or 0) + (plain(IsResting) and 8 or 0)
  local from = #kills > 14 and floor(seq / 2) % math.ceil(#kills / 14) * 14 or 0
  local d = { floor(map / 256) % 256, map % 256, floor(fight / 256) % 256, fight % 256, flags,
    floor(h / 16777216) % 256, floor(h / 65536) % 256, floor(h / 256) % 256, h % 256,
    type(face) == "number" and floor(face / (2 * math.pi) * 254 + 0.5) % 255 or 255, #kills, from }
  for i = 1, 14 do
    local k = kills[from + i] or 0
    d[12 + i * 2 - 1], d[12 + i * 2] = floor(k / 256) % 256, k % 256
  end
  return d
end

local function say(ch, text)
  local t = texts[ch] or { sid = 0 }
  texts[ch] = t
  if t.text == text then return end
  t.text, t.sid, t.page, t.left = text, (t.sid + 1) % 256, 0, 3 -- each text goes round three times, in case a page is missed
end

local function page(ch, t)
  local n = math.max(1, math.ceil(#t.text / 37))
  local part = t.text:sub(t.page * 37 + 1, t.page * 37 + 37)
  local d = { t.sid, t.page, n, #part }
  for i = 1, #part do d[4 + i] = part:byte(i) end
  t.page = t.page + 1
  if t.page >= n then t.page, t.left = 0, t.left - 1 end
  return d
end

-- worn gear with what random endings add
local function gearText()
  local me = ns.me
  if not me or not me.equip then return nil end
  local e, x = {}, {}
  for s = 1, 19 do if me.equip[s] then e[#e + 1] = s .. "=" .. me.equip[s] end end
  for s = 1, 19 do
    local id = me.equip[s]
    local m = id and me.extra and me.extra[id]
    if m then
      local p = {}
      for _, k in ipairs({ "str", "agi", "sta", "int", "spi", "ap", "rap", "sp", "heal", "mp5", "hp5" }) do if m[k] then p[#p + 1] = k .. ":" .. m[k] end end
      if m.n then p[#p + 1] = "n:" .. m.n:gsub("[|;,=]", " ") end
      x[#x + 1] = id .. "=" .. table.concat(p, ",")
    end
  end
  return me.name .. "-" .. me.realm .. "|" .. (UnitLevel("player") or 0) .. "|" .. table.concat(e, ";") .. "|" .. table.concat(x, ";")
end

-- what has changed on the lists since the game last saved
local function listText()
  local me = ns.me
  if not me or not before then return nil end
  local out = {}
  for id, e in pairs(me.list) do
    local b = before[id]
    if not b or b.l ~= e.l or b.n ~= e.n then out[#out + 1] = "+" .. id .. "|" .. (e.l or "") .. "|" .. (e.n or 0) end
    if e.g and not (b and b.g) then out[#out + 1] = "!" .. id end
  end
  for id in pairs(before) do if not me.list[id] then out[#out + 1] = "-" .. id end end
  table.sort(out)
  return me.name .. "-" .. me.realm .. "\n" .. table.concat(out, "\n")
end

-- the quest log with its progress, and what was handed in since the game last saved
local turned = {}
local function questText()
  local me = ns.me
  if not me or not me.name then return nil end
  local out = {}
  for _, id in ipairs(ns.questLog()) do
    local p = {}
    for i, o in ipairs(ns.progress(id)) do p[i] = o.n end
    out[#out + 1] = id .. ":" .. table.concat(p, ",")
  end
  return me.name .. "-" .. me.realm .. "\n" .. table.concat(out, ";") .. "\n" .. table.concat(turned, ",")
end

-- the strip is there while you are in a dungeon or raid, and while you run back to your body
local function wanted()
  if always then return true end
  if dungeon() then inDungeon = true return true end
  if inDungeon and not plain(UnitIsDeadOrGhost, "player") then inDungeon = false end
  return inDungeon
end

local slow, rest = 0, 0
local function tick()
  if wanted() then linger = 40 else linger = linger - 1 end
  if linger <= 0 then -- outside for four seconds: the app has seen it
    if strip:IsShown() then strip:Hide() end
    return
  end
  if not strip:IsShown() then
    strip:Show()
    for _, t in pairs(texts) do t.left = 3 end -- what has changed in the meantime
  end
  rest = rest + 1
  if rest % 100 == 0 then keepRun() end
  slow = slow + 1
  if slow % 10 == 1 then
    local g, l = gearText(), listText()
    if g then say(1, g) end
    if l then say(2, l) end
    local q = questText()
    if q then say(4, q) end
  end
  turn = turn + 1
  if turn % 2 == 0 then
    for _, ch in ipairs({ 3, 2, 1, 4 }) do -- what is rolled for goes first
      local t = texts[ch]
      if t and t.left > 0 then return send(ch, page(ch, t)) end
    end
    if turn % 40 == 0 then for _, t in pairs(texts) do t.left = 1 end end -- again now and then: the app may have started later
  end
  send(0, status())
end

function ns.liveLoot(text) say(3, text) end
function ns.isLive() return strip ~= nil and strip:IsShown() end

local function build()
  strip = CreateFrame("Frame", "GearCompassStrip", WorldFrame) -- also there when the interface is hidden
  strip:SetFrameStrata("TOOLTIP")
  strip:SetFrameLevel(9000)
  strip:SetSize(COLS * SIZE, ROWS * SIZE)
  strip:SetPoint("TOPLEFT", WorldFrame, "TOPLEFT", 0, 0)
  for i = 1, COLS * ROWS do
    local t = strip:CreateTexture(nil, "OVERLAY")
    t:SetSize(SIZE, SIZE)
    t:SetPoint("TOPLEFT", (i - 1) % COLS * SIZE, -floor((i - 1) / COLS) * SIZE)
    if t.SetSnapToPixelGrid then t:SetSnapToPixelGrid(true) t:SetTexelSnappingBias(0) end
    t:SetColorTexture(DARK, DARK, DARK, 1)
    cells[i] = t
  end
end
-- one unit of the strip is one pixel of the screen
local function rescale()
  local _, h = 0, 0
  if GetPhysicalScreenSize then _, h = GetPhysicalScreenSize() end
  if strip and h and h > 0 then strip:SetScale(768 / h) end
end

function ns.setupLive()
  if ns.me then
    before = {}
    for id, e in pairs(ns.me.list) do before[id] = { l = e.l, n = e.n, g = e.g } end
  end
  if not ns.app.live then return end
  always = ns.app.live ~= "dungeon"
  build()
  strip:Hide()
  rescale()
  local f = CreateFrame("Frame")
  local on = {}
  function on.QUEST_TURNED_IN(id) if type(id) == "number" and not secret(id) then turned[#turned + 1] = id end end
  function on.CHAT_MSG_SYSTEM(text) -- "Stratholme has been reset."
    local run = ns.me and ns.me.run
    if not run or not run.name or secret(text) or type(INSTANCE_RESET_SUCCESS) ~= "string" then return end
    if text == INSTANCE_RESET_SUCCESS:format(run.name) and not dungeon() then ns.me.run = nil end
  end
  function on.PLAYER_TARGET_CHANGED()
    local guid = plain(UnitGUID, "target")
    if not unsure or type(guid) ~= "string" or not dungeon() then return end
    local map, uid = guid:match("^Creature%-%d+%-%d+%-(%d+)%-(%d+)%-")
    if not uid or tonumber(map) ~= lastMap then return end
    local run = ns.me and ns.me.run
    if run and run.map == lastMap and run.uid and run.uid ~= uid then kills = {} end
    unsure = false
    keepRun(uid)
  end
  on.UI_SCALE_CHANGED, on.DISPLAY_SIZE_CHANGED = rescale, rescale
  function on.ENCOUNTER_START(id) if type(id) == "number" and not secret(id) then fight = id end end
  function on.ENCOUNTER_END(id, _, _, _, won)
    if type(id) ~= "number" or secret(id) then fight = 0 return end
    if not secret(won) and (won == 1 or won == true) then
      local seen
      for _, k in ipairs(kills) do seen = seen or k == id end
      if not seen then kills[#kills + 1] = id; keepRun() end
    end
    fight = 0
  end
  f:SetScript("OnEvent", function(_, e, ...) on[e](...) end)
  for e in pairs(on) do pcall(f.RegisterEvent, f, e) end
  local function loop() pcall(tick) C_Timer.After(0.1, loop) end
  loop()
end
