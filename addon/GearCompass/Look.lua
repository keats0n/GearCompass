local _, ns = ...
-- The look of the PC app: pictures and fonts come from the folder "media" (made by tools/media.py).
local DIR = "Interface\\AddOns\\GearCompass\\media\\"
local GOLD, SOFT, TEXT = { 1, 0.83, 0.42 }, { 0.74, 0.68, 0.56 }, { 0.94, 0.90, 0.81 }
ns.GOLD, ns.SOFT, ns.TEXT = GOLD, SOFT, TEXT
local SCENE = { [389] = "fire", [3065] = "cave", [2999] = "crypt", [43] = "forest", [36] = "cave", [33] = "keep", [48] = "sea", [34] = "keep",
  [2998] = "desert", [2959] = "arcane", [90] = "cave", [47] = "camp", [189] = "keep", [2970] = "sea", [129] = "camp", [3039] = "camp",
  [70] = "desert", [209] = "desert", [349] = "forest", [2994] = "sea", [109] = "forest", [230] = "fire", [429] = "ruins", [2974] = "forest",
  [229] = "fire", [289] = "crypt", [329] = "crypt", [3001] = "arcane", [2981] = "snow", [249] = "fire", [3052] = "ruins", [409] = "fire",
  [469] = "fire", [309] = "forest", [509] = "desert", [531] = "desert", [533] = "crypt" }
function ns.scene(map) return "scene_" .. (SCENE[map] or "keep") end

-- The game finds new files only when it starts. Until then a font can not be loaded, and the game's own one steps in.
ns.media = true
local function font(name, file, size, color, stand)
  local f = CreateFont("GearCompass" .. name)
  local fine, ok = pcall(f.SetFont, f, DIR .. file .. ".ttf", size, "")
  if not fine or ok == false or not f:GetFont() then
    ns.media = false
    f:CopyFontObject(_G[stand] or stand)
  end
  f:SetTextColor(color[1], color[2], color[3])
  f:SetShadowColor(0, 0, 0, 0.9)
  f:SetShadowOffset(1, -1)
  return f
end
local F = {
  title = font("Title", "head", 25, GOLD, "GameFontNormalLarge"),
  head = font("Head", "head", 16, GOLD, "GameFontNormal"),
  bold = font("Bold", "bold", 14, TEXT, "GameFontHighlight"),
  gain = font("Gain", "bold", 14, { 0.46, 0.88, 0.37 }, "GameFontGreen"),
  text = font("Text", "text", 13.5, TEXT, "GameFontHighlight"),
  small = font("Small", "text", 12.5, SOFT, "GameFontDisableSmall"),
}

function ns.text(parent, kind, align)
  local s = parent:CreateFontString(nil, "OVERLAY")
  s:SetFontObject(F[kind])
  s:SetJustifyH(align or "LEFT")
  s:SetWordWrap(false)
  return s
end

function ns.pic(parent, file, layer, level)
  local t = parent:CreateTexture(nil, layer or "ARTWORK", nil, level or 0)
  if file then t:SetTexture(DIR .. file .. ".tga") end
  return t
end

function ns.flat(parent, layer, level, r, g, b, a)
  local t = parent:CreateTexture(nil, layer, nil, level or 0)
  t:SetColorTexture(r, g, b, a or 1)
  return t
end

local SIGN = { boss = 0, rare = 1, trash = 2, shared = 3, quest = 4, chest = 5, close = 6, find = 7 }
function ns.sign(t, kind)
  local i = SIGN[kind] or 0
  local x, y = i % 4 / 4, math.floor(i / 4) / 2
  t:SetTexCoord(x, x + 0.25, y, y + 0.5)
end

function ns.crest(t, class)
  local i = (class or 7) - 1
  local x, y = i % 4 / 4, math.floor(i / 4) / 4
  t:SetTexCoord(x, x + 0.25, y, y + 0.25)
end

