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
function ns.spec()
  local s = ns.specs()
  return s and (s[ns.specIndex or 1] or s[1])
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
  local me, spec = ns.me, ns.spec()
  if not me or not spec or not me.equip then return nil end
  if R and R.spec == spec then return R end
  local t, level = table_of(spec), UnitLevel("player")
  R = { spec = spec, t = t, modes = {}, worn = {}, n = {}, owned = {} }
  for k in pairs(spec.hands) do R.modes[k] = true end
  local equip, bag, bank = me.equip, me.bag or {}, me.bank or {}
  local function extra(id)
    local x = 0
    for k, v in pairs(me.extra and me.extra[id] or {}) do x = x + (spec.w[k] or 0) * v end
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
  local inv, equip = r.inv(id), ns.me.equip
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

local function done(id) return try(C_QuestLog.IsQuestFlaggedCompleted, id) == true end

-- rows for the window: { head = text } or { id, gain, over, beaten, chance }
function ns.lootRows(list)
  local rows, total, top = {}, 0, {}
  local lang, seen = ns.lang(), {}
  local side = UnitFactionGroup("player") == "Alliance" and 1 or 2
  local bit = 2 ^ ((ns.me.class or 1) - 1)
  local function add(head, ids, step, chances)
    local part = {}
    for i = 1, #ids, step do
      local id = ids[i]
      local g, over, beaten = ns.gain(id)
      local goal = ns.has(id) and (ns.me.count and ns.me.count[id] or 0) == 0
      if g or goal then
        part[#part + 1] = { id = id, gain = g, over = over, beaten = beaten, goal = goal, chance = chances and ids[i + 1] or 0, from = head }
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
      rows[#rows + 1] = { head = head }
      for _, p in ipairs(part) do rows[#rows + 1] = p end
    end
  end
  for _, i in ipairs(list) do
    local pre = #list > 1 and i[lang] .. ": " or ""
    for _, b in ipairs(i.b) do
      add(pre .. (b.k == "trash" and L.trash or b.k == "shared" and L.shared or b[lang]), b, 2, true)
    end
  end
  if list[1] then
    for _, q in ipairs(list[1].q) do
      local class = q.cl == 0 or q.cl % (bit * 2) >= bit
      if class and (q.side == 0 or q.side == side) and q.min <= UnitLevel("player") and (q.rep or not done(q.id)) then
        add(L.quest:format(q[lang]), q, 1)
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

local banner
local function showBanner(list, total, top)
  if not banner then
    banner = CreateFrame("Button", nil, UIParent, "BackdropTemplate")
    banner:SetSize(360, 96)
    banner:SetPoint("TOP", 0, -140)
    banner:SetFrameStrata("HIGH")
    banner.bg = banner:CreateTexture(nil, "BACKGROUND")
    banner.bg:SetAllPoints()
    banner.bg:SetColorTexture(0.07, 0.10, 0.13, 0.94)
    banner.line = banner:CreateTexture(nil, "ARTWORK")
    banner.line:SetColorTexture(0.88, 0.71, 0.32, 1)
    banner.line:SetSize(3, 96)
    banner.line:SetPoint("LEFT")
    banner.title = banner:CreateFontString(nil, "OVERLAY", "GameFontNormal")
    banner.title:SetPoint("TOPLEFT", 14, -9)
    banner.text = banner:CreateFontString(nil, "OVERLAY", "GameFontHighlightSmall")
    banner.text:SetPoint("TOPLEFT", 14, -29)
    banner.text:SetWidth(334)
    banner.text:SetJustifyH("LEFT")
    banner:SetScript("OnClick", function(self) self:Hide(); ns.openDungeon() end)
  end
  local lang = ns.lang()
  banner.title:SetText(L.upgrades:format(total, list[1][lang]))
  local t = {}
  for i = 1, math.min(3, #top) do
    local name, q = ns.item(top[i].id)
    t[i] = ns.color(q) .. name .. "|r  +" .. top[i].gain .. "  " .. top[i].from
  end
  t[#t + 1] = "|cff9db0bd" .. L.showall .. "|r"
  banner.text:SetText(table.concat(t, "\n"))
  banner:Show()
  local mark = {}
  banner.mark = mark
  C_Timer.After(15, function() if banner.mark == mark then banner:Hide() end end)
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
