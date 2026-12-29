local _, ns = ...
local L = ns.L
local W, H = 540, 664
local ROW = W - 40
local win, hero, box, content, scroll, bar, thumb, status, syncBtn, hint, tabGoals, tabDungeon, specBtn, backBtn, sortBtn, clearBtn, boss
local rows, cards = {}, {}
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
local buildBoss

-- ------------------------------------------------------------------ rows
local function row(i)
  if rows[i] then return rows[i] end
  local r = CreateFrame("Button", nil, content)
  r.tint = ns.pic(r, "fade", "BACKGROUND", 1)
  r.tint:SetPoint("TOPLEFT", 0, -1)
  r.tint:SetPoint("BOTTOMRIGHT", 0, 1)
  -- lies under the text: a picture in the HIGHLIGHT layer would cover it
  r.hl = ns.pic(r, "fade", "BACKGROUND", 3)
  r.hl:SetAllPoints()
  r.hl:SetVertexColor(1, 0.85, 0.5, 0.2)
  r.hl:Hide()
  r.art = ns.pic(r, nil, "BACKGROUND", 0)     -- the dungeon behind a heading
  r.art:SetPoint("TOPLEFT", 0, -1)
  r.art:SetPoint("BOTTOMRIGHT", 0, 1)
  r.dim = ns.flat(r, "BACKGROUND", 2, 0.03, 0.02, 0.015, 0.5)
  r.dim:SetAllPoints(r.art)
  r.on = ns.flat(r, "ARTWORK", 0, 1, 0.79, 0.29) -- a golden edge: this is on the list
  r.on:SetPoint("TOPLEFT", 0, -2)
  r.on:SetPoint("BOTTOMLEFT", 0, 2)
  r.on:SetWidth(3)
  r.ring = ns.pic(r, "ring", "ARTWORK", 3)
  r.ring:SetSize(36, 36)
  r.ring:SetPoint("LEFT", 2, 0)
  r.face = r:CreateTexture(nil, "ARTWORK", nil, 2)
  r.face:SetSize(28, 28)
  r.face:SetPoint("CENTER", r.ring, "CENTER")
  r.star = ns.star(r, 22)
  r.star:SetPoint("RIGHT", -8, 0)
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
  function r:enter()
    if self.lit then self.hl:Show() end
    if self.look then boss:open(self, self.look, self.head:GetText()) end
    if not self.id then return end
    if self.star:IsShown() then self.star:mark(ns.has(self.id), true) end
    ns.tooltip(self, self.id, self.over, self.tip and L[self.tip(self)])
  end
  r:SetScript("OnEnter", r.enter)
  r:SetScript("OnLeave", function(self)
    self.hl:Hide()
    boss:Hide()
    if self.id and self.star:IsShown() then self.star:mark(ns.has(self.id)) end
    ns.tooltipHide()
  end)
  r:RegisterForClicks("LeftButtonUp", "RightButtonUp")
  r:SetScript("OnClick", function(self, button)
    if self.id and IsModifiedClick("CHATLINK") then
      local _, link = C_Item.GetItemInfo(self.id)
      if link then HandleModifiedItemClick(link) end
    elseif self.click then self.click(button) end
  end)
  rows[i] = r
  return r
end

local function blank(i, h)
  local r = row(i)
  r.id, r.click, r.over, r.tip, r.look, r.lit = nil, nil, nil, nil, nil, true
  for _, k in ipairs({ "head", "place", "name", "info", "tag", "unit", "side" }) do r[k]:SetText("") end
  for _, k in ipairs({ "tint", "icon", "view", "edge", "sign", "rule", "del", "art", "dim", "on", "ring", "face", "star", "hl" }) do r[k]:SetShown(false) end
  r.tag:SetTextColor(0.46, 0.88, 0.37)
  r.name:SetPoint("TOPLEFT", 48, -5)
  r.info:SetPoint("BOTTOMLEFT", 48, 5)
  r:ClearAllPoints()
  r:SetPoint("TOPLEFT", 0, -used)
  r:SetSize(ROW, h)
  used = used + h
  r:Show()
  return r
end

