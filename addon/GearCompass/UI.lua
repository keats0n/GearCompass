local _, ns = ...
local L = ns.L
local ROW, W, H = 36, 460, 540
local win, box, content, scroll, status, syncBtn, hint, tabGoals, tabDungeon, specBtn, sub
local rows = {}
local results              -- hits of the search box
local tab = "goals"
local picked               -- instance chosen by hand on the dungeon tab

local function row(i)
  if rows[i] then return rows[i] end
  local r = CreateFrame("Button", nil, content)
  r:SetSize(W - 50, ROW)
  r:SetPoint("TOPLEFT", 0, -(i - 1) * ROW)
  r.hl = r:CreateTexture(nil, "HIGHLIGHT")
  r.hl:SetAllPoints()
  r.hl:SetColorTexture(1, 1, 1, 0.06)
  r.icon = r:CreateTexture(nil, "ARTWORK")
  r.icon:SetSize(28, 28)
  r.icon:SetPoint("LEFT", 4, 0)
  r.icon:SetTexCoord(0.08, 0.92, 0.08, 0.92)
  r.head = r:CreateFontString(nil, "OVERLAY", "GameFontNormal")
  r.head:SetPoint("BOTTOMLEFT", 4, 5)
  r.head:SetPoint("RIGHT", -4, 0)
  r.head:SetJustifyH("LEFT")
  r.head:SetWordWrap(false)
  r.name = r:CreateFontString(nil, "OVERLAY", "GameFontHighlight")
  r.name:SetPoint("TOPLEFT", 40, -4)
  r.name:SetPoint("RIGHT", -96, 0)
  r.name:SetJustifyH("LEFT")
  r.name:SetWordWrap(false)
  r.info = r:CreateFontString(nil, "OVERLAY", "GameFontDisableSmall")
  r.info:SetPoint("TOPLEFT", 40, -20)
  r.info:SetPoint("RIGHT", -34, 0)
  r.info:SetJustifyH("LEFT")
  r.info:SetWordWrap(false)
  r.tag = r:CreateFontString(nil, "OVERLAY", "GameFontGreenSmall")
  r.tag:SetPoint("TOPRIGHT", -34, -5)
  r.del = CreateFrame("Button", nil, r, "UIPanelCloseButton")
  r.del:SetSize(22, 22)
  r.del:SetPoint("RIGHT", -4, 0)
  r.del:SetScript("OnClick", function() ns.remove(r.id) end)
  r:SetScript("OnEnter", function(self)
    if not self.id then return end
    GameTooltip:SetOwner(self, "ANCHOR_RIGHT")
    GameTooltip:SetHyperlink("item:" .. self.id)
    GameTooltip:Show()
  end)
  r:SetScript("OnLeave", function() GameTooltip:Hide() end)
  r:SetScript("OnClick", function(self)
    if self.click then return self.click() end
    if self.id and IsModifiedClick("CHATLINK") then
      local _, link = C_Item.GetItemInfo(self.id)
      if link then HandleModifiedItemClick(link) end
    end
  end)
  rows[i] = r
  return r
end

local function blank(i)
  local r = row(i)
  r.id, r.click = nil, nil
  r.head:SetText("") r.name:SetText("") r.info:SetText("") r.tag:SetText("")
  r.icon:Hide()
  r.del:Hide()
  r:Show()
  return r
end

local function itemRow(i, id)
  local r = blank(i)
  local name, q = ns.item(id)
  r.id = id
  r.name:SetText(ns.color(q) .. name .. "|r")
  r.icon:SetTexture(C_Item.GetItemIconByID and C_Item.GetItemIconByID(id) or 134400)
  r.icon:Show()
  return r
end