-- a thin line around a frame
function ns.line(f, r, g, b, a, layer)
  local l = {}
  for i = 1, 4 do l[i] = ns.flat(f, layer or "BORDER", 2, r, g, b, a) end
  l[1]:SetPoint("TOPLEFT") l[1]:SetPoint("TOPRIGHT") l[1]:SetHeight(1)
  l[2]:SetPoint("BOTTOMLEFT") l[2]:SetPoint("BOTTOMRIGHT") l[2]:SetHeight(1)
  l[3]:SetPoint("TOPLEFT") l[3]:SetPoint("BOTTOMLEFT") l[3]:SetWidth(1)
  l[4]:SetPoint("TOPRIGHT") l[4]:SetPoint("BOTTOMRIGHT") l[4]:SetWidth(1)
  return l
end

-- the golden frame, cut from one picture: corners keep their size, edges are stretched
function ns.frame(parent, size)
  local f = CreateFrame("Frame", nil, parent)
  f:SetPoint("TOPLEFT", -4, 4)
  f:SetPoint("BOTTOMRIGHT", 4, -4)
  f:SetFrameLevel(parent:GetFrameLevel() + 20)
  local c = 0.32
  local function part(x1, x2, y1, y2)
    local t = ns.pic(f, "frame", "OVERLAY", 1)
    t:SetTexCoord(x1, x2, y1, y2)
    return t
  end
  local function corner(p, x1, x2, y1, y2) local t = part(x1, x2, y1, y2); t:SetSize(size, size); t:SetPoint(p) end
  corner("TOPLEFT", 0, c, 0, c)
  corner("TOPRIGHT", 1 - c, 1, 0, c)
  corner("BOTTOMLEFT", 0, c, 1 - c, 1)
  corner("BOTTOMRIGHT", 1 - c, 1, 1 - c, 1)
  local e, w = 0.125, size * 0.125 / c
  local t = part(0.45, 0.55, 0, e) t:SetHeight(w) t:SetPoint("TOPLEFT", size, 0) t:SetPoint("TOPRIGHT", -size, 0)
  t = part(0.45, 0.55, 1 - e, 1) t:SetHeight(w) t:SetPoint("BOTTOMLEFT", size, 0) t:SetPoint("BOTTOMRIGHT", -size, 0)
  t = part(0, e, 0.45, 0.55) t:SetWidth(w) t:SetPoint("TOPLEFT", 0, -size) t:SetPoint("BOTTOMLEFT", 0, size)
  t = part(1 - e, 1, 0.45, 0.55) t:SetWidth(w) t:SetPoint("TOPRIGHT", 0, -size) t:SetPoint("BOTTOMRIGHT", 0, size)
  return f
end

-- a button; "red" for what matters, "dark" for the rest
function ns.button(parent, w, h, kind, look)
  local b = CreateFrame("Button", nil, parent)
  b:SetSize(w, h)
  b.back = ns.flat(b, "BACKGROUND", 0, 0.12, 0.09, 0.06) -- in case the picture is not there yet
  b.back:SetAllPoints()
  b.bg = ns.pic(b, kind, "BACKGROUND", 1)
  b.bg:SetAllPoints()
  b.lines = ns.line(b, 0.79, 0.59, 0.24, kind == "red" and 1 or 0.7)
  b.label = ns.text(b, look or "bold", "CENTER")
  b.label:SetPoint("LEFT", 6, 0)
  b.label:SetPoint("RIGHT", -6, 0)
  local hl = ns.flat(b, "HIGHLIGHT", 0, 1, 0.9, 0.65, 0.12)
  hl:SetAllPoints()
  return b
end

