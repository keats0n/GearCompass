local _, ns = ...
local L = ns.L
local W, H = 480, 620
local win, hero, box, content, scroll, bar, thumb, status, syncBtn, hint, tabGoals, tabDungeon, specBtn, backBtn
local rows = {}
local results              -- hits of the search box
local tab = "goals"
local picked               -- instance chosen by hand on the dungeon tab
local browse               -- the list of all dungeons, although the player is inside one
local used                 -- height of the rows drawn
local listBtn, menu
local edit                 -- small window at a row: list and amount
local loMenu               -- choose the gear that upgrades are worked out for
local function onList(e) local c = ns.me.cur; return not c or (e.l or "") == c end -- cur: nil for all, "" for the first list
local listName = ns.listName

-- ------------------------------------------------------------------ rows
local function row(i)
  if rows[i] then return rows[i] end
  local r = CreateFrame("Button", nil, content)
  r.tint = ns.pic(r, "fade", "BACKGROUND", 1)
  r.tint:SetPoint("TOPLEFT", 0, -1)
  r.tint:SetPoint("BOTTOMRIGHT", 0, 1)
  r.hl = ns.pic(r, "fade", "HIGHLIGHT")
  r.hl:SetAllPoints()
  r.hl:SetVertexColor(1, 0.85, 0.5, 0.16)
  r.icon = ns.icon(r, 34)
  r.icon.edge:SetPoint("LEFT", 5, 0)
  r.view = ns.pic(r, nil, "ARTWORK", 1)       -- landscape of a dungeon
  r.view:SetSize(72, 30)
  r.view:SetPoint("LEFT", 5, 0)
  r.view:SetTexCoord(0.5, 0.95, 0.08, 0.86)
  r.edge = ns.flat(r, "ARTWORK", 0, 0.66, 0.48, 0.19)
  r.edge:SetPoint("TOPLEFT", r.view, -1, 1)
  r.edge:SetPoint("BOTTOMRIGHT", r.view, 1, -1)
  r.sign = ns.pic(r, "signs", "ARTWORK")
  r.sign:SetSize(16, 16)
  r.sign:SetPoint("BOTTOMLEFT", 4, 6)
  r.sign:SetVertexColor(ns.GOLD[1], ns.GOLD[2], ns.GOLD[3])
  r.rule = ns.pic(r, "fade", "ARTWORK")
  r.rule:SetPoint("BOTTOMLEFT", 4, 1)
  r.rule:SetPoint("BOTTOMRIGHT", 0, 1)
  r.rule:SetHeight(1)
  r.rule:SetVertexColor(0.79, 0.59, 0.24, 0.8)
  r.side = ns.text(r, "small", "RIGHT")
  r.side:SetPoint("BOTTOMRIGHT", -8, 6)
  r.head = ns.text(r, "head")
  r.head:SetPoint("BOTTOMLEFT", 26, 5)
  r.head:SetPoint("BOTTOMRIGHT", r.side, "BOTTOMLEFT", -8, -1)
  r.place = ns.text(r, "bold")
  r.place:SetPoint("LEFT", 88, 0)
  r.place:SetPoint("RIGHT", -60, 0)
  r.tag = ns.text(r, "gain", "RIGHT")
  r.unit = ns.text(r, "small", "RIGHT")
  r.name = ns.text(r, "bold")
  r.name:SetPoint("TOPLEFT", 48, -5)
  r.name:SetPoint("TOPRIGHT", r.tag, "TOPLEFT", -8, 0)
  r.info = ns.text(r, "small")
  r.info:SetPoint("BOTTOMLEFT", 48, 5)
  r.info:SetPoint("BOTTOMRIGHT", r.unit, "BOTTOMLEFT", -8, 0)
  r.del = ns.closeButton(r, 18)
  r.del:SetPoint("RIGHT", -6, 0)
  r.del:SetScript("OnClick", function() ns.remove(r.id) end)
  r:SetScript("OnEnter", function(self)
    if not self.id then return end
    GameTooltip:SetOwner(self, "ANCHOR_RIGHT")
    GameTooltip:SetHyperlink("item:" .. self.id)
    if self.click then GameTooltip:AddLine(ns.has(self.id) and L.editTip or L.addTip, 0.88, 0.71, 0.32) end
    GameTooltip:Show()
  end)
  r:SetScript("OnLeave", function() GameTooltip:Hide() end)
  r:SetScript("OnClick", function(self)
    if self.id and IsModifiedClick("CHATLINK") then
      local _, link = C_Item.GetItemInfo(self.id)
      if link then HandleModifiedItemClick(link) end
    elseif self.click then self.click() end
  end)
  rows[i] = r
  return r