local function right(r, x)
  r.tag:ClearAllPoints()
  r.unit:ClearAllPoints()
  r.tag:SetPoint("TOPRIGHT", x, -5)
  r.unit:SetPoint("BOTTOMRIGHT", x, 5)
end

local function headRow(i, text, kind, side, look)
  local r = blank(i, look and 42 or 36)
  local face = look and ns.media and ns.face(r.face, look)
  r.head:ClearAllPoints()
  r.head:SetPoint("BOTTOMLEFT", face and 46 or 26, face and 10 or 5)
  r.head:SetPoint("BOTTOMRIGHT", r.side, "BOTTOMLEFT", -8, -1)
  r.side:ClearAllPoints()
  r.side:SetPoint("BOTTOMRIGHT", -8, face and 11 or 6)
  r.head:SetText(text)
  r.side:SetText(side or "")
  if face then
    r.face:Show()
    r.ring:Show()
    r.look = look
  else
    ns.sign(r.sign, kind)
    r.sign:Show()
  end
  r.rule:Show()
  r.lit = false
  return r
end

-- a dungeon as a heading, with its picture
local function placeRow(i, text, inst, side)
  local r = blank(i, 46)
  if inst then
    ns.art(r.art, inst, ROW, 44)
    r.art:Show()
    r.dim:Show()
  end
  r.tint:SetVertexColor(0.55, 0.38, 0.14, inst and 0.55 or 0.4)
  r.tint:Show()
  r.head:ClearAllPoints()
  r.head:SetPoint("LEFT", 12, 0)
  r.side:ClearAllPoints()
  r.side:SetPoint("RIGHT", -10, 0)
  r.head:SetPoint("RIGHT", r.side, "LEFT", -8, 0)
  r.head:SetText(text)
  r.side:SetText(side or "")
  r.lit = false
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

-- a click puts an item on the list, another one takes it off again
local function starred(r, id)
  local on = ns.has(id)
  right(r, -40)
  r.star:Show()
  r.star:mark(on)
  r.on:SetShown(on)
  r.tip = function() return ns.has(id) and "offTip" or "addTip" end
  r.click = function(button)
    if IsModifiedClick() then return end
    if button == "RightButton" then
      if ns.has(id) then edit:open(r, id) else ns.add(id) end
    elseif ns.has(id) then ns.remove(id) else ns.add(id) end
    ns.tooltipHide()
    if r.id == id and r:IsShown() and r:IsMouseOver() then r:enter() end
  end
end

-- ------------------------------------------------------------------ the two pages
local function top(what, title, text)
  if type(what) == "table" then ns.art(hero.bg, what, W - 4, 106) else
    hero.bg:SetTexture("Interface\\AddOns\\GearCompass\\media\\" .. what .. ".tga")
    hero.bg:SetTexCoord(0, 1, 0.06, 0.96)
  end
  hero.dim:SetShown(type(what) == "table")
  hero.title:SetText(title)
  hero.sub:SetText(text)
end