local function drawGoals()
  local n = 0
  local function line(id, hit)
    n = n + 1
    local r = itemRow(n, id)
    local _, _, rl = ns.item(id)
    local info = ns.app.info and ns.app.info[id]
    r.tag:SetText((ns.me.count and ns.me.count[id] or 0) > 0 and L.have or "")
    r.info:SetText(info and info[ns.lang()] or (rl and rl > 0 and (LEVEL .. " " .. rl) or ""))
    if hit then
      r.click = function() ns.add(id); box:SetText(""); box:ClearFocus() end
    else
      r.del:Show()
    end
  end
  if results then
    for _, e in ipairs(results) do line(e.id, true) end
  else
    local ids = {}
    for id in pairs(ns.list()) do ids[#ids + 1] = id end
    table.sort(ids, function(a, b)
      local ta, tb = ns.list()[a].t or 0, ns.list()[b].t or 0
      if ta ~= tb then return ta > tb end
      return a < b
    end)
    for _, id in ipairs(ids) do line(id, false) end
  end
  return n, n > 0 and "" or (results and L.noresult or L.empty)
end

local function drawDungeon()
  local spec = ns.spec()
  if not spec then return 0, L.needsync end
  local lang, level = ns.lang(), UnitLevel("player")
  local list = picked and { picked } or (ns.here and ns.instancesOn(ns.here)) or {}
  local n = 0
  if #list == 0 then
    sub:SetText(L.choose)
    local all = {}
    for _, i in ipairs(ns.instances()) do if i.min <= level then all[#all + 1] = i end end
    for k = #all, 1, -1 do
      local i = all[k]
      n = n + 1
      local r = blank(n)
      local _, total = ns.lootRows({ i })
      r.head:SetText(i[lang])
      r.tag:SetText(total > 0 and "+" .. total or "")
      r.click = function() picked = i; scroll:SetVerticalScroll(0); ns.refresh() end
    end
    return n, ""
  end
  sub:SetText(#list == 1 and list[1][lang] or list[1][lang]:gsub("%s*[%-%(].*$", ""))
  local data, total = ns.lootRows(list)
  if not ns.here or picked then
    n = 1
    local r = blank(1)
    r.head:SetText("|cff9db0bd< " .. L.back .. "|r")
    r.click = function() picked = nil; scroll:SetVerticalScroll(0); ns.refresh() end
  end
  for _, d in ipairs(data) do
    n = n + 1
    if d.head then
      blank(n).head:SetText(d.head)
    else
      local r = itemRow(n, d.id)
      local t = {}
      if d.goal then t[#t + 1] = "|cffe0b452" .. L.goals .. "|r" end
      if d.beaten then t[#t + 1] = L.inbags:format((ns.item(d.beaten)))
      elseif d.gain then t[#t + 1] = d.over and L.replaces:format((ns.item(d.over))) or L.empty_slot end
      if d.chance > 0 then t[#t + 1] = d.chance .. " %" end
      r.info:SetText(table.concat(t, ", "))
      r.tag:SetText(d.gain and not d.beaten and ("+" .. d.gain .. " " .. L[spec.unit]) or "")
      if not ns.has(d.id) then r.click = function() if not IsModifiedClick() then ns.add(d.id) end end end
    end
  end
  return n, (total == 0 and #data == 0) and L.noups or ""
end

function ns.refresh()
  if not win or not win:IsShown() then return end
  local goals = tab == "goals"
  box:SetShown(goals)
  sub:SetShown(not goals)
  sub:SetText("")
  tabGoals:SetEnabled(not goals)
  tabDungeon:SetEnabled(goals)
  local specs, spec = ns.specs(), ns.spec()
  specBtn:SetShown(not goals and spec ~= nil)
  if spec then specBtn:SetText(spec[ns.lang()]) specBtn:SetEnabled(specs[2] ~= nil) end
  local n, msg
  if goals then n, msg = drawGoals() else n, msg = drawDungeon() end
  for i = n + 1, #rows do rows[i]:Hide() end
  content:SetHeight(math.max(1, n * ROW))
  hint:SetText(msg)
  tabGoals:SetText(L.goals)
  tabDungeon:SetText(L.dungeon)
  syncBtn:SetText(L.sync)
  box.ph:SetText(L.search)
  box.ph:SetShown(box:GetText() == "")
  msg = ""
  if ns.dirty then msg = L.pending:format(L.sync)
  elseif not goals and specs and UnitLevel("player") >= 60 and not specs.top then msg = L.stale
  elseif goals and not next(ns.app.info or {}) and next(ns.list()) then msg = L.noapp:format(L.sync)
  elseif goals and next(ns.me.skills or {}) and not next(ns.me.scanned or {}) then msg = L.openprof end
  status:SetText(msg)
end

local function onText(self)
  local text = self:GetText()
  self.ph:SetShown(text == "")
  local id = ns.parseItem(text)
  if text == "" then results = nil
  elseif id then results = { { id = id } }
  elseif #text >= 2 then results = ns.search(text, 60)
  else results = nil end
  scroll:SetVerticalScroll(0)
  ns.refresh()
end

local function button(w, h)
  local b = CreateFrame("Button", nil, win, "UIPanelButtonTemplate")
  b:SetSize(w, h)
  return b
end

local function build()
  win = CreateFrame("Frame", "GearCompassFrame", UIParent, "BasicFrameTemplateWithInset")
  win:SetSize(W, H)
  local p = GearCompassDB.pos
  if p then win:SetPoint(p[1], UIParent, p[2], p[3], p[4]) else win:SetPoint("CENTER") end
  win:SetFrameStrata("HIGH")
  win:SetMovable(true)
  win:SetClampedToScreen(true)
  win:EnableMouse(true)
  win:RegisterForDrag("LeftButton")
  win:SetScript("OnDragStart", win.StartMoving)
  win:SetScript("OnDragStop", function(self)
    self:StopMovingOrSizing()
    local a, _, b, x, y = self:GetPoint()
    GearCompassDB.pos = { a, b, x, y }
  end)
  if UISpecialFrames then table.insert(UISpecialFrames, "GearCompassFrame") end
  local title = win:CreateFontString(nil, "OVERLAY", "GameFontHighlight")
  title:SetPoint("TOP", 0, -5)
  title:SetText(L.title)

  tabGoals, tabDungeon, specBtn = button(110, 24), button(110, 24), button(150, 24)
  tabGoals:SetPoint("TOPLEFT", 14, -30)
  tabDungeon:SetPoint("TOPLEFT", 128, -30)
  specBtn:SetPoint("TOPRIGHT", -14, -30)
  tabGoals:SetScript("OnClick", function() tab = "goals"; scroll:SetVerticalScroll(0); ns.refresh() end)
  tabDungeon:SetScript("OnClick", function() tab = "dungeon"; scroll:SetVerticalScroll(0); ns.refresh() end)
  specBtn:SetScript("OnClick", function() ns.specIndex = ns.specIndex == 2 and 1 or 2; ns.changed() end)

  box = CreateFrame("EditBox", "GearCompassSearch", win, "InputBoxTemplate")
  box:SetSize(W - 40, 24)
  box:SetPoint("TOPLEFT", 22, -60)
  box:SetAutoFocus(false)
  box:SetMaxLetters(300)
  box.ph = box:CreateFontString(nil, "OVERLAY", "GameFontDisableSmall")
  box.ph:SetPoint("LEFT", 2, 0)
  sub = win:CreateFontString(nil, "OVERLAY", "GameFontNormalLarge")
  sub:SetPoint("TOPLEFT", 18, -64)

  scroll = CreateFrame("ScrollFrame", "GearCompassScroll", win, "UIPanelScrollFrameTemplate")
  scroll:SetPoint("TOPLEFT", 12, -92)
  scroll:SetPoint("BOTTOMRIGHT", -34, 58)
  content = CreateFrame("Frame", nil, scroll)
  content:SetSize(W - 50, 1)
  scroll:SetScrollChild(content)
  hint = win:CreateFontString(nil, "OVERLAY", "GameFontDisable")
  hint:SetPoint("TOP", scroll, "TOP", 0, -40)
  hint:SetWidth(W - 100)

  box:SetScript("OnTextChanged", onText)
  box:SetScript("OnEscapePressed", function(self) self:SetText(""); self:ClearFocus() end)
  box:SetScript("OnEnterPressed", function(self)
    if results and results[1] then ns.add(results[1].id); self:SetText("") end
    self:ClearFocus()
  end)
  -- drop an item from the bags on the window
  local function drop()
    local kind, id = GetCursorInfo()
    if kind == "item" then ClearCursor(); ns.add(id) end
  end
  win:SetScript("OnReceiveDrag", drop)
  win:SetScript("OnMouseUp", drop)
  box:SetScript("OnReceiveDrag", drop)

  status = win:CreateFontString(nil, "OVERLAY", "GameFontHighlightSmall")
  status:SetPoint("BOTTOMLEFT", 16, 14)
  status:SetWidth(W - 210)
  status:SetHeight(32)
  status:SetJustifyH("LEFT")
  syncBtn = button(160, 26)
  syncBtn:SetPoint("BOTTOMRIGHT", -14, 16)
  syncBtn:SetScript("OnClick", ns.sync)
  syncBtn:SetScript("OnEnter", function(self)
    GameTooltip:SetOwner(self, "ANCHOR_TOP")
    GameTooltip:SetText(L.sync)
    GameTooltip:AddLine(L.syncTip, 1, 1, 1, true)
    GameTooltip:Show()
  end)
  syncBtn:SetScript("OnLeave", function() GameTooltip:Hide() end)
  win:SetScript("OnShow", function() ns.refresh() end)
end

function ns.toggle()
  if not ns.me then return end
  if win then win:SetShown(not win:IsShown()) return end
  build()
  win:Show()
  if ns.here and ns.spec() then tab = "dungeon" end
  ns.refresh()
end

function ns.openDungeon()
  if not ns.me then return end
  if not win then build() end
  tab, picked = "dungeon", nil
  win:Show()
  ns.refresh()
end

-- shift-click into the search box
if HandleModifiedItemClick then
  hooksecurefunc("HandleModifiedItemClick", function(link)
    if link and box and box:HasFocus() and IsModifiedClick("CHATLINK") then box:SetText(link) end
  end)
end
function ns.setupUI()
  local b = CreateFrame("Button", "GearCompassMinimapButton", Minimap)
  b:SetSize(31, 31)
  b:SetFrameStrata("MEDIUM")
  b:SetFrameLevel(8)
  local icon = b:CreateTexture(nil, "BACKGROUND")
  icon:SetSize(19, 19)
  icon:SetPoint("CENTER", 0, 1)
  icon:SetTexture("Interface\\Icons\\INV_Misc_Map_01")
  icon:SetTexCoord(0.08, 0.92, 0.08, 0.92)
  local ring = b:CreateTexture(nil, "OVERLAY")
  ring:SetSize(53, 53)
  ring:SetPoint("TOPLEFT")
  ring:SetTexture("Interface\\Minimap\\MiniMap-TrackingBorder")
  b:SetHighlightTexture("Interface\\Minimap\\UI-Minimap-ZoomButton-Highlight")
  local function place()
    local a = math.rad(GearCompassDB.angle or 200)
    local r = Minimap:GetWidth() / 2 + 8
    b:ClearAllPoints()
    b:SetPoint("CENTER", Minimap, "CENTER", math.cos(a) * r, math.sin(a) * r)
  end
  b:RegisterForDrag("LeftButton")
  b:SetScript("OnDragStart", function(self)
    self:SetScript("OnUpdate", function()
      local mx, my = Minimap:GetCenter()
      local x, y = GetCursorPosition()
      local s = Minimap:GetEffectiveScale()
      GearCompassDB.angle = math.deg(math.atan2(y / s - my, x / s - mx))
      place()
    end)
  end)
  b:SetScript("OnDragStop", function(self) self:SetScript("OnUpdate", nil) end)
  b:SetScript("OnClick", ns.toggle)
  b:SetScript("OnEnter", function(self)
    GameTooltip:SetOwner(self, "ANCHOR_LEFT")
    GameTooltip:SetText(L.title)
    GameTooltip:AddLine(L.minimap, 1, 1, 1)
    GameTooltip:Show()
  end)
  b:SetScript("OnLeave", function() GameTooltip:Hide() end)
  place()
end