function ns.closeButton(parent, size)
  local b = CreateFrame("Button", nil, parent)
  b:SetSize(size, size)
  b.x = ns.pic(b, "signs", "ARTWORK")
  b.x:SetAllPoints()
  ns.sign(b.x, "close")
  b.x:SetVertexColor(GOLD[1], GOLD[2], GOLD[3], 0.55)
  b:SetScript("OnEnter", function(self) self.x:SetVertexColor(1, 0.45, 0.3, 1) end)
  b:SetScript("OnLeave", function(self) self.x:SetVertexColor(GOLD[1], GOLD[2], GOLD[3], 0.55) end)
  return b
end

-- colours of rarity, a little brighter than the game's so that they read well on the dark ground
local QUALITY = { [0] = { 0.62, 0.62, 0.62 }, { 1, 1, 1 }, { 0.12, 1, 0 }, { 0.29, 0.61, 1 }, { 0.76, 0.44, 1 }, { 1, 0.5, 0 } }
function ns.tone(q) return unpack(QUALITY[q or 1] or QUALITY[1]) end

-- picture of an item with a border in the colour of its rarity
function ns.icon(parent, size)
  local i = { edge = ns.flat(parent, "ARTWORK", 0, 1, 1, 1), dark = ns.flat(parent, "ARTWORK", 1, 0.05, 0.04, 0.03), tex = ns.pic(parent, nil, "ARTWORK", 2) }
  i.edge:SetSize(size, size)
  i.dark:SetPoint("TOPLEFT", i.edge, 1, -1)
  i.dark:SetPoint("BOTTOMRIGHT", i.edge, -1, 1)
  i.tex:SetPoint("TOPLEFT", i.edge, 2, -2)
  i.tex:SetPoint("BOTTOMRIGHT", i.edge, -2, 2)
  i.tex:SetTexCoord(0.08, 0.92, 0.08, 0.92)
  function i:SetShown(s) self.edge:SetShown(s) self.dark:SetShown(s) self.tex:SetShown(s) end
  function i:set(id, q)
    local r, g, b = ns.tone(q)
    self.edge:SetVertexColor(r, g, b, 0.9)
    self.tex:SetTexture(C_Item.GetItemIconByID and C_Item.GetItemIconByID(id) or 134400)
    self:SetShown(true)
  end
  return i
end

-- The picture the game shows while it loads a dungeon, cut to the shape it is needed in. The ones made for Forever are
-- wide with empty bands, the old ones have the game's logo at the top.
function ns.art(tex, inst, w, h)
  if not inst or not inst.art then
    tex:SetTexture(DIR .. ns.scene(inst and inst.map) .. ".tga")
    tex:SetTexCoord(0, 1, 0.06, 0.96)
    return
  end
  local ratio, top, bottom = 4 / 3, 0.235, 0.795
  if inst.wide then ratio, top, bottom = 16 / 9, 0.164, 0.836 end
  local shape, box = ratio / (bottom - top), w / h
  local l, r = 0, 1
  if box > shape then
    local cut = (bottom - top) * (1 - shape / box) / 2
    top, bottom = top + cut, bottom - cut
  else
    local cut = (1 - box / shape) / 2
    l, r = cut, 1 - cut
  end
  tex:SetTexture(inst.art)
  tex:SetTexCoord(l, r, top, bottom)
end

-- the face of a creature as on the unit frames; needs the number of its model
function ns.face(tex, look)
  if not look or look == 0 or not SetPortraitTextureFromCreatureDisplayID then return false end
  return pcall(SetPortraitTextureFromCreatureDisplayID, tex, look)
end

-- a star: filled for what is on the list
function ns.star(parent, size)
  local t = ns.pic(parent, "stars", "ARTWORK", 3)
  t:SetSize(size, size)
  function t:mark(on, hot)
    self:SetTexCoord(on and 0.5 or 0, on and 1 or 0.5, 0, 1)
    if on then self:SetVertexColor(1, 1, 1, 1) else self:SetVertexColor(GOLD[1], GOLD[2], GOLD[3], hot and 1 or 0.75) end
  end
  return t
end

function ns.num(n)
  n = tostring(n)
  return ns.lang() == "de" and (n:gsub("%.", ",")) or n
end