-- the list, sorted by where to go: dungeons first, each with its bosses, then everything else, then what is done
local OTHER = { quest = 1, craft = 2, vendor = 3, pvp = 4, trade = 5, world = 5 }
local function plan()
  local lang, places, order, got = ns.lang(), {}, {}, {}
  local function put(key, name, inst, rank, id, sub)
    local p = places[key]
    if not p then p = { name = name, inst = inst, rank = rank, n = 0, subs = {}, by = {} }; places[key] = p; order[#order + 1] = p end
    local s = p.by[sub.key]
    if not s then s = { sub = sub, ids = {} }; p.by[sub.key] = s; p.subs[#p.subs + 1] = s end
    s.ids[#s.ids + 1] = id
    p.n = p.n + 1
  end
  for id, e in pairs(ns.list()) do
    if onList(e) then
      local i, s = ns.app.info and ns.app.info[id], ns.source(id)
      if ns.done(id) then got[#got + 1] = id
      elseif s and not (i and i.k and i.k ~= "drop") then
        local b = s.boss
        local name = b.k == "trash" and L.trash or b.k == "shared" and L.shared or b[lang]
        put(s.inst.en, s.inst[lang], s.inst, 0, id, { key = s.n, name = name, kind = b.k, look = b.look, chance = true })
      elseif i and i.k == "drop" and i.b then -- nothing for this class, so only the app knows it
        local inst = ns.instance(i.i)
        local name = i.bk == "trash" and L.trash or i.bk == "shared" and L.shared or i[lang == "de" and "bd" or "be"]
        put(i.i, i[lang == "de" and "zd" or "z"], inst, 0, id, { key = i.b + 1, name = name, kind = i.bk, look = i.look, chance = true })
      elseif i and i.k then
        local z = i.k == "craft" and L.profession or i.k == "pvp" and L.pvp or (i.k == "trade" or i.k == "world") and L.world or i[lang == "de" and "zd" or "z"]
        if z == nil or z == "" then z = i.k == "vendor" and L.vendors or L.other end
        put(z, z, nil, OTHER[i.k] or 6, id, { key = "", none = true })
      else put("?", L.unknown, nil, 9, id, { key = "", none = true }) end
    end
  end
  table.sort(order, function(a, b)
    if a.rank ~= b.rank then return a.rank < b.rank end
    if a.n ~= b.n then return a.n > b.n end
    return a.name < b.name
  end)
  for _, p in ipairs(order) do
    table.sort(p.subs, function(a, b) return (tonumber(a.sub.key) or 0) < (tonumber(b.sub.key) or 0) end)
    for _, s in ipairs(p.subs) do table.sort(s.ids) end
  end
  table.sort(got, function(a, b)
    local x, y = ns.list()[a].g or 0, ns.list()[b].g or 0
    if x ~= y then return x > y end
    return a < b
  end)
  return order, got
end

local function drawGoals()
  local n, all, have = 0, 0, 0
  local owned = ns.me.count or {}
  for id, e in pairs(ns.list()) do
    if onList(e) then
      all = all + 1
      if ns.done(id) then have = have + 1 end
    end
  end
  top("scene_ruins", ns.me.cur and listName(ns.me.cur) or L.mygoals, all == 0 and "" or (all == 1 and L.oneItem or L.nItems:format(all)) .. (have > 0 and ", " .. L.nHave:format(have) or ""))
  local function line(id, hit, chance)
    n = n + 1
    local r = itemRow(n, id)
    local _, _, rl = ns.item(id)
    local info = ns.app.info and ns.app.info[id]
    local e = ns.list()[id]
    local g, over = ns.gain(id)
    r.over = over
    local text = {}
    if chance then -- place and boss stand above it
      if chance > 0 then text[1] = ns.num(chance) .. " %" end
      if g then text[#text + 1] = over and L.replaces:format((ns.item(over))) or L.empty_slot end
    else text[1] = info and info[ns.lang()] end
    if #text == 0 and rl and rl > 0 then text[1] = LEVEL .. " " .. rl end
    r.info:SetText(table.concat(text, ", "))
    r.tag:SetText(e and ns.done(id) and L.have2 or e and e.n and (owned[id] or 0) .. " / " .. e.n or g and chance and "+" .. ns.num(g) or "")
    r.unit:SetText(g and chance and not (e and ns.done(id)) and ns.unit() or "")
    if e and e.n and not ns.done(id) then r.tag:SetTextColor(ns.GOLD[1], ns.GOLD[2], ns.GOLD[3]) end -- green only when it is all there
    if hit then
      starred(r, id)
      r.click = function(button)
        if e and button == "RightButton" then edit:open(r, id)
        elseif e then ns.remove(id)
        else ns.add(id, nil, ns.me.cur) box:SetText("") box:ClearFocus() end
        ns.tooltipHide()
      end
    else
      if e then r.click = function() edit:open(r, id) end end
      r.tip = function() return "editTip" end
      right(r, -32)
      r.del:Show()
    end
  end
  if results then
    for _, e in ipairs(results) do line(e.id, true) end
  else
    local order, got = plan()
    for _, p in ipairs(order) do
      n = n + 1
      placeRow(n, p.name, p.inst, (p.inst and ns.levels(p.inst) .. ", " or "") .. (p.n == 1 and L.oneItem or L.nItems:format(p.n)))
      for _, s in ipairs(p.subs) do
        if not s.sub.none then n = n + 1; headRow(n, s.sub.name, s.sub.kind, nil, s.sub.look) end
        for _, id in ipairs(s.ids) do
          local src, i = ns.source(id), ns.app.info and ns.app.info[id]
          line(id, false, s.sub.chance and (src and src.chance or i and i.c or 0))
        end
      end
      used = used + 8
    end
    if #got > 0 then
      n = n + 1
      local h = placeRow(n, L.gotHead)
      clearBtn:ClearAllPoints()
      clearBtn:SetPoint("RIGHT", h, "RIGHT", -10, 0)
      clearBtn:SetFrameLevel(h:GetFrameLevel() + 3)
      for _, id in ipairs(got) do line(id, false) end
    end
    clearBtn:SetShown(#got > 0)
  end
  return n, n > 0 and "" or (results and L.noresult or L.empty)
end

-- a dungeon as a card: its picture, name, zone, level, and how much it has for you
local CW, CH = (ROW - 10) / 2, 96
local function card(i)
  if cards[i] then return cards[i] end
  local c = CreateFrame("Button", nil, content)
  c:SetSize(CW, CH)
  c.back = ns.flat(c, "BACKGROUND", 0, 0.08, 0.065, 0.05)
  c.back:SetAllPoints()
  c.pic = ns.pic(c, nil, "BACKGROUND", 1)
  c.pic:SetAllPoints()
  c.dim = ns.flat(c, "BACKGROUND", 2, 0.03, 0.02, 0.015, 0.16)
  c.dim:SetAllPoints()
  c.low = ns.pic(c, "rise", "BACKGROUND", 3)
  c.low:SetPoint("BOTTOMLEFT")
  c.low:SetPoint("BOTTOMRIGHT")
  c.low:SetHeight(70)
  c.lines = ns.line(c, 0.55, 0.41, 0.18, 1)
  c.name = ns.text(c, "head")
  c.name:SetWordWrap(true) -- a long name takes two lines and grows upwards
  c.name:SetPoint("BOTTOMLEFT", 10, 22)
  c.name:SetPoint("BOTTOMRIGHT", -8, 22)
  c.where = ns.text(c, "small")
  c.where:SetPoint("BOTTOMLEFT", 10, 7)
  c.where:SetPoint("BOTTOMRIGHT", -8, 7)
  c.plate = ns.flat(c, "ARTWORK", 0, 0.04, 0.03, 0.02, 0.78)
  c.ups = ns.text(c, "gain", "RIGHT")
  c.ups:SetPoint("TOPRIGHT", -9, -8)
  c.plate:SetPoint("TOPLEFT", c.ups, -6, 3)
  c.plate:SetPoint("BOTTOMRIGHT", c.ups, 6, -3)
  c.star = ns.star(c, 18)
  c.star:SetPoint("TOPLEFT", 8, -7)
  c.star:mark(true)
  c.goals = ns.text(c, "bold")
  c.goals:SetPoint("LEFT", c.star, "RIGHT", 4, 0)
  c.goals:SetTextColor(ns.GOLD[1], ns.GOLD[2], ns.GOLD[3])
  c:SetScript("OnEnter", function(self) for _, l in ipairs(self.lines) do l:SetVertexColor(1, 0.83, 0.42, 1) end self.dim:Hide() end)
  c:SetScript("OnLeave", function(self) for _, l in ipairs(self.lines) do l:SetVertexColor(0.55, 0.41, 0.18, 1) end self.dim:Show() end)
  c:SetScript("OnClick", function(self) picked, browse = self.inst, nil; scroll:to(0); ns.refresh() end)
  cards[i] = c
  return c
end

local function drawChoice()
  local lang, level = ns.lang(), UnitLevel("player")
  top("scene_keep", L.dungeons, L.choose)
  local all = {}
  for k, i in ipairs(ns.instances()) do
    if i.min <= level then
      local list, total = ns.lootRows({ i })
      local goals, seen = 0, {}
      for _, x in ipairs(list) do if x.goal and not seen[x.id] then goals = goals + 1; seen[x.id] = true end end
      local p, avg = ns.chance(i, list)
      all[#all + 1] = { inst = i, ups = total, goals = goals, k = k, p = p, avg = avg }
    end
  end
  local by = ns.order()
  table.sort(all, function(a, b)
    if by == "chance" then
      if a.avg ~= b.avg then return a.avg > b.avg end
    elseif by == "ups" then
      if a.ups ~= b.ups then return a.ups > b.ups end
      if a.goals ~= b.goals then return a.goals > b.goals end
    elseif by == "name" then
      local x, y = a.inst[lang], b.inst[lang]
      if x ~= y then return x < y end
    end
    return a.k > b.k
  end)
  for n, d in ipairs(all) do
    local c, i = card(n), d.inst
    c.inst = i
    c:ClearAllPoints()
    c:SetPoint("TOPLEFT", (n - 1) % 2 * (CW + 10), -math.floor((n - 1) / 2) * (CH + 10))
    ns.art(c.pic, i, CW, CH)
    c.name:SetText(i[lang])
    local zone = i[lang == "de" and "zd" or "z"]
    c.where:SetText((zone and zone .. ", " or "") .. ns.levels(i))
    local ch = d.ups > 0 and ns.chanceText(d.p, d.avg, true)
    c.ups:SetText(d.ups > 0 and (d.ups == 1 and L.up1 or L.upN:format(d.ups)) .. (ch and "\n|cffe8d9b0" .. ch .. "|r" or "") or "")
    c.plate:SetShown(d.ups > 0)
    c.star:SetShown(d.goals > 0)
    c.goals:SetText(d.goals > 0 and tostring(d.goals) or "")
    c:Show()
  end
  used = math.ceil(#all / 2) * (CH + 10)
  return 0, "", #all
end

local function drawDungeon()
  local spec = ns.spec()
  if not spec then
    top("scene_keep", L.dungeons, "")
    return 0, ns.me.asked and L.again or L.needsync
  end
  local lang, n = ns.lang(), 0
  local list = picked and { picked } or (not browse and ns.here and ns.instancesOn(ns.here)) or {}
  if #list == 0 then return drawChoice() end
  local data, total = ns.lootRows(list)
  local who = ns.loadoutName(ns.loadout())
  local i = list[1]
  local zone = i[lang == "de" and "zd" or "z"]
  local ch
  if #list == 1 and total > 0 then ch = ns.chanceText(ns.chance(i, data)) end
  if #list > 1 and total > 0 then
    local wing, text = ns.bestWing(list)
    ch = text and L.bestWing:format(wing, text)
  end
  top(i.art and i or ns.scene(i.map), ns.place(list), (zone and zone .. ", " or "") .. ns.levels(i) .. "\n|cff75e05f" .. (total == 0 and L.noups or (total == 1 and L.oneFor or L.nFor):format(total == 1 and who or total, who)) .. "|r" .. (ch and "\n" .. ch or ""))
  for _, d in ipairs(data) do
    n = n + 1
    if d.head then
      if n > 1 then used = used + 6 end
      headRow(n, d.head, d.kind, d.wing, d.look)
    else
      local r = itemRow(n, d.id)
      local t = {}
      if d.beaten then t[#t + 1] = L.inbags:format((ns.item(d.beaten)))
      elseif d.gain then t[#t + 1] = d.over and L.replaces:format((ns.item(d.over))) or L.empty_slot end
      if d.chance > 0 then table.insert(t, 1, ns.num(d.chance) .. " %") end
      r.info:SetText(table.concat(t, ", "))
      r.over = d.beaten or d.over
      local up = d.gain and not d.beaten
      r.tag:SetText(up and "+" .. ns.num(d.gain) or "")
      r.unit:SetText(up and L[spec.unit] or "")
      starred(r, d.id)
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

-- everything around the list. It comes first, so that tabs and buttons work even if the list can not be drawn.
local function frame(goals)
  if ns.me.cur and ns.me.cur ~= "" and not ns.knownList(ns.me.cur) then ns.me.cur = nil end
  look(tabGoals, goals)
  look(tabDungeon, not goals)
  tabGoals.label:SetText(L.goals)
  tabDungeon.label:SetText(L.dungeon)
  syncBtn.label:SetText(L.sync)
  backBtn.label:SetText("‹ " .. L.back)
  clearBtn.label:SetText(L.clear)
  local by = ns.order()
  sortBtn.label:SetText(L.sort:format(by == "ups" and L.sortUps or by == "chance" and L.sortCh or by == "name" and L.sortName or L.sortLevel))
  box.frame:SetShown(goals)
  box.ph:SetText(L.search)
  box.ph:SetShown(box:GetText() == "")
  listBtn:SetShown(goals)
  listBtn.label:SetText(ns.me.cur and listName(ns.me.cur) or L.all)
  if goals then loMenu:Hide() else menu:Hide() end
  hero.crest:SetShown(ns.media)
  ns.crest(hero.crest, ns.me.class)
  specBtn:Hide()
  backBtn:Hide()
  sortBtn:Hide()
  clearBtn:Hide()
  local spec = ns.spec()
  if spec and not goals then
    local lo = ns.loadout()
    specBtn.label:SetText(lo.name and L.set:format(lo.name) or L.rated:format(spec[ns.lang()]))
    specBtn:SetEnabled(#ns.loadouts() > 1)
    specBtn:Show()
  end
end

local function statusText(goals)
  local specs = ns.specs()
  if not ns.media then return L.relaunch
  elseif ns.isLive and ns.isLive() then return L.liveOn
  elseif ns.dirty then return L.pending:format(L.sync)
  elseif ns.gearChanged() then return L.geared:format(L.sync)
  elseif not goals and specs and UnitLevel("player") >= 60 and not specs.top then return L.stale
  elseif goals and not next(ns.app.info or {}) and next(ns.list()) then return L.noapp:format(L.sync)
  elseif goals and next(ns.me.skills or {}) and not next(ns.me.scanned or {}) then return L.openprof
  elseif goals then
    for id in pairs(ns.list()) do if not (ns.app.info and ns.app.info[id]) then return L.more end end
  end
  return ""
end

local told = {}
-- one part of the window; if it fails, the rest still works, and the message says what to report
local function part(f, ...)
  local ok, a, b, c = pcall(f, ...)
  if ok then return true, a, b, c end
  local err = tostring(a)
  if not told[err] and geterrorhandler then told[err] = true; pcall(geterrorhandler(), err) end
  return false, L.fault:format(ns.version or "?", err)
end

function ns.refresh()
  if not win or not win:IsShown() then return end
  local goals = tab == "goals"
  local fine, trouble = part(frame, goals)
  used = 0
  local ok, n, msg, shown = part(goals and drawGoals or drawDungeon)
  if not ok then msg, n, shown, used = n, 0, nil, 0 end
  for i = (shown or 0) + 1, #cards do cards[i]:Hide() end
  for i = n + 1, #rows do rows[i]:Hide() end
  if n == 0 then clearBtn:Hide() end
  for i = 1, n do -- the pointer is still there after a click
    if rows[i].lit and rows[i]:IsMouseOver() then rows[i].hl:Show() end
  end
  if edit.id and not (edit.row.id == edit.id and edit.row:IsShown() and ns.has(edit.id)) then edit:close() end
  content:SetHeight(math.max(1, used))
  scroll:to(scroll.at)
  hint:SetText(fine and msg or trouble)
  sortBtn:SetShown(shown ~= nil)
  backBtn:SetShown(not goals and (picked ~= nil or not ok or ns.here ~= nil and not browse and #ns.instancesOn(ns.here) > 0))
  local _, st = part(statusText, goals)
  status:SetText(st)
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

-- the boss in person, next to the window
function buildBoss()
  boss = CreateFrame("Frame", nil, win)
  boss:SetSize(230, 270)
  boss:SetClampedToScreen(true)
  boss:SetFrameLevel(win:GetFrameLevel() + 50)
  boss:Hide()
  local bg = ns.flat(boss, "BACKGROUND", 0, 0.05, 0.04, 0.03, 0.97)
  bg:SetAllPoints()
  ns.frame(boss, 24)
  boss.model = CreateFrame("PlayerModel", nil, boss)
  boss.model:SetPoint("TOPLEFT", 6, -6)
  boss.model:SetPoint("BOTTOMRIGHT", -6, 34)
  boss.name = ns.text(boss, "head", "CENTER")
  boss.name:SetPoint("BOTTOMLEFT", 10, 12)
  boss.name:SetPoint("BOTTOMRIGHT", -10, 12)
  function boss:open(r, look, name)
    if not pcall(self.model.SetDisplayInfo, self.model, look) then return end
    pcall(self.model.SetPortraitZoom, self.model, 0)
    pcall(self.model.SetFacing, self.model, 0.35)
    self.name:SetText(name or "")
    self:ClearAllPoints()
    local c = win:GetCenter()
    if c and c > UIParent:GetWidth() / 2 then self:SetPoint("TOPRIGHT", win, "TOPLEFT", -10, -100) else self:SetPoint("TOPLEFT", win, "TOPRIGHT", 10, -100) end
    self:Show()
  end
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
  hero.dim = ns.pic(hero, "fade", "BACKGROUND", 3) -- text stands on the left
  hero.dim:SetPoint("TOPLEFT")
  hero.dim:SetPoint("BOTTOMRIGHT", -90, 0)
  hero.dim:SetVertexColor(0.03, 0.02, 0.015, 0.94)
  local rule = ns.flat(hero, "BORDER", 0, 0.54, 0.40, 0.16)
  rule:SetPoint("BOTTOMLEFT")
  rule:SetPoint("BOTTOMRIGHT")
  rule:SetHeight(2)
  hero.crest = ns.pic(hero, "crests", "ARTWORK")
  hero.crest:SetSize(76, 76)
  hero.crest:SetPoint("LEFT", 14, 0)
  hero.title = ns.text(hero, "title")
  hero.title:SetPoint("BOTTOMLEFT", hero, "LEFT", 98, 6)
  hero.title:SetPoint("BOTTOMRIGHT", hero, "RIGHT", -46, 6)
  hero.sub = ns.text(hero, "text")
  hero.sub:SetWordWrap(true)
  hero.sub:SetPoint("TOPLEFT", hero, "LEFT", 99, 1)
  hero.sub:SetPoint("TOPRIGHT", hero, "RIGHT", -16, 1)
  local close = ns.closeButton(hero, 22)
  close:SetPoint("TOPRIGHT", -20, -17)
  close:SetScript("OnClick", function() win:Hide() end)

  tabGoals, tabDungeon = buildTab(14), buildTab(146)
  tabGoals:SetScript("OnClick", function() edit:close(); loMenu:Hide(); tab = "goals"; scroll:to(0); ns.refresh() end)
  tabDungeon:SetScript("OnClick", function() edit:close(); tab = "dungeon"; scroll:to(0); ns.refresh() end)

  backBtn = ns.button(win, 150, 26, "dark")
  backBtn:SetPoint("TOPLEFT", 14, -154)
  backBtn:SetScript("OnClick", function() picked, browse = nil, true; scroll:to(0); ns.refresh() end)
  sortBtn = ns.button(win, 200, 26, "dark")
  sortBtn:SetPoint("TOPLEFT", 14, -154)
  sortBtn:SetScript("OnClick", function()
    GearCompassDB.order = ({ ups = "chance", chance = "level", level = "name", name = "ups" })[ns.order()]
    scroll:to(0)
    ns.refresh()
  end)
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
  clearBtn = ns.button(content, 150, 24, "dark")
  clearBtn:SetScript("OnClick", function() ns.clearGot() end)
  clearBtn:SetScript("OnEnter", function(self) GameTooltip:SetOwner(self, "ANCHOR_TOP") GameTooltip:SetText(L.clearTip) GameTooltip:Show() end)
  clearBtn:SetScript("OnLeave", function() GameTooltip:Hide() end)
  buildBoss()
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