end

local function blank(i, h)
  local r = row(i)
  r.id, r.click = nil, nil
  for _, k in ipairs({ "head", "place", "name", "info", "tag", "unit", "side" }) do r[k]:SetText("") end
  for _, k in ipairs({ "tint", "icon", "view", "edge", "sign", "rule", "del" }) do r[k]:SetShown(false) end
  r.tag:SetTextColor(0.46, 0.88, 0.37)
  r:ClearAllPoints()
  r:SetPoint("TOPLEFT", 0, -used)
  r:SetSize(W - 40, h)
  used = used + h
  r.hl:SetAlpha(1)
  r:Show()
  return r
end

local function right(r, x)
  r.tag:ClearAllPoints()
  r.unit:ClearAllPoints()
  r.tag:SetPoint("TOPRIGHT", x, -5)
  r.unit:SetPoint("BOTTOMRIGHT", x, 5)
end

local function headRow(i, text, kind, side)
  local r = blank(i, 36)
  r.head:SetText(text)
  r.side:SetText(side or "")
  ns.sign(r.sign, kind)
  r.sign:Show()
  r.rule:Show()
  r.hl:SetAlpha(0)
  return r
end

local function itemRow(i, id)
  local r = blank(i, 42)
  local name, q = ns.item(id)
  r.id = id
  r.name:SetText(name)
  r.name:SetTextColor(ns.tone(q))
  r.icon:set(id, q)
  local a, b, c = ns.tone(q)
  r.tint:SetVertexColor(a, b, c, 0.10)
  r.tint:Show()
  right(r, -8)
  return r
end

-- ------------------------------------------------------------------ the two pages
local function top(scene, title, text)
  hero.bg:SetTexture("Interface\\AddOns\\GearCompass\\media\\" .. scene .. ".tga")
  hero.title:SetText(title)
  hero.sub:SetText(text)
end

