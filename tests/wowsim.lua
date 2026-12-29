-- Minimal stand-in for the Forever client: enough API to run the addon for real.
local log = {}
SIM_LOG = log
local function noop() end
local count = 0
local function widget(kind, parent)
  count = count + 1
  -- what the addon sets is written down, so that tests/preview.py can draw the window
  local w = { kind = kind, scripts = {}, shown = true, text = "", parent = parent, nr = count, points = {}, set = {}, kids = {} }
  if parent then parent.kids[#parent.kids + 1] = w end
  local m = {}
  function m:SetScript(e, f) self.scripts[e] = f end
  function m:RegisterEvent(e) SIM_EVENTS[e] = SIM_EVENTS[e] or {}; SIM_EVENTS[e][self] = true end
  function m:UnregisterEvent(e) if SIM_EVENTS[e] then SIM_EVENTS[e][self] = nil end end
  function m:Show() local was = self.shown; self.shown = true; if not was and self.scripts.OnShow then self.scripts.OnShow(self) end end
  function m:Hide() self.shown = false end
  function m:SetShown(s) if s then self:Show() else self:Hide() end end
  function m:IsShown() return self.shown end
  function m:SetText(t) assert(type(t) == "string" or type(t) == "number", "SetText needs text"); self.text = t; if self.scripts.OnTextChanged then self.scripts.OnTextChanged(self) end end
  function m:GetText() return self.text end
  function m:HasFocus() return false end
  function m:GetWidth() return 140 end
  function m:GetFrameLevel() return self.set.SetFrameLevel and self.set.SetFrameLevel[1] or self.parent and self.parent:GetFrameLevel() + 1 or 0 end
  function m:GetEffectiveScale() return 1 end
  function m:IsMouseOver() return SIM.over ~= nil and SIM.over == self end
  function m:SetFont(f, s) self.set.SetFont = { f, s }; return true end
  function m:GetFont() return unpack(self.set.SetFont or {}) end
  function m:SetPoint(...) self.points[#self.points + 1] = { n = select("#", ...), ... } end
  function m:ClearAllPoints() self.points = {} end
  function m:SetAllPoints() self.points = { { n = 1, "TOPLEFT" }, { n = 1, "BOTTOMRIGHT" } } end
  function m:SetScrollChild(c) self.child = c; c.points = { { n = 1, "TOPLEFT" } } end
  function m:SetVerticalScroll(y) self.scroll = y end
  function m:CreateTexture(_, layer, _, sub) local t = widget("Texture", self); t.layer, t.sub = layer, sub or 0; return t end
  function m:CreateFontString(_, layer) local t = widget("FontString", self); t.layer, t.sub = layer, 0; return t end
  function m:GetPoint() return "CENTER", nil, "CENTER", 0, 0 end
  function m:AddMessage(t) log[#log + 1] = t end
  function m:AddLine(t) assert(type(t) == "string"); log[#log + 1] = "TIP " .. t end
  -- in the real client the alpha of SetVertexColor and SetAlpha are the same thing: the later call wins
  function m:SetVertexColor(r, g, b, a) local v = self.set.SetVertexColor; self.set.SetVertexColor = { r, g, b, a or v and v[4] or 1 } end
  function m:SetAlpha(a) self.set.SetAlpha = { a }; if self.kind == "Texture" then local v = self.set.SetVertexColor or { 1, 1, 1 }; v[4] = a; self.set.SetVertexColor = v end end
  function m:GetRight() return 900 end
  function m:GetCenter() return self == UIParent and 683 or SIM.center or 1000, 400 end
  function m:SetDisplayInfo(d) assert(type(d) == "number"); self.model = d end
  function m:CreateAnimationGroup() return setmetatable({}, { __index = function() return function() return setmetatable({}, { __index = function() return noop end }) end end }) end
  for _, n in ipairs({ "SetFontObject","SetTextColor","SetShadowColor","SetShadowOffset","CopyFontObject","EnableMouseWheel","SetSize","SetColorTexture","SetJustifyH","SetWordWrap","SetTexture","SetFrameStrata","SetMovable","SetClampedToScreen","EnableMouse","RegisterForDrag","SetAutoFocus","SetMaxLetters","ClearFocus","SetWidth","SetHeight","SetFrameLevel","SetTexCoord","SetHighlightTexture","SetOwner","SetHyperlink","StartMoving","StopMovingOrSizing","SetEnabled","SetNumeric","RegisterForClicks","SetScale","SetPortraitZoom","SetFacing","SetSnapToPixelGrid","SetTexelSnappingBias" }) do if not m[n] then m[n] = function(self, ...) self.set[n] = { ... }; if n == "SetText" then return end end end end
  return setmetatable(w, { __index = function(_, k) local f = m[k]; if not f and k:match("^%u") then error("widget method missing: " .. k) end; return f end })
end
SIM_EVENTS, SIM_TIMERS, SIM_HOOKS = {}, {}, {}
function CreateFont(name) local w = widget("Font"); _G[name] = w; return w end
function CreateFrame(kind, name, parent, tpl) local w = widget(kind, parent); if name then _G[name] = w end; return w end
UIParent, Minimap, GameTooltip, DEFAULT_CHAT_FRAME = widget("Frame"), widget("Frame"), widget("Frame"), widget("Frame")
WorldFrame, LootFrame, GroupLootFrame1 = widget("Frame"), widget("Frame", UIParent), widget("Frame", UIParent)
LootFrame.shown, GroupLootFrame1.shown = false, false
function GetPhysicalScreenSize() return 1920, 1080 end
function SetPortraitTextureFromCreatureDisplayID(t, d) assert(type(d) == "number"); t.face = d end
function GameTooltip_ShowCompareItem() SIM.compared = (SIM.compared or 0) + 1 end
function PlaySound(s) assert(type(s) == "number"); SIM.sound = s end
function GetMinimapZoneText() return SIM.room or "" end
function GetPlayerFacing() return SIM.face end
function UnitAffectingCombat() return SIM.combat or false end
function UnitIsDeadOrGhost() return SIM.dead == true end
function UnitGUID(u) return u == "target" and SIM.target or SIM.party[u] and "Player-1-" .. SIM.party[u][1] or nil end
-- roles, and looking at others: their talents come a little later, and only of those nearby
function UnitGroupRolesAssigned(u) return SIM.roles and SIM.roles[u] or "NONE" end
function UnitIsUnit(a, b) return a == b end
function CanInspect(u) return SIM.theirs ~= nil and SIM.theirs[u] ~= nil end
function NotifyInspect(u) assert(CanInspect(u)); SIM.looked = (SIM.looked or 0) + 1; SIM.looking = nil; SIM.asked = u; if SIM.answer then C_Timer.After(1, SIM_INSPECTED) end end
function SIM_INSPECTED(guid) SIM.looking = SIM.asked; SIM_FIRE("INSPECT_READY", guid or UnitGUID(SIM.asked)) end
function ClearInspectPlayer() SIM.looking = nil end
INSTANCE_RESET_SUCCESS = "%s has been reset."
LOOT_ITEM, LOOT_ITEM_SELF = SIM.deLoot and "%s bekommt Beute: %s." or "%s receives loot: %s.", SIM.deLoot and "Ihr erhaltet Beute: %s." or "You receive loot: %s."
LOOT_ITEM_MULTIPLE, LOOT_ITEM_SELF_MULTIPLE = SIM.deLoot and "%s erhält Beute: %sx%d." or "%s receives loot: %sx%d.", SIM.deLoot and "Ihr erhaltet Beute: %sx%d." or "You receive loot: %sx%d."
LOOT_ROLL_ROLLED_NEED, LOOT_ROLL_ROLLED_GREED = "|HlootHistory:%d|h[Loot]|h: Need Roll - %d for %s by %s", "|HlootHistory:%d|h[Loot]|h: Greed Roll - %d for %s by %s"
LOOT_ROLL_PASSED, LOOT_ROLL_PASSED_SELF = "|HlootHistory:%d|h[Loot]|h: %s passed on: %s", "|HlootHistory:%d|h[Loot]|h: You passed on: %s"
SIM.party, SIM.hist = {}, {}
function UnitExists(u) return u == "player" or SIM.party[u] ~= nil end
function UnitClass(u) if u == "player" and SIM.cls then return unpack(SIM.cls) elseif u == "player" then return "Shaman", "SHAMAN", 7 end local p = SIM.party[u]; local c = p[2]:upper(); return p[2], c, ({ WARRIOR = 1, PALADIN = 2, HUNTER = 3, ROGUE = 4, PRIEST = 5, SHAMAN = 7, MAGE = 8, WARLOCK = 9, DRUID = 11 })[c] end
function IsInRaid() return false end
SIM.clock = 0
function GetTime() SIM.clock = SIM.clock + 0.1; return SIM.clock end
function GetUnitSpeed() return SIM.speed or 0, 7, 7, 4 end
function IsPlayerMoving() return (SIM.speed or 0) > 0 end
C_LootHistory = { GetSortedInfoForDrop = function(e, k) return SIM.hist[e][k] end, GetSortedDropsForEncounter = function(e) return SIM.hist[e] end }
function GetLootSourceInfo(i) return "Creature-0-4442-229-500-10429-000" .. (SIM.corpse or 1), 1 end
function IsResting() return false end
function GetLootRollItemLink(r) return SIM.rolls[r] and "|cff0070dd|Hitem:" .. SIM.rolls[r] .. "::::::::60:::::|h[" .. (SIM.names and SIM.names[SIM.rolls[r]] or "x") .. "]|h|r" end
function GetNumLootItems() return #(SIM.lootw or {}) end
function GetLootSlotLink(i) return "|cff0070dd|Hitem:" .. SIM.lootw[i] .. "::::::::60:::::|h[" .. (SIM.names and SIM.names[SIM.lootw[i]] or "x") .. "]|h|r" end
bit = bit or { bxor = function(a, b) local r, p = 0, 1; while a > 0 or b > 0 do local x, y = a % 2, b % 2; if x ~= y then r = r + p end; a, b, p = (a - x) / 2, (b - y) / 2, p * 2 end return r end }
UISpecialFrames, SlashCmdList, LEVEL = {}, {}, "Stufe"
ITEM_QUALITY_COLORS = {}; for i = 0, 7 do ITEM_QUALITY_COLORS[i] = { hex = "|cff00000" .. i } end
Enum = { TooltipDataType = { Item = 0 }, EncounterLootDropRollState = { NeedMainSpec = 0, NeedOffSpec = 1, Transmog = 2, Greed = 3, NoRoll = 4, Pass = 5 } }
TooltipDataProcessor = { AddTooltipPostCall = function(_, f) SIM_TIP = f end }
C_Timer = { After = function(t, f) SIM_TIMERS[#SIM_TIMERS + 1] = { t, f } end }
function hooksecurefunc(n, f) SIM_HOOKS[n] = SIM_HOOKS[n] or {}; table.insert(SIM_HOOKS[n], f) end
function HandleModifiedItemClick(l) for _, f in ipairs(SIM_HOOKS.HandleModifiedItemClick or {}) do f(l) end end
function IsControlKeyDown() return SIM.mod end
IsAltKeyDown = IsControlKeyDown
function IsShiftKeyDown() return SIM.shift end
function IsModifiedClick() return false end
function InCombatLockdown() return false end
function issecretvalue(v) return v == "SECRET" end
function GetLocale() return "deDE" end
SIM.began = os.time()
function GetServerTime() return SIM.now + os.time() - SIM.began end
function UnitName(u) if u and u ~= "player" then local p = SIM.party[u]; return p[1], p[3] end return SIM.name or "Te\"stheld", SIM.surname end
function GetRealmName() return "Everlook" end
function UnitLevel() return SIM.level end
function UnitFactionGroup() return "Horde", "Horde" end
function UnitClassBase() if SIM.cls then return SIM.cls[2], SIM.cls[3] end return "SHAMAN", 7 end
function UnitRace() return "Orc", "Orc", 2 end
function GetMoney() return 123456 end
function GetPVPLifetimeStats() return 10, 0 end
function GetInstanceInfo() return SIM.zone, SIM.zone and "party" or "none", 1, "", 5, 0, false, SIM.map end
function GetInventoryItemID(_, s) return SIM.equip[s] end
function GetInventoryItemLink(_, s) local i = SIM.equip[s]; return i and SIM_LINK(i) end
function SIM_LINK(i) return "|cff1eff00|Hitem:" .. i .. (SIM.suffix[i] and "::::::::60::::1:12761" or "::::::::60:::::") .. "|h[" .. (SIM.suffix[i] and SIM.suffix[i].name or "x") .. "]|h|r" end
function LoggingCombat(v) if v == false or v and (SIM.t or 0) >= 10 then SIM.logging = v end; if v ~= nil then SIM.logcalls = (SIM.logcalls or 0) + 1 end return SIM.logging end
C_ClassTalents = { GetActiveConfigID = function() return 7 end }
C_Traits = { GetNodeInfo = function(cfg, n) return { ID = n, ranksPurchased = cfg == -1 and (SIM.looking and SIM.theirs[SIM.looking][n] or 0) or cfg ~= -1 and SIM.talents[n] or 0 } end }
function IsPlayerSpell(s) return SIM.spells[s] or false end
function GetProfessions() return 1, 2 end
function GetProfessionInfo(i) return "x", 1, 1, 300, 0, 0, 165 end
function GetCursorInfo() end function ClearCursor() end function GetCursorPosition() return 0, 0 end
function ReloadUI() SIM.reloaded = true end
C_QuestLog = { GetAllCompletedQuestIDs = function() return SIM.done end, IsQuestFlaggedCompleted = function(q) for _, d in ipairs(SIM.done) do if d == q then return true end end return false end, GetNumQuestLogEntries = function() return #SIM.log + 1 end,
  GetQuestObjectives = function(id) return SIM.prog and SIM.prog[id] or {} end,
  GetInfo = function(i) if i == 1 then return { isHeader = true } end; return { questID = SIM.log[i - 1] } end }
C_SkillInfo = { GetSkillLineInfoByID = function(id) local r = SIM.skills[id]; return r and { skillID = id, rank = r, maxRank = 300 } end }
C_Reputation = { GetFactionDataByID = function(id) local r = SIM.rep[id]; return r and { factionID = id, currentStanding = r } end }
C_EquipmentSet = { GetEquipmentSetIDs = function() local l = {}; for i in ipairs(SIM.sets or {}) do l[i] = (i - 1) * 2 end return l end,
  GetEquipmentSetInfo = function(id) local s = SIM.sets[id / 2 + 1]; return s.name, s.icon, id, s.on or false, 16, 0, 0, 0, 0 end,
  GetItemIDs = function(id) return SIM.sets[id / 2 + 1].items end, GetIgnoredSlots = function(id) return SIM.sets[id / 2 + 1].skip or {} end,
  GetEquipmentSetAssignedSpec = function(id) return SIM.sets[id / 2 + 1].spec end }
C_SpellBook = { IsSpellKnown = function() return false end }
C_Container = { GetContainerNumSlots = function(b) return b == 0 and 16 or 0 end,
  GetContainerItemID = function(_, s) return SIM.bag[s] and SIM.bag[s][1] end, GetContainerItemInfo = function(_, s) return { stackCount = SIM.bag[s][2], hyperlink = SIM_LINK(SIM.bag[s][1]) } end }
C_Item = { GetItemCount = function(id, bank)
    local n = bank and SIM.bank[id] or 0
    for _, b in pairs(SIM.bag) do if b[1] == id then n = n + b[2] end end
    for _, e in pairs(SIM.equip) do if e == id then n = n + 1 end end
    return n
  end, GetItemStats = function(link) -- the plain item does not have what the ending adds
    local s = SIM.suffix[tonumber(link:match("item:(%d+)"))]
    if not s or not link:find(":12761") then return { ITEM_MOD_STAMINA_SHORT = s and s.plain } end
    local o = {}
    for k, v in pairs(s) do if k:find("^ITEM_") then o[k] = v + (k == "ITEM_MOD_STAMINA_SHORT" and s.plain or 0) end end
    return o
  end, GetItemInfo = function() end, RequestLoadItemDataByID = noop, GetItemIconByID = function() return 1 end }
C_TradeSkillUI = { IsTradeSkillLinked = function() return false end, IsNPCCrafting = function() return false end, GetBaseProfessionInfo = function() return { professionID = 165 } end,
  GetAllRecipeIDs = function() return { 19084, 19107 } end, GetRecipeInfo = function(id) return { learned = id == 19107 } end }
C_AddOns = { GetAddOnMetadata = function() return SIM.version end }
math.atan2 = math.atan2 or math.atan

function SIM_FIRE(e, ...) for w in pairs(SIM_EVENTS[e] or {}) do w.scripts.OnEvent(w, e, ...) end end
function SIM_RUNTIMERS() local t = SIM_TIMERS; SIM_TIMERS = {}; table.sort(t, function(a, b) return a[1] < b[1] end); for _, f in ipairs(t) do SIM.t = f[1]; f[2]() end end

-- same layout as the client writes
local function q(s) return '"' .. s:gsub("\\", "\\\\"):gsub('"', '\\"'):gsub("\n", "\\n") .. '"' end
local function ser(v, out)
  local t = type(v)
  if t == "table" then
    out[#out + 1] = "{\n"
    local n = #v
    for i = 1, n do ser(v[i], out); out[#out + 1] = ", -- [" .. i .. "]\n" end
    for k, x in pairs(v) do
      if not (type(k) == "number" and k >= 1 and k <= n and k % 1 == 0) then
        out[#out + 1] = "[" .. (type(k) == "string" and q(k) or tostring(k)) .. "] = "; ser(x, out); out[#out + 1] = ",\n"
      end
    end
    out[#out + 1] = "}"
  elseif t == "string" then out[#out + 1] = q(v)
  elseif t == "number" then out[#out + 1] = ("%.17g"):format(v)
  else out[#out + 1] = tostring(v) end
end
function SIM_SAVE() local o = { "\nGearCompassDB = " }; ser(GearCompassDB, o); o[#o + 1] = "\n"; return table.concat(o) end
