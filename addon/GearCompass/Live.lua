local _, ns = ...
local try, secret, plain, dungeon = ns.try, ns.secret, ns.plain, ns.inDungeon
-- The live link to the app: a line along the upper edge of the screen, one pixel high and 384 long, black or nearly black,
-- a bit each. The app looks at that corner; nothing can come back this way. Where the game scales its picture to the
-- screen the dots would run into each other; then the app has it drawn larger, as 96 x 4 squares. Keep it in step with strip.go, where the layout is described.
local COLS, ROWS, SIZE, BYTES = 384, 1, 1, 48
local BLUE = 0.2 -- the eye sees next to nothing of a dark blue, the app reads it well
local floor = math.floor
local strip, cells, shown = nil, {}, {}
local seq, turn = 0, 0
local texts, queue = {}, {}
local always -- also outside of dungeons
local before
local inDungeon, linger, HELLO = false, 0, 150 -- ticks
local walked, walkedAt = 0, nil -- yards on foot
local news = 0 -- what has happened since the game last wrote its log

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
        cells[(i - 1) * 8 + k + 1]:SetColorTexture(0, 0, floor(v / 2 ^ (7 - k)) % 2 == 1 and BLUE or 0, 1)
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

local function status()
  local map, inside, fight, kills = ns.runCheck()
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
  d[41] = floor(walked * 2) % 256 -- so the app can move the arrow on until the game tells the next place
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

-- the strip is there while you are in a dungeon or raid, and while you run back to your body; also for a moment after the
-- first loading screen, because no file says who has just logged in
local function wanted()
  if always then return true end
  if dungeon() then inDungeon = true return true end
  if inDungeon and not plain(UnitIsDeadOrGhost, "player") then inDungeon = false end
  return inDungeon
end

-- How far the player has come. In dungeons the game tells neither place nor direction, only how fast one moves.
local function walk()
  local now = GetTime()
  local speed = plain(GetUnitSpeed, "player")
  if type(speed) ~= "number" then speed = plain(IsPlayerMoving) and 7 or 0 end
  if walkedAt then
    local d = speed * math.min(0.5, now - walkedAt)
    walked, news = (walked + d) % 128, news + d
  end
  walkedAt = now
  -- a fight or some steps: the log has a new place by now
  if plain(UnitAffectingCombat, "player") then news = news + 1 end
  if news >= 10 and ns.writeLog() then news = 0 end
end

local slow, whose, TURNS = 0, 0, { 1, 2, 4, 5, 6 }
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
  walk()
  slow = slow + 1
  if slow % 10 == 1 then
    local g, l = gearText(), listText()
    if g then say(1, g) end
    if l then say(2, l) end
    local q = questText()
    if q then say(4, q) end
    local r = ns.runText()
    if r then say(5, r) end
    r = ns.rollText()
    if r then say(6, r) end
  end
  turn = turn + 1
  if turn % 2 == 0 then
    local r = texts[3] -- what is rolled for goes first, the others take turns
    if r and r.left > 0 then return send(3, page(3, r)) end
    for _ = 1, #TURNS do
      whose = whose % #TURNS + 1
      local t = texts[TURNS[whose]]
      if t and t.left > 0 then return send(TURNS[whose], page(TURNS[whose], t)) end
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
    t:SetColorTexture(0, 0, 0, 1)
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
  if ns.app.big then COLS, ROWS, SIZE = 96, 4, 3 end
  build()
  strip:Hide()
  rescale()
  local f = CreateFrame("Frame")
  local on = {}
  function on.QUEST_TURNED_IN(id) if type(id) == "number" and not secret(id) then turned[#turned + 1] = id end end
  on.UI_SCALE_CHANGED, on.DISPLAY_SIZE_CHANGED = rescale, rescale
  local function hello(e) f:UnregisterEvent(e) linger = HELLO end
  function on.PLAYER_ENTERING_WORLD() hello("PLAYER_ENTERING_WORLD") end
  function on.LOADING_SCREEN_DISABLED() hello("LOADING_SCREEN_DISABLED") end -- comes a little later, when there is something to see
  f:SetScript("OnEvent", function(_, e, ...) on[e](...) end)
  for e in pairs(on) do pcall(f.RegisterEvent, f, e) end
  local function loop() pcall(tick) C_Timer.After(0.1, loop) end
  loop()
end