local function drawGoals()
  local n, all, have = 0, 0, 0
  local owned = ns.me.count or {}
  if ns.me.cur and ns.me.cur ~= "" and not ns.knownList(ns.me.cur) then ns.me.cur = nil end
  for id, e in pairs(ns.list()) do
    if onList(e) then
      all = all + 1
      if ns.done(id) then have = have + 1 end
    end
  end
  top("scene_ruins", ns.me.cur and listName(ns.me.cur) or L.mygoals, all == 0 and "" or (all == 1 and L.oneItem or L.nItems:format(all)) .. (have > 0 and ", " .. L.nHave:format(have) or ""))
  local function line(id, hit)
    n = n + 1
    local r = itemRow(n, id)
    local _, _, rl = ns.item(id)
    local info = ns.app.info and ns.app.info[id]
    r.info:SetText(info and info[ns.lang()] or (rl and rl > 0 and (LEVEL .. " " .. rl) or ""))
    local e = ns.list()[id]
    r.tag:SetText(e and ns.done(id) and L.have or e and e.n and (owned[id] or 0) .. " / " .. e.n or "")
    if e and not ns.done(id) then r.tag:SetTextColor(ns.GOLD[1], ns.GOLD[2], ns.GOLD[3]) end -- green only when it is all there
    if e then r.click = function() edit:open(r, id) end end
    if hit and not e then
      r.click = function() ns.add(id, nil, ns.me.cur); box:SetText(""); box:ClearFocus() end
    elseif not hit then
      right(r, -32)
      r.del:Show()
    end
  end
  if results then
    for _, e in ipairs(results) do line(e.id, true) end
  else
    local ids = {}
    for id, e in pairs(ns.list()) do if onList(e) then ids[#ids + 1] = id end end
    table.sort(ids, function(a, b)
      local ta, tb = ns.list()[a].t or 0, ns.list()[b].t or 0
      if ta ~= tb then return ta > tb end
      return a < b
    end)
    for _, id in ipairs(ids) do line(id, false) end
  end
  return n, n > 0 and "" or (results and L.noresult or L.empty)
end

local function drawChoice(spec)
  local lang, level, n = ns.lang(), UnitLevel("player"), 0
  top("scene_keep", L.dungeons, L.choose)
  local all = {}
  for _, i in ipairs(ns.instances()) do if i.min <= level then all[#all + 1] = i end end
  for k = #all, 1, -1 do
    local i = all[k]
    n = n + 1
    local r = blank(n, 42)
    local _, total = ns.lootRows({ i })
    r.view:SetTexture("Interface\\AddOns\\GearCompass\\media\\" .. ns.scene(i.map) .. ".tga")
    r.view:Show()
    r.edge:Show()
    r.place:SetText(i[lang])
    r.tag:ClearAllPoints()
    r.tag:SetPoint("RIGHT", -10, 0)
    r.tag:SetText(total > 0 and "+" .. total or "")
    r.click = function() picked, browse = i, nil; scroll:to(0); ns.refresh() end
  end
  return n, ""
end

local function drawDungeon()
  local spec = ns.spec()
  if not spec then
    top("scene_keep", L.dungeons, "")
    return 0, ns.me.asked and L.again or L.needsync
  end
  local lang, n = ns.lang(), 0
  local list = picked and { picked } or (not browse and ns.here and ns.instancesOn(ns.here)) or {}
  if #list == 0 then return drawChoice(spec) end
  local data, total = ns.lootRows(list)
  local who = ns.loadoutName(ns.loadout())
  top(ns.scene(list[1].map), ns.place(list), total == 0 and L.noups or (total == 1 and L.oneFor or L.nFor):format(total == 1 and who or total, who))
  for _, d in ipairs(data) do
    n = n + 1
    if d.head then
      headRow(n, d.head, d.kind, d.wing)
    else
      local r = itemRow(n, d.id)
      local t = {}
      if d.goal then t[#t + 1] = "|cffffd36a" .. L.goal .. "|r" end
      if d.beaten then t[#t + 1] = L.inbags:format((ns.item(d.beaten)))
      elseif d.gain then t[#t + 1] = d.over and L.replaces:format((ns.item(d.over))) or L.empty_slot end
      if d.chance > 0 then table.insert(t, 1, ns.num(d.chance) .. " %") end
      r.info:SetText(table.concat(t, ", "))
      local up = d.gain and not d.beaten
      r.tag:SetText(up and "+" .. ns.num(d.gain) or "")
      r.unit:SetText(up and L[spec.unit] or "")
      r.click = function() if ns.has(d.id) then edit:open(r, d.id) elseif not IsModifiedClick() then ns.add(d.id) end end
    end
  end
  return n, #data == 0 and L.noups or ""
end

local function look(b, on)
  b.bg:SetShown(on)
  b.back:SetShown(on)
  for _, l in ipairs(b.lines) do l:SetShown(on) end
  b.mark:SetShown(on)
  b:SetEnabled(not on)
end

function ns.refresh()
  if not win or not win:IsShown() then return end
  local goals = tab == "goals"
  used = 0
  local n, msg
  if goals then n, msg = drawGoals() else n, msg = drawDungeon() end
  for i = n + 1, #rows do rows[i]:Hide() end
  if edit.id and not (edit.row.id == edit.id and edit.row:IsShown() and ns.has(edit.id)) then edit:close() end
  content:SetHeight(math.max(1, used))
  scroll:to(scroll.at)
  hint:SetText(msg)
  look(tabGoals, goals)
  look(tabDungeon, not goals)
  tabGoals.label:SetText(L.goals)
  tabDungeon.label:SetText(L.dungeon)
  syncBtn.label:SetText(L.sync)
  local specs, spec = ns.specs(), ns.spec()
  box.frame:SetShown(goals)
  listBtn:SetShown(goals)
  listBtn.label:SetText(ns.me.cur and listName(ns.me.cur) or L.all)
  if goals then loMenu:Hide() else menu:Hide() end
  box.ph:SetText(L.search)
  box.ph:SetShown(box:GetText() == "")
  specBtn:SetShown(not goals and spec ~= nil)
  if spec then
    local lo = ns.loadout()
    specBtn.label:SetText(lo.name and L.set:format(lo.name) or L.rated:format(spec[ns.lang()]))
    specBtn:SetEnabled(#ns.loadouts() > 1)
  end
  backBtn:SetShown(not goals and (picked ~= nil or ns.here ~= nil and not browse and #ns.instancesOn(ns.here) > 0))
  backBtn.label:SetText("‹ " .. L.back)
  hero.crest:SetShown(ns.media)
  ns.crest(hero.crest, ns.me.class)
  msg = ""
  if not ns.media then msg = L.relaunch
  elseif ns.dirty then msg = L.pending:format(L.sync)
  elseif ns.gearChanged() then msg = L.geared:format(L.sync)
  elseif not goals and specs and UnitLevel("player") >= 60 and not specs.top then msg = L.stale
  elseif goals and not next(ns.app.info or {}) and next(ns.list()) then msg = L.noapp:format(L.sync)
  elseif goals and next(ns.me.skills or {}) and not next(ns.me.scanned or {}) then msg = L.openprof
  elseif goals then
    for id in pairs(ns.list()) do if not ns.app.info[id] then msg = L.more break end end
  end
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
  scroll:to(0)
  ns.refresh()
end

-- ------------------------------------------------------------------ the window
local function buildScroll()
  local top, bottom = 188, 66
  scroll = CreateFrame("ScrollFrame", nil, win)
  scroll:SetPoint("TOPLEFT", 12, -top)
  scroll:SetPoint("BOTTOMRIGHT", -26, bottom)
  content = CreateFrame("Frame", nil, scroll)
  content:SetSize(W - 40, 1)
  scroll:SetScrollChild(content)
  local view = H - top - bottom
  bar = CreateFrame("Frame", nil, win)
  bar:SetPoint("TOPRIGHT", -10, -top)
  bar:SetSize(8, view)
  local track = ns.flat(bar, "BACKGROUND", 0, 0, 0, 0, 0.5)
  track:SetAllPoints()
  thumb = CreateFrame("Button", nil, bar)
  local t = ns.flat(thumb, "ARTWORK", 0, 0.66, 0.48, 0.19)
  t:SetAllPoints()
  scroll.at = 0
  -- the client works out the length of a scroll frame a moment later, so it is worked out here
  function scroll:to(y)
    local range = math.max(0, (used or 0) - view)
    local to = math.min(math.max(0, y), range)
    if to ~= self.at then edit:close() end
    self.at = to
    self:SetVerticalScroll(self.at)
    bar:SetShown(range > 0)
    if range > 0 then
      local h = math.max(30, view * view / used)
      thumb:SetSize(8, h)
      thumb:ClearAllPoints()
      thumb:SetPoint("TOP", 0, -(view - h) * self.at / range)
      self.per = range / (view - h)
    end
  end
  scroll:EnableMouseWheel(true)
  scroll:SetScript("OnMouseWheel", function(self, d) self:to(self.at - d * 84) end)
  thumb:RegisterForDrag("LeftButton")
  thumb:SetScript("OnDragStart", function(self)
    local _, start = GetCursorPosition()
    local at, s = scroll.at, self:GetEffectiveScale()
    self:SetScript("OnUpdate", function()
      local _, y = GetCursorPosition()
      scroll:to(at + (start - y) / s * (scroll.per or 1))
    end)
  end)
  local function stop(self) self:SetScript("OnUpdate", nil) end
  thumb:SetScript("OnDragStop", stop)
  thumb:SetScript("OnHide", stop)
end

-- a line of a menu: a name, and a number at the end
local function menuRow(parent, i, top)
  local b = CreateFrame("Button", nil, parent)
  b:SetSize(216, 26)
  b:SetPoint("TOPLEFT", 2, -top - (i - 1) * 26)
  b.name = ns.text(b, "bold")
  b.name:SetPoint("LEFT", 8, 0)
  b.name:SetPoint("RIGHT", -40, 0)
  b.num = ns.text(b, "small", "RIGHT")
  b.num:SetPoint("RIGHT", -8, 0)
  local hl = ns.flat(b, "HIGHLIGHT", 0, 1, 0.85, 0.5, 0.14)
  hl:SetAllPoints()
  parent.rows[i] = b
  return b
end

-- opens at a row: how many, and which list
local function buildEdit()
  edit = CreateFrame("Frame", "GearCompassEdit", win)
  edit:SetFrameLevel(win:GetFrameLevel() + 40)
  edit:SetClampedToScreen(true)
  edit:EnableMouse(true)
  edit:Hide()
  local bg = ns.flat(edit, "BACKGROUND", 0, 0.06, 0.045, 0.03)
  bg:SetAllPoints()
  ns.line(edit, 0.79, 0.59, 0.24, 1)
  edit.rows = {}
  local num = CreateFrame("Frame", nil, edit)
  num:SetPoint("TOPLEFT", 2, -2)
  num:SetSize(216, 36)
  num.label = ns.text(num, "small")
  num.label:SetPoint("LEFT", 8, 0)
  local plus = ns.button(num, 26, 26, "dark")
  plus:SetPoint("RIGHT", -6, 0)
  plus.label:SetText("+")
  local field = CreateFrame("Frame", nil, num)
  field:SetSize(62, 26)
  field:SetPoint("RIGHT", plus, "LEFT", -4, 0)
  local fill = ns.flat(field, "BACKGROUND", 1, 0.045, 0.035, 0.025)
  fill:SetAllPoints()
  ns.line(field, 0.55, 0.41, 0.18, 1)
  local inp = CreateFrame("EditBox", "GearCompassAmount", field)
  inp:SetPoint("TOPLEFT", 6, 0)
  inp:SetPoint("BOTTOMRIGHT", -6, 0)
  inp:SetFontObject("GearCompassText")
  inp:SetAutoFocus(false)
  inp:SetNumeric(true)
  inp:SetMaxLetters(5)
  local minus = ns.button(num, 26, 26, "dark")
  minus:SetPoint("RIGHT", field, "LEFT", -4, 0)
  minus.label:SetText("-")
  local function set(n)
    if not edit.id then return end
    ns.amount(edit.id, n)
    local e = ns.list()[edit.id]
    inp:SetText(tostring(e and e.n or 0))
  end
  local function typed() return tonumber(inp:GetText()) or 0 end
  plus:SetScript("OnClick", function() set(typed() + (IsShiftKeyDown() and 10 or 1)) end)
  minus:SetScript("OnClick", function() set(typed() - (IsShiftKeyDown() and 10 or 1)) end)
  inp:SetScript("OnEnterPressed", function(self) edit:close(); self:ClearFocus() end)
  inp:SetScript("OnEscapePressed", function(self) edit:close(true); self:ClearFocus() end)
  inp:SetScript("OnEditFocusLost", function() if edit.id then set(typed()) end end)
  local head = ns.text(edit, "small")
  function edit:close(drop) -- what was typed counts, unless Escape was pressed
    local id, n = self.id, typed()
    self.id, self.row = nil, nil
    self:Hide()
    if id and not drop and num:IsShown() then ns.amount(id, n) end
  end
  function edit:open(r, id)
    if self.id == id then return self:close() end
    self:close()
    menu:Hide()
    self.id, self.row = id, r
    local e, item = ns.list()[id], ns.entry(id)
    local many = item ~= nil and item.slot == 0
    num:SetShown(many)
    num.label:SetText(L.amount)
    inp:SetText(tostring(e.n or 0))
    local top = many and 38 or 2
    head:ClearAllPoints()
    head:SetPoint("TOPLEFT", 10, -top - 4)
    head:SetText(L.onlist)
    top = top + 22
    local l = { "" }
    for _, x in ipairs(ns.lists()) do l[#l + 1] = x end
    for i = 1, math.max(#l, #self.rows) do
      local b = self.rows[i] or menuRow(self, i, 0)
      b:SetShown(l[i] ~= nil)
      if l[i] then
        b:ClearAllPoints()
        b:SetPoint("TOPLEFT", 2, -top - (i - 1) * 26)
        local here = (e.l or "") == l[i]
        b.name:SetText(listName(l[i]))
        local c = here and ns.GOLD or ns.TEXT
        b.name:SetTextColor(c[1], c[2], c[3])
        b:SetScript("OnClick", function() edit:close(); ns.move(id, l[i]) end)
      end
    end
    self:SetSize(220, top + #l * 26 + 4)
    self:ClearAllPoints()
    self:SetPoint("TOPRIGHT", r, "BOTTOMRIGHT", -4, 2)
    self:Show()
  end
  win:SetScript("OnHide", function() edit:close(); menu:Hide(); loMenu:Hide() end)
end

local function buildTab(x)
  local b = ns.button(win, 128, 30, "red", "head")
  b:SetPoint("TOPLEFT", x, -114)
  b.mark = ns.pic(b, "diamond", "OVERLAY", 2)
  b.mark:SetSize(12, 12)
  b.mark:SetPoint("CENTER", b, "BOTTOM", 0, 0)
  return b
end

local function build()
  win = CreateFrame("Frame", "GearCompassFrame", UIParent)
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
  local base = ns.flat(win, "BACKGROUND", 0, 0.08, 0.065, 0.05)
  base:SetAllPoints()
  local ground = ns.pic(win, "ground", "BACKGROUND", 1)
  ground:SetAllPoints()
  ns.frame(win, 34)

  hero = CreateFrame("Frame", nil, win)
  hero:SetPoint("TOPLEFT", 2, -2)
  hero:SetPoint("TOPRIGHT", -2, -2)
  hero:SetHeight(106)
  hero.bg = ns.pic(hero, nil, "BACKGROUND", 2)
  hero.bg:SetAllPoints()
  hero.bg:SetTexCoord(0, 1, 0.06, 0.96)
  local rule = ns.flat(hero, "BORDER", 0, 0.54, 0.40, 0.16)
  rule:SetPoint("BOTTOMLEFT")
  rule:SetPoint("BOTTOMRIGHT")
  rule:SetHeight(2)
  hero.crest = ns.pic(hero, "crests", "ARTWORK")
  hero.crest:SetSize(76, 76)
  hero.crest:SetPoint("LEFT", 14, 0)
  hero.title = ns.text(hero, "title")
  hero.title:SetPoint("BOTTOMLEFT", hero, "LEFT", 98, -2)
  hero.title:SetPoint("BOTTOMRIGHT", hero, "RIGHT", -16, -2)
  hero.sub = ns.text(hero, "text")
  hero.sub:SetPoint("TOPLEFT", hero, "LEFT", 99, -8)
  hero.sub:SetPoint("TOPRIGHT", hero, "RIGHT", -16, -8)
  local close = ns.closeButton(hero, 22)
  close:SetPoint("TOPRIGHT", -20, -17)
  close:SetScript("OnClick", function() win:Hide() end)

  tabGoals, tabDungeon = buildTab(14), buildTab(146)
  tabGoals:SetScript("OnClick", function() edit:close(); loMenu:Hide(); tab = "goals"; scroll:to(0); ns.refresh() end)
  tabDungeon:SetScript("OnClick", function() edit:close(); tab = "dungeon"; scroll:to(0); ns.refresh() end)

  backBtn = ns.button(win, 150, 26, "dark")
  backBtn:SetPoint("TOPLEFT", 14, -154)
  backBtn:SetScript("OnClick", function() picked, browse = nil, true; scroll:to(0); ns.refresh() end)
  specBtn = ns.button(win, 220, 26, "dark")
  specBtn:SetPoint("TOPRIGHT", -12, -154)
  loMenu = CreateFrame("Frame", "GearCompassLoadouts", win)
  loMenu:SetPoint("TOPRIGHT", specBtn, "BOTTOMRIGHT", 0, -2)
  loMenu:SetFrameLevel(win:GetFrameLevel() + 30)
  loMenu:EnableMouse(true)
  loMenu:Hide()
  local lb = ns.flat(loMenu, "BACKGROUND", 0, 0.06, 0.045, 0.03)
  lb:SetAllPoints()
  ns.line(loMenu, 0.79, 0.59, 0.24, 1)
  loMenu.rows = {}
  specBtn:SetScript("OnClick", function()
    if loMenu:IsShown() then loMenu:Hide() return end
    local all, now = ns.loadouts(), ns.loadout()
    for i = 1, math.max(#all, #loMenu.rows) do
      local b, l = loMenu.rows[i] or menuRow(loMenu, i, 2), all[i]
      b:SetShown(l ~= nil)
      if l then
        b.name:SetPoint("RIGHT", -100, 0)
        b.name:SetText(ns.loadoutName(l))
        local c = l.key == now.key and ns.GOLD or ns.TEXT
        b.name:SetTextColor(c[1], c[2], c[3])
        b.num:SetText(l.new and L.newset or (l.name or l.key == "" and #(ns.me.sets or {}) > 0) and l.spec[ns.lang()] or "")
        -- what is worn is the default, so it is not written down: after changing the set the window follows
        b:SetScript("OnClick", function() loMenu:Hide(); ns.me.lo = not l.on and l.key or nil; scroll:to(0); ns.changed() end)
      end
    end
    loMenu:SetSize(220, #all * 26 + 4)
    loMenu:Show()
  end)

  local f = CreateFrame("Frame", nil, win)
  f:SetPoint("TOPLEFT", 14, -154)
  f:SetPoint("TOPRIGHT", -170, -154)
  f:SetHeight(26)
  local fill = ns.flat(f, "BACKGROUND", 1, 0.045, 0.035, 0.025)
  fill:SetAllPoints()
  ns.line(f, 0.55, 0.41, 0.18, 1)
  local lens = ns.pic(f, "signs", "ARTWORK")
  lens:SetSize(16, 16)
  lens:SetPoint("LEFT", 6, 0)
  ns.sign(lens, "find")
  lens:SetVertexColor(ns.SOFT[1], ns.SOFT[2], ns.SOFT[3])
  box = CreateFrame("EditBox", "GearCompassSearch", f)
  box.frame = f
  box:SetPoint("TOPLEFT", 28, 0)
  box:SetPoint("BOTTOMRIGHT", -6, 0)
  box:SetFontObject("GearCompassText")
  box:SetAutoFocus(false)
  box:SetMaxLetters(300)
  box.ph = ns.text(box, "small")
  box.ph:SetPoint("LEFT", 1, 0)
  box.ph:SetPoint("RIGHT", 0, 0)

  -- choose a list, or type the name of a new one
  listBtn = ns.button(win, 150, 26, "dark")
  listBtn:SetPoint("TOPRIGHT", -12, -154)
  menu = CreateFrame("Frame", nil, win)
  menu:SetPoint("TOPRIGHT", listBtn, "BOTTOMRIGHT", 0, -2)
  menu:SetFrameLevel(win:GetFrameLevel() + 30)
  menu:EnableMouse(true)
  menu:Hide()
  local mb = ns.flat(menu, "BACKGROUND", 0, 0.06, 0.045, 0.03)
  mb:SetAllPoints()
  ns.line(menu, 0.79, 0.59, 0.24, 1)
  menu.rows = {}
  local new = CreateFrame("EditBox", "GearCompassNewList", menu)
  new:SetSize(200, 26)
  new:SetFontObject("GearCompassText")
  new:SetAutoFocus(false)
  new:SetMaxLetters(30)
  new.ph = ns.text(new, "small")
  new.ph:SetPoint("LEFT", 1, 0)
  new:SetScript("OnTextChanged", function(self) self.ph:SetShown(self:GetText() == "") end)
  new:SetScript("OnEscapePressed", function(self) self:ClearFocus(); menu:Hide() end)
  local function choose(l)
    ns.me.cur = l
    menu:Hide()
    scroll:to(0)
    ns.refresh()
  end
  new:SetScript("OnEnterPressed", function(self)
    local l = ns.newList(self:GetText())
    if l then self:SetText(""); self:ClearFocus(); choose(l) elseif self:GetText() ~= "" then ns.print(L.badlist) end
  end)
  local function open()
    edit:close()
    local l = { false, "" }
    for _, x in ipairs(ns.lists()) do l[#l + 1] = x end
    for i = 1, math.max(#l, #menu.rows) do
      local b = menu.rows[i] or menuRow(menu, i, 2)
      b:SetShown(l[i] ~= nil)
      if l[i] ~= nil then
        local k = l[i] or nil
        local n = 0
        for _, e in pairs(ns.list()) do if not k or (e.l or "") == k then n = n + 1 end end
        b.name:SetText(k and listName(k) or L.all)
        b.num:SetText(tostring(n))
        b:SetScript("OnClick", function() choose(k) end)
      end
    end
    new:ClearAllPoints()
    new:SetPoint("TOPLEFT", 10, -4 - #l * 26)
    new.ph:SetText(L.newlist)
    menu:SetSize(220, #l * 26 + 34)
    menu:Show()
  end
  listBtn:SetScript("OnClick", function() if menu:IsShown() then menu:Hide() else open() end end)

  buildEdit()
  buildScroll()
  hint = ns.text(win, "text", "CENTER")
  hint:SetWordWrap(true)
  hint:SetPoint("TOP", scroll, "TOP", 0, -40)
  hint:SetWidth(W - 110)

  box:SetScript("OnTextChanged", onText)
  box:SetScript("OnEscapePressed", function(self) self:SetText(""); self:ClearFocus() end)
  box:SetScript("OnEnterPressed", function(self)
    if results and results[1] then ns.add(results[1].id, nil, ns.me.cur); self:SetText("") end
    self:ClearFocus()
  end)
  -- drop an item from the bags on the window
  local function drop()
    local kind, id = GetCursorInfo()
    if kind == "item" then ClearCursor(); ns.add(id, nil, ns.me.cur) end
  end
  win:SetScript("OnReceiveDrag", drop)
  win:SetScript("OnMouseUp", drop)
  box:SetScript("OnReceiveDrag", drop)

  local foot = ns.pic(win, "fade", "BORDER")
  foot:SetPoint("BOTTOMLEFT", 14, 60)
  foot:SetPoint("BOTTOMRIGHT", -12, 60)
  foot:SetHeight(1)
  foot:SetVertexColor(0.79, 0.59, 0.24, 0.8)
  syncBtn = ns.button(win, 176, 32, "red")
  syncBtn:SetPoint("BOTTOMRIGHT", -24, 18)
  syncBtn:SetScript("OnClick", ns.sync)
  syncBtn:SetScript("OnEnter", function(self)
    GameTooltip:SetOwner(self, "ANCHOR_TOP")
    GameTooltip:SetText(L.sync)
    GameTooltip:AddLine(L.syncTip, 1, 1, 1, true)
    GameTooltip:Show()
  end)
  syncBtn:SetScript("OnLeave", function() GameTooltip:Hide() end)
  status = ns.text(win, "small")
  status:SetWordWrap(true)
  status:SetPoint("LEFT", win, "BOTTOMLEFT", 24, 34)
  status:SetPoint("RIGHT", syncBtn, "LEFT", -12, 0)
  win:SetScript("OnShow", function() ns.refresh() end)
end

function ns.toggle()
  if not ns.me then return end
  if win then win:SetShown(not win:IsShown()) return end
  build()
  if ns.here and ns.spec() then tab = "dungeon" end
  win:Show()
  ns.refresh()
end

function ns.openDungeon()
  if not ns.me then return end
  if not win then build() end
  tab, picked, browse = "dungeon", nil, nil
  win:Show()
  scroll:to(0)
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
  local icon = ns.media and ns.pic(b, "logo", "ARTWORK") or b:CreateTexture(nil, "ARTWORK")
  if not ns.media then icon:SetTexture("Interface\\Icons\\INV_Misc_Map_01") end
  icon:SetSize(29, 29)
  icon:SetPoint("CENTER")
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
  b:RegisterForClicks("LeftButtonUp", "RightButtonUp")
  b:SetScript("OnClick", function(_, button) if button == "RightButton" then ns.sync() else ns.toggle() end end)
  b:SetScript("OnEnter", function(self)
    GameTooltip:SetOwner(self, "ANCHOR_LEFT")
    GameTooltip:SetText(L.title)
    GameTooltip:AddLine(L.minimap, 1, 1, 1)
    GameTooltip:AddLine(L.minisync, 1, 1, 1)
    if ns.gearChanged() then GameTooltip:AddLine(L.geared:format(L.sync), 0.88, 0.71, 0.32, true) end
    GameTooltip:Show()
  end)
  b:SetScript("OnLeave", function() GameTooltip:Hide() end)
  place()
end
