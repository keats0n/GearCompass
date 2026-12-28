local _, ns = ...
local L, try, secret, plain = ns.L, ns.try, ns.secret, ns.plain
-- Something from the list has dropped: a small banner next to the window where it is rolled for or picked up.
local pool, live = {}, {}

local function build()
  local f = CreateFrame("Button", nil, UIParent)
  f:SetSize(286, 62)
  f:SetFrameStrata("DIALOG")
  f:SetClampedToScreen(true)
  local base = ns.flat(f, "BACKGROUND", 0, 0.05, 0.04, 0.03, 0.97)
  base:SetAllPoints()
  f.bg = ns.pic(f, nil, "BACKGROUND", 1)
  f.bg:SetAllPoints()
  local dim = ns.flat(f, "BACKGROUND", 2, 0.03, 0.02, 0.015, 0.55)
  dim:SetAllPoints()
  ns.frame(f, 20)
  f.glow = ns.pic(f, "fade", "BORDER")
  f.glow:SetAllPoints()
  f.glow:SetVertexColor(1, 0.79, 0.29, 0.28)
  f.icon = ns.icon(f, 40)
  f.icon.edge:SetPoint("LEFT", 12, 0)
  f.star = ns.star(f, 18)
  f.star:SetPoint("TOPLEFT", 60, -9)
  f.star:mark(true)
  f.head = ns.text(f, "head")
  f.head:SetPoint("TOPLEFT", 82, -9)
  f.head:SetPoint("TOPRIGHT", -14, -9)
  f.name = ns.text(f, "bold")
  f.name:SetPoint("BOTTOMLEFT", 61, 11)
  f.name:SetPoint("BOTTOMRIGHT", -14, 11)
  f.arrow = ns.pic(f, "arrow", "OVERLAY", 3)
  f.arrow:SetSize(22, 22)
  if f.CreateAnimationGroup then
    local g = f:CreateAnimationGroup()
    local a = g:CreateAnimation("Alpha")
    a:SetFromAlpha(0) a:SetToAlpha(1) a:SetDuration(0.25)
    f.fade = g
  end
  f:SetScript("OnClick", function(self) self:Hide() end)
  f:SetScript("OnEnter", function(self) ns.tooltip(self, self.id) end)
  f:SetScript("OnLeave", ns.tooltipHide)
  return f
end

local function put(key, id, head, side)
  local f = live[key]
  if f and f.key == key then f:Hide() end -- the same one, in a new place
  f = nil
  for _, x in ipairs(pool) do if not x:IsShown() then f = x break end end
  if not f then f = build(); pool[#pool + 1] = f end
  local name, q = ns.item(id)
  local s = ns.source(id)
  f.id, f.key = id, key
  live[key] = f
  ns.art(f.bg, s and s.inst or {}, 286, 62)
  f.icon:set(id, q)
  f.name:SetText(name)
  f.name:SetTextColor(ns.tone(q))
  f.head:SetText(head)
  f.arrow:SetShown(side ~= nil)
  f:ClearAllPoints()
  f.arrow:ClearAllPoints()
  if side then
    -- on the side with more room, and the arrow points at the window
    local c = side:GetCenter()
    local left = c and c * side:GetEffectiveScale() > UIParent:GetWidth() * UIParent:GetEffectiveScale() / 2
    if left == nil then left = true end
    f:SetPoint(left and "RIGHT" or "LEFT", side, left and "LEFT" or "RIGHT", left and -20 or 20, 0)
    f.arrow:SetPoint("CENTER", f, left and "RIGHT" or "LEFT", left and 12 or -12, 0)
    if left then f.arrow:SetTexCoord(0, 1, 0, 1) else f.arrow:SetTexCoord(1, 0, 0, 1) end
  else
    local n = 0
    for _, x in ipairs(pool) do if x ~= f and x:IsShown() and x.free then n = n + 1 end end
    f:SetPoint("TOP", UIParent, "TOP", 0, -190 - n * 72)
  end
  f.free = side == nil
  f:Show()
  if f.fade then f.fade:Play() end
  return f
end

local function away(key)
  local f = live[key]
  live[key] = nil
  if f and f.key == key then f:Hide() end
end
local function later(f, key, s) C_Timer.After(s, function() if live[key] == f and f.key == key then away(key) end end) end
local function sound() if PlaySound then try(PlaySound, SOUNDKIT and SOUNDKIT.UI_EPICLOOT_TOAST or 31578) end end
local function wanted(id) return id and not secret(id) and ns.has(id) and not ns.done(id) end

-- the game's own window for a roll; other addons bring their own, then the banner stands on its own
local function rollFrame(roll)
  for i = 1, (NUM_GROUP_LOOT_FRAMES or 4) do
    local f = _G["GroupLootFrame" .. i]
    if f and f:IsShown() and f.rollID == roll then return f end
  end
end

local rolls = {}
local function tell() -- the app shows what is being rolled for
  local l = {}
  for _, id in pairs(rolls) do l[#l + 1] = id end
  table.sort(l)
  if ns.liveLoot then ns.liveLoot(table.concat(l, ",")) end
end

local on = {}
function on.START_LOOT_ROLL(roll)
  if secret(roll) then return end
  local link = try(GetLootRollItemLink, roll)
  local id = type(link) == "string" and not secret(link) and ns.parseItem(link)
  if not id then return end
  rolls[roll] = id
  tell()
  if not wanted(id) then return end
  sound()
  put("roll" .. roll, id, L.drops)
  -- the window opens a moment after the event
  for _, s in ipairs({ 0, 0.2, 0.6 }) do
    C_Timer.After(s, function()
      local side, f = rollFrame(roll), live["roll" .. roll]
      if side and f and f.free then put("roll" .. roll, id, L.drops, side) end
    end)
  end
end
function on.CANCEL_LOOT_ROLL(roll)
  if secret(roll) then return end
  rolls[roll] = nil
  tell()
  away("roll" .. roll)
end
on.CANCEL_ALL_LOOT_ROLLS = function() for r in pairs(rolls) do away("roll" .. r) end rolls = {}; tell() end
function on.LOOT_OPENED()
  local n = 0
  for i = 1, (plain(GetNumLootItems) or 0) do
    local link = try(GetLootSlotLink, i)
    local id = type(link) == "string" and not secret(link) and ns.parseItem(link)
    if wanted(id) then
      n = n + 1
      if n == 1 then sound() end
      local f = put("loot" .. n, id, L.drops, LootFrame and LootFrame:IsShown() and LootFrame or nil)
      if n > 1 and not f.free then
        local p = live["loot" .. (n - 1)]
        f:ClearAllPoints()
        f:SetPoint("TOP", p, "BOTTOM", 0, -10)
        f.arrow:Hide()
      end
      later(f, "loot" .. n, 60)
    end
  end
end
function on.LOOT_CLOSED() for i = 1, 20 do away("loot" .. i) end end

-- won, bought, made or picked up: it is ticked off
function ns.gotItem(id)
  sound()
  local f = put("got" .. id, id, L.got)
  later(f, "got" .. id, 8)
  if ns.refresh then ns.refresh() end
end

function ns.testAlert() -- /gc test: how it will look
  local id = next(ns.list()) or 12968
  later(put("test", id, L.drops .. " (" .. L.test .. ")"), "test", 10)
  sound()
end

function ns.setupAlert()
  local f = CreateFrame("Frame")
  f:SetScript("OnEvent", function(_, e, ...) if on[e] then on[e](...) end end)
  for e in pairs(on) do pcall(f.RegisterEvent, f, e) end
end
