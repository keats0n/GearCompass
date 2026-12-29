local ADDON, ns = ...

-- ------------------------------------------------------------------ language
local T = {
  enUS = {
    title = "GearCompass", search = "Search, or shift-click an item",
    empty = "Your list is empty. Type an item name above, or Ctrl+Alt+click an item anywhere in the game.",
    sync = "Sync with app", syncTip = "Reloads the interface. WoW only writes addon data to disk on a reload or logout, so this is what sends your list to the PC app and fetches changes from it.",
    added = "%s is on your list.", exists = "%s is already on “%s”.", removed = "%s removed from your list.",
    wanted = "On your GearCompass list", noresult = "No item found.", add = "Add", have = "owned",
    openprof = "Open your profession windows once so the app knows your recipes.",
    here = "On your list and found here: %d", noapp = "The PC app has not sent details yet. Click “%s”.",
    amount = "Amount", onlist = "List", editTip = "Click: change list or amount", addTip = "Click: put on your list", offTip = "Click: take off your list. Right-click: other list", putOn = "Put on list", isOn = "On your list", moved = "%s is now on “%s”.", combat = "Not possible in combat.",
    help = "/gc – open list   /gc add <item>   /gc sync   /gc lang de|en",
    minimap = "Click: open or close GearCompass", minisync = "Right-click: sync with app", worn = "Worn gear", newset = "sync first", set = "Set: %s", geared = "Your gear differs from what the app knows. Click “%s”.",
    goals = "To Get", all = "All lists", newlist = "New list, then Enter", dungeon = "Dungeon", upgrades = "%d upgrades in %s", oneIn = "1 upgrade in %s", showall = "Click to see all of them",
    noups = "No upgrade for you here.", needsync = "Sync with the app once, then your upgrades show up here.",
    again = "The app has your character now. Sync once more, then your upgrades show up here. Still nothing? Then the PC app is not running.",
    more = "Where to get the new entries arrives with the next sync.", badlist = "That name is taken or does not work. Up to 30 characters, 20 lists at most.",
    stale = "You reached level 60. Sync once so the rating fits.", choose = "Pick a dungeon or raid", back = "All dungeons",
    replaces = "replaces %s", empty_slot = "slot is still empty", inbags = "%s in your bags or bank is better", quest = "Quest: %s",
    trash = "Trash", shared = "Several bosses", effect = "special effect not counted", levels = "Level %d–%d",
    ap = "attack power", sp = "spell power", heal = "healing", pt = "points", spec = "Rated for %s", unknownItem = "Item %d",
    mygoals = "All lists", nItems = "%d items", oneItem = "1 item", nHave = "%d of them owned", dungeons = "Dungeons and raids", goal = "on your list",
    nFor = "%d upgrades for %s", oneFor = "1 upgrade for %s", rated = "Specialization: %s", relaunch = "Start WoW again once to load the new look.",
    pending = "Unsent changes. Click “%s”.", livestate = "Live link to the app is on.",
    fault = "Something went wrong here. Please send a screenshot of this message.\n\nGearCompass %s\n%s",
    liveOn = "Live link on: changes reach the app right away.",
    drops = "On your To Get list", got = "Got it, ticked off your list", gotHead = "Received", clear = "Take off list", clearTip = "Takes everything you have received off the list.", other = "Elsewhere", unknown = "Source arrives with the next sync",
    sortUps = "most upgrades", sortCh = "best chance per run", ch = "about %d%% chance of an upgrade per run", avg = "%s upgrades per run on average", chS = "about %d%% per run", avgS = "%s per run", bestWing = "Best wing: %s, %s", sortLevel = "level", sortName = "name", sort = "Sort: %s", noup = "no upgrades", upN = "%d upgrades", up1 = "1 upgrade", lv = "Level %d–%d", lv1 = "Level %d", raid = "Raid", inset = "In your set %s", have2 = "received", onN = "%d on your list",
    test = "Example", profession = "Professions", vendors = "Vendors", world = "World drops and auction house", pvp = "PvP", hoverBoss = "Point at a boss to see it.",
  },
  deDE = {
    title = "GearCompass", search = "Item suchen oder Umschalt-Klick",
    empty = "Deine Liste ist leer. Tippe oben einen Itemnamen ein oder klicke irgendwo im Spiel mit Strg+Alt auf ein Item.",
    sync = "Mit App abgleichen", syncTip = "Lädt das Interface neu. WoW schreibt Addon-Daten nur beim Neuladen oder Ausloggen auf die Festplatte. So gelangt deine Liste in die PC-App, und Änderungen aus der App kommen ins Spiel.",
    added = "%s steht jetzt auf deiner Liste.", exists = "%s steht schon auf „%s“.", removed = "%s wurde von der Liste entfernt.",
    wanted = "Auf deiner GearCompass-Liste", noresult = "Kein Item gefunden.", add = "Hinzufügen", have = "hast du",
    openprof = "Öffne einmal deine Berufsfenster, damit die App deine Rezepte kennt.",
    here = "Von deiner Liste gibt es hier: %d", noapp = "Die PC-App hat noch keine Details geschickt. Klicke auf „%s“.",
    amount = "Menge", onlist = "Liste", editTip = "Klick: Liste oder Menge ändern", addTip = "Klick: auf deine Liste setzen", offTip = "Klick: von der Liste nehmen. Rechtsklick: andere Liste", putOn = "Auf die Liste", isOn = "Auf deiner Liste", moved = "%s steht jetzt auf „%s“.", combat = "Im Kampf nicht möglich.",
    help = "/gc – Liste öffnen   /gc add <Item>   /gc sync   /gc lang de|en",
    minimap = "Klick: GearCompass öffnen oder schließen", minisync = "Rechtsklick: mit App abgleichen", worn = "Angelegt", newset = "erst abgleichen", set = "Set: %s", geared = "Deine Ausrüstung ist anders als in der App. Klicke auf „%s“.",
    goals = "To Get", all = "Alle Listen", newlist = "Neue Liste, dann Enter", dungeon = "Dungeon", upgrades = "%d Upgrades in %s", oneIn = "1 Upgrade in %s", showall = "Klick: alle anzeigen",
    noups = "Hier gibt es kein Upgrade für dich.", needsync = "Gleiche einmal mit der App ab, dann erscheinen hier deine Upgrades.",
    again = "Die App kennt deinen Charakter jetzt. Gleiche noch einmal ab, dann erscheinen hier deine Upgrades. Passiert nichts, läuft die PC-App nicht.",
    more = "Fundorte der neuen Einträge kommen mit dem nächsten Abgleich.", badlist = "Den Namen gibt es schon, oder er passt nicht. Erlaubt sind 30 Zeichen und höchstens 20 Listen.",
    stale = "Du hast Stufe 60 erreicht. Gleiche einmal ab, damit die Bewertung passt.", choose = "Wähle einen Dungeon oder Raid", back = "Alle Dungeons",
    replaces = "ersetzt %s", empty_slot = "Slot ist noch leer", inbags = "%s in Tasche oder Bank ist besser", quest = "Quest: %s",
    trash = "Trash", shared = "Mehrere Bosse", effect = "Spezialeffekt nicht eingerechnet", levels = "Stufe %d–%d",
    ap = "Angriffskraft", sp = "Zaubermacht", heal = "Heilung", pt = "Punkte", spec = "Bewertet für %s", unknownItem = "Item %d",
    mygoals = "Alle Listen", nItems = "%d Items", oneItem = "1 Item", nHave = "%d davon hast du schon", dungeons = "Dungeons und Raids", goal = "auf deiner Liste",
    nFor = "%d Upgrades für %s", oneFor = "1 Upgrade für %s", rated = "Spezialisierung: %s", relaunch = "Starte WoW einmal neu, damit der neue Look geladen wird.",
    pending = "Deine Änderungen sind noch nicht in der App. Klicke auf „%s“.", livestate = "Live-Verbindung zur App ist an.",
    fault = "Hier ist etwas schiefgegangen. Schick bitte einen Screenshot von dieser Meldung.\n\nGearCompass %s\n%s",
    liveOn = "Live-Verbindung an: Änderungen kommen sofort in der App an.",
    drops = "Auf deiner To-Get-Liste", got = "Erhalten und abgehakt", gotHead = "Erhalten", clear = "Von Liste nehmen", clearTip = "Nimmt alles Erhaltene von der Liste.", other = "Anderswo", unknown = "Fundort kommt mit dem nächsten Abgleich",
    sortUps = "meiste Upgrades", sortCh = "beste Chance pro Run", ch = "pro Run ca. %d %% Chance auf ein Upgrade", avg = "pro Run im Schnitt %s Upgrades", chS = "ca. %d %% pro Run", avgS = "Ø %s pro Run", bestWing = "Bester Flügel: %s, %s", sortLevel = "Stufe", sortName = "Name", sort = "Sortiert: %s", noup = "keine Upgrades", upN = "%d Upgrades", up1 = "1 Upgrade", lv = "Stufe %d–%d", lv1 = "Stufe %d", raid = "Raid", inset = "In deinem Set %s", have2 = "erhalten", onN = "%d auf deiner Liste",
    test = "Beispiel", profession = "Berufe", vendors = "Händler", world = "Weltbeute und Auktionshaus", pvp = "PvP", hoverBoss = "Zeig auf einen Boss, um ihn zu sehen.",
  },
}
function ns.lang()
  local l = GearCompassDB and GearCompassDB.lang
  if l == "de" or l == "en" then return l end
  return GetLocale() == "deDE" and "de" or "en"
end
ns.L = setmetatable({}, { __index = function(_, k)
  local t = ns.lang() == "de" and T.deDE or T.enUS
  return t[k] or T.enUS[k] or k
end })
local L = ns.L

function ns.print(msg) DEFAULT_CHAT_FRAME:AddMessage("|cffe0b452GearCompass|r " .. msg) end

-- Forever can hand out "secret" values in instances; never compute with those.
local secret
function secret(v) return issecretvalue and issecretvalue(v) or false end
local try
function try(f, ...)
  if type(f) ~= "function" then return nil end
  local ok, a, b, c, d = pcall(f, ...)
  if ok then return a, b, c, d end
end

-- the first thing a function gives, unless it fails or the game keeps it secret
local function plain(f, ...)
  local v = try(f, ...)
  if v == nil or secret(v) then return nil end
  return v
end

ns.secret, ns.try, ns.plain = secret, try, plain

-- ------------------------------------------------------------------ item index
local byID = {}
local order = {}
local function buildIndex()
  for id, q, slot, rl, sp, en, de in ns.index:gmatch("(%d+):(%d+):(%d+):(%d+):(%d+):([^|\n]*)|([^\n]*)") do
    id = tonumber(id)
    local e = { id = id, q = tonumber(q), slot = tonumber(slot), rl = tonumber(rl), sp = tonumber(sp),
                en = en, de = de ~= "" and de or en }
    e.key = (e.en .. "\n" .. e.de):lower()
    byID[id] = e
    order[#order + 1] = e
  end
  ns.index = nil
end

-- string.lower leaves umlauts alone, so fold them on both sides of the search
local FOLD = { ["Ä"] = "ä", ["Ö"] = "ö", ["Ü"] = "ü" }
local function fold(s) return (s:gsub("\195[\132\150\156]", FOLD):lower()) end

-- full matches first, then names that start with the text, then the rest
function ns.search(text, limit)
  local want = fold(text)
  local full, start, late, out = {}, {}, {}, {}
  if #want < 2 then return out end
  for _, e in ipairs(order) do
    if not e.folded then e.folded = "\n" .. fold(e.key) .. "\n" end
    if e.folded:find(want, 1, true) then
      local at = e.folded:find("\n" .. want, 1, true)
      local to = e.folded:find("\n" .. want .. "\n", 1, true) and full or at and start or late
      if #to < limit then to[#to + 1] = e end
    end
  end
  for _, l in ipairs({ full, start, late }) do
    for _, e in ipairs(l) do if #out < limit then out[#out + 1] = e end end
  end
  return out
end

function ns.item(id)
  local e = byID[id]
  if e then return ns.lang() == "de" and e.de or e.en, e.q, e.rl end
  local name, _, q, _, rl = try(C_Item.GetItemInfo, id)
  if not name then try(C_Item.RequestLoadItemDataByID, id) end
  return name or L.unknownItem:format(id), q or 1, rl or 0
end
function ns.entry(id) return byID[id] end

function ns.color(q)
  local c = ITEM_QUALITY_COLORS and ITEM_QUALITY_COLORS[q or 1]
  return c and c.hex or "|cffffffff"
end

-- accepts an item link, a Wowhead link, "item=123", or a plain number
function ns.parseItem(text)
  local id = text:match("item[:=](%d+)") or text:match("^%s*(%d+)%s*$")
  return id and tonumber(id) or nil
end

-- ------------------------------------------------------------------ list
function ns.char() return ns.me end
function ns.list() return ns.me and ns.me.list or {} end

function ns.has(id) return ns.me and ns.me.list[id] ~= nil end

-- every item is on one list; entries without a name belong to the first one, "To Get"
function ns.lists() return ns.me and ns.me.lists or {} end
local function known(name)
  for i, l in ipairs(ns.lists()) do if l == name then return i end end
end
ns.knownList = known

function ns.newList(name)
  name = (name or ""):gsub("[%c|\"\\]", ""):gsub("%s+", " "):gsub("^ ", ""):gsub(" $", "")
  if not ns.me or name == "" or (strlenutf8 and strlenutf8(name) or #name) > 30 or name:lower() == "to get" then return end
  for _, l in ipairs(ns.lists()) do if l:lower() == name:lower() then return l end end
  if #ns.lists() >= 20 then return end
  ns.me.lists = ns.me.lists or {}
  ns.me.lists[#ns.me.lists + 1] = name
  ns.dirty = true
  return name
end

function ns.listName(l) return (l or "") == "" and L.goals or l end

-- to another list; "" is the first one
function ns.move(id, list)
  local e = ns.me and ns.me.list[id]
  if not e or (e.l or "") == list or list ~= "" and not known(list) then return end
  e.l = list ~= "" and list or nil
  ns.dirty = true
  local name, q = ns.item(id)
  ns.print(L.moved:format(ns.color(q) .. name .. "|r", ns.listName(list)))
  if ns.refresh then ns.refresh() end
end

-- how many are wanted; 0 or nothing means just the item
function ns.amount(id, n)
  local e = ns.me and ns.me.list[id]
  n = math.min(99999, math.max(0, math.floor(tonumber(n) or 0)))
  if not e or (e.n or 0) == n then return end
  e.n = n > 0 and n or nil
  ns.dirty = true
  if ns.refresh then ns.refresh() end
end

-- enough of it in bags, bank or on the character
function ns.questLog()
  local log = {}
  for i = 1, (try(C_QuestLog.GetNumQuestLogEntries) or 0) do
    local q = try(C_QuestLog.GetInfo, i)
    if q and not q.isHeader and not secret(q.questID) and q.questID and not q.isHidden then log[#log + 1] = q.questID end
  end
  table.sort(log)
  return log
end
-- how far a quest is: "3/10" and what the game says to it, for each objective
function ns.progress(id)
  local out = {}
  local l = C_QuestLog.GetQuestObjectives and try(C_QuestLog.GetQuestObjectives, id)
  for _, o in ipairs(type(l) == "table" and l or {}) do
    local a, b = o.numFulfilled, o.numRequired
    if type(a) ~= "number" or type(b) ~= "number" or secret(a) or secret(b) then a, b = o.finished and 1 or 0, 1 end
    out[#out + 1] = { n = a .. "/" .. b, text = type(o.text) == "string" and not secret(o.text) and o.text:gsub("[|\n]", " ") or "" }
  end
  return out
end

function ns.done(id)
  local e = ns.me.list[id]
  if e and e.g then return true end
  return (ns.me.count and ns.me.count[id] or 0) >= math.max(1, e and e.n or 1)
end

function ns.add(id, quiet, list)
  if not ns.me then return end
  local name, q = ns.item(id)
  local text = ns.color(q) .. name .. "|r"
  if ns.me.list[id] then
    if not quiet then ns.print(L.exists:format(text, ns.listName(ns.me.list[id].l))) end
    return
  end
  ns.me.list[id] = { t = GetServerTime(), l = list and known(list) and list or nil }
  local c = try(C_Item.GetItemCount, id, true)
  local e = byID[id]
  if type(c) == "number" and not secret(c) and c > 0 and e and e.slot > 0 then ns.me.list[id].g = GetServerTime() end
  ns.dirty = true
  if not quiet then ns.print(L.added:format(text)) end
  if ns.refresh then ns.refresh() end
end

function ns.remove(id, quiet)
  if not ns.me or not ns.me.list[id] then return end
  ns.me.list[id] = nil
  ns.dirty = true
  local name, q = ns.item(id)
  if not quiet then ns.print(L.removed:format(ns.color(q) .. name .. "|r")) end
  if ns.refresh then ns.refresh() end
end

-- ------------------------------------------------------------------ what the app needs to know about the character
-- keys and entry items, so "do I have the key" works before the app ever ran
local KEYS = { 16309, 12344, 7146, 13704, 18249, 12382, 11000, 6893, 277136, 11140 }
local PROFS = { 171, 164, 333, 202, 165, 197, 185, 129, 356, 186, 182, 393 }

local function knows(spell)
  if try(IsPlayerSpell, spell) == true then return true end
  if C_SpellBook and try(C_SpellBook.IsSpellKnown, spell) == true then return true end
  return false
end

-- stats a random suffix ("of the Bear") adds; the item data does not know them
local SUFFIX = { ITEM_MOD_STRENGTH_SHORT = "str", ITEM_MOD_AGILITY_SHORT = "agi", ITEM_MOD_STAMINA_SHORT = "sta", ITEM_MOD_INTELLECT_SHORT = "int",
  ITEM_MOD_SPIRIT_SHORT = "spi", ITEM_MOD_ATTACK_POWER_SHORT = "ap", ITEM_MOD_MELEE_ATTACK_POWER_SHORT = "ap", ITEM_MOD_RANGED_ATTACK_POWER_SHORT = "rap",
  ITEM_MOD_SPELL_POWER_SHORT = "sp", ITEM_MOD_SPELL_HEALING_DONE_SHORT = "heal", ITEM_MOD_POWER_REGEN0_SHORT = "mp5", ITEM_MOD_MANA_REGENERATION_SHORT = "mp5",
  ITEM_MOD_HEALTH_REGEN_SHORT = "hp5", ITEM_MOD_ARCANE_DAMAGE_DONE_SHORT = "sp_arcane", ITEM_MOD_FIRE_DAMAGE_DONE_SHORT = "sp_fire", ITEM_MOD_FROST_DAMAGE_DONE_SHORT = "sp_frost",
  ITEM_MOD_HOLY_DAMAGE_DONE_SHORT = "sp_holy", ITEM_MOD_NATURE_DAMAGE_DONE_SHORT = "sp_nature", ITEM_MOD_SHADOW_DAMAGE_DONE_SHORT = "sp_shadow" }
-- Forever keeps a random ending in the bonus IDs of the link, older clients in a field of its own. Either way the
-- game knows the stats of the link; what the plain item has is taken off, so only the ending is left.
local function suffix(link, extra)
  link = type(link) == "string" and not secret(link) and link or ""
  local id, rest = link:match("item:(%d+):([%d:%-]*)")
  if not id then return end
  local f, i = {}, 0
  for v in (rest .. ":"):gmatch("([^:]*):") do i = i + 1; f[i] = tonumber(v) or 0 end
  if (f[6] or 0) == 0 and (f[12] or 0) == 0 then return end
  local out
  local plain = try(C_Item.GetItemStats, "item:" .. id) or {}
  for k, v in pairs(try(C_Item.GetItemStats, link) or {}) do
    if SUFFIX[k] and type(v) == "number" and not secret(v) then
      local base = plain[k]
      v = v - (type(base) == "number" and not secret(base) and base or 0)
      if v ~= 0 then out = out or {}; out[SUFFIX[k]] = (out[SUFFIX[k]] or 0) + v end
    end
  end
  if not out then return end
  out.n = link:match("|h%[(.-)%]|h")
  extra[tonumber(id)] = out
  ns.links[tonumber(id)] = link:match("|H(item:[^|]+)|h")
end
ns.links = {} -- the full links of such items, for their tooltips

local lastBank = 0
local function scanBags(me, deepBank)
  local n, bags, equip, extra = {}, {}, {}, {}
  local function bag(b)
    for s = 1, (try(C_Container.GetContainerNumSlots, b) or 0) do
      local id = try(C_Container.GetContainerItemID, b, s)
      if id then
        local info = try(C_Container.GetContainerItemInfo, b, s)
        local c = info and info.stackCount or 1
        n[id] = (n[id] or 0) + c
        if byID[id] then bags[id] = (bags[id] or 0) + c; suffix(info and info.hyperlink, extra) end
      end
    end
  end
  for b = 0, 5 do bag(b) end
  for slot = 1, 19 do
    local id = try(GetInventoryItemID, "player", slot)
    if id then n[id] = (n[id] or 0) + 1; equip[slot] = id; suffix(try(GetInventoryItemLink, "player", slot), extra) end
  end
  me.equip, me.bag, me.extra = equip, bags, extra
  -- GetItemCount also sees the bank, once the client has loaded it
  local function deep(id)
    local c = try(C_Item.GetItemCount, id, true)
    if c and not secret(c) and c > (n[id] or 0) then n[id] = c end
  end
  for _, id in ipairs(KEYS) do deep(id) end
  for _, id in ipairs(ns.craftItems) do deep(id) end
  for _, id in ipairs(ns.app.track or {}) do deep(id) end
  for id in pairs(me.list) do deep(id) end
  me.count = n
  -- what lies in the bank: all minus what is carried. Asking for every item takes a moment, so not each time.
  if deepBank or not me.bank then
    local bank = {}
    for _, e in ipairs(order) do
      local all = e.slot > 0 and try(C_Item.GetItemCount, e.id, true)
      if all and not secret(all) and all > 0 then
        local carried = try(C_Item.GetItemCount, e.id) or 0
        if all > carried then bank[e.id] = all - carried end
      end
    end
    -- an unopened bank reads as empty; do not forget what was seen before
    if next(bank) or ns.bankSeen then me.bank = bank end
  end
end

-- something from the list has arrived: it stays ticked off, also when it is sold or put away later
function ns.checkGot(quiet)
  if not ns.me then return end
  for id, e in pairs(ns.me.list) do
    if not e.g and not e.n then
      local c = try(C_Item.GetItemCount, id, true)
      if type(c) == "number" and not secret(c) and c > 0 then
        e.g = GetServerTime()
        ns.dirty = true
        if not quiet and ns.gotItem then ns.gotItem(id) end
      end
    end
  end
end
function ns.clearGot()
  for id, e in pairs(ns.me and ns.me.list or {}) do
    if ns.done(id) and (not ns.me.cur or (e.l or "") == ns.me.cur) then ns.me.list[id] = nil; ns.dirty = true end
  end
  if ns.refresh then ns.refresh() end
end

-- talent points per tree; the tree with the most points is the specialization
function ns.treePoints(class, cfg)
  local trees = ns.talents and ns.talents[class]
  if not trees or not cfg or secret(cfg) then return end
  local p, read = { 0, 0, 0 }, false
  for t, nodes in ipairs(trees) do
    for _, node in ipairs(nodes) do
      local i = try(C_Traits.GetNodeInfo, cfg, node)
      local r = i and i.ID ~= 0 and i.ranksPurchased
      if type(r) == "number" and not secret(r) then read = true; p[t] = p[t] + r end
    end
  end
  return read and p or nil
end
local function scanTalents(me)
  local p, best = ns.treePoints(me.class, C_ClassTalents and try(C_ClassTalents.GetActiveConfigID)), 0
  if not p then return end
  for t = 1, 3 do if p[t] > (p[best] or 0) then best = t end end
  me.tree, me.points = best, table.concat(p, ",")
end

-- sets saved in the character window; slots a set leaves alone are marked
local function scanSets(me)
  local ids = C_EquipmentSet and try(C_EquipmentSet.GetEquipmentSetIDs)
  if type(ids) ~= "table" then return end
  local out = {}
  for _, id in ipairs(ids) do
    local name, icon, _, on = try(C_EquipmentSet.GetEquipmentSetInfo, id)
    local items, skip = try(C_EquipmentSet.GetItemIDs, id), try(C_EquipmentSet.GetIgnoredSlots, id)
    if type(name) == "string" and not secret(name) and type(items) == "table" and not secret(items) then
      local e = { n = name, i = tonumber(icon), on = on and true or nil, spec = try(C_EquipmentSet.GetEquipmentSetAssignedSpec, id), it = {}, skip = {} }
      for s = 1, 19 do
        local x = items[s]
        if type(x) == "number" and not secret(x) and x > 1 then e.it[s] = x end
        if type(skip) == "table" and skip[s] then e.skip[s] = true end
      end
      out[#out + 1] = e
    end
  end
  me.sets = out
end

-- shirt and tabard: the app has no data about them, so it gets name and picture from here
local function scanLook(me)
  me.look = {}
  for _, s in ipairs({ 4, 19 }) do
    local id = me.equip[s]
    local name, _, q = id and try(C_Item.GetItemInfo, id)
    if name then me.look[s] = { n = name, q = q, i = try(C_Item.GetItemIconByID, id) } end
  end
end

-- worn gear and saved sets as one line, to notice that something has changed since the app last heard of it
local function gearLine(me)
  if not me.equip then return nil end
  local t = {}
  for s = 1, 18 do t[#t + 1] = me.equip[s] or 0 end
  for _, e in ipairs(me.sets or {}) do
    t[#t + 1] = e.n
    for s = 1, 18 do t[#t + 1] = e.skip[s] and "x" or e.it[s] or 0 end
  end
  return table.concat(t, ",")
end
function ns.gearChanged() return ns.sent ~= nil and ns.me ~= nil and gearLine(ns.me) ~= ns.sent end

function ns.snapshot(deepBank)
  local me = ns.me
  if not me then return end
  me.level = UnitLevel("player")
  me.faction = UnitFactionGroup("player")
  local _, classID = UnitClassBase("player")
  me.class = classID
  local _, _, raceID = UnitRace("player")
  me.race = raceID
  me.money = GetMoney()
  me.updated = GetServerTime()
  me.locale = GetLocale()

  local done = try(C_QuestLog.GetAllCompletedQuestIDs)
  if type(done) == "table" and #done > 0 then me.quests = table.concat(done, ",") end
  local log = ns.questLog()
  me.log, me.prog = table.concat(log, ","), {}
  for _, id in ipairs(log) do
    local l = ns.progress(id)
    if #l > 0 then
      me.prog[id] = {}
      for i, o in ipairs(l) do me.prog[id][i] = o.n .. "|" .. o.text end
    end
  end

  local skills, any = {}, false
  for _, id in ipairs(PROFS) do
    local s = C_SkillInfo and try(C_SkillInfo.GetSkillLineInfoByID, id)
    if s and (s.maxRank or 0) > 0 then skills[id] = s.rank; any = true end
  end
  if not any and GetProfessions then
    for _, idx in pairs({ GetProfessions() }) do
      local ok, _, _, rank, _, _, _, line = pcall(GetProfessionInfo, idx)
      if ok and line then skills[line] = rank end
    end
  end
  me.skills = skills

  local rep = {}
  for _, id in ipairs(ns.factionIDs) do
    local f = try(C_Reputation.GetFactionDataByID, id)
    if f and f.currentStanding and not secret(f.currentStanding) then rep[id] = f.currentStanding end
  end
  me.rep = rep

  me.recipes = me.recipes or {}
  for id in pairs(me.list) do
    local e = byID[id]
    if e and e.sp > 0 and knows(e.sp) then me.recipes[e.sp] = true end
  end
  for _, sp in ipairs(ns.app.spells or {}) do if knows(sp) then me.recipes[sp] = true end end

  local _, rank = try(GetPVPLifetimeStats)
  me.pvp = type(rank) == "number" and rank or 0
  scanTalents(me)
  scanBags(me, deepBank)
  scanSets(me)
  scanLook(me)
  ns.checkGot(not ns.ready)
  ns.ready = true
  if ns.changed then ns.changed() end
end

-- a profession window shows every recipe; remember the learned ones
local function scanRecipes()
  if not ns.me or not C_TradeSkillUI then return end
  if try(C_TradeSkillUI.IsTradeSkillLinked) or try(C_TradeSkillUI.IsNPCCrafting) then return end
  local base = try(C_TradeSkillUI.GetBaseProfessionInfo)
  local ids = try(C_TradeSkillUI.GetAllRecipeIDs)
  if not base or type(ids) ~= "table" or #ids == 0 then return end
  ns.me.recipes = ns.me.recipes or {}
  for _, id in ipairs(ids) do
    local r = try(C_TradeSkillUI.GetRecipeInfo, id)
    if r and r.learned then ns.me.recipes[id] = true end
  end
  ns.me.scanned = ns.me.scanned or {}
  if base.professionID then ns.me.scanned[base.professionID] = GetServerTime() end
end

function ns.sync()
  if InCombatLockdown() then ns.print(L.combat) return end
  ns.snapshot(true)
  if ns.me then ns.me.asked = true end -- the app has been told about this character
  ReloadUI()
end

-- ------------------------------------------------------------------ changes made in the app
local function applyOps()
  local last = GearCompassDB.lastOp or 0
  for _, op in ipairs(ns.app.ops or {}) do
    if op.id > last then
      local c = GearCompassDB.chars[op.char]
      if c then
        local at
        c.lists = c.lists or {}
        for i, l in ipairs(c.lists) do if l == op.l then at = i end end
        if op.op == "add" then
          local e = c.list[op.item] or { t = op.t }
          e.l = at and op.l or nil
          e.n = op.n and op.n > 0 and op.n or nil
          c.list[op.item] = e
        elseif op.op == "got" then if c.list[op.item] then c.list[op.item].g = op.t end
        elseif op.op == "remove" then c.list[op.item] = nil
        elseif op.op == "newlist" then if not at and op.l ~= "" then c.lists[#c.lists + 1] = op.l end
        elseif at then -- rename, dellist: the items of a deleted list go to the first one
          if op.op == "rename" then c.lists[at] = op.to else table.remove(c.lists, at) end
          for _, e in pairs(c.list) do if e.l == op.l then e.l = op.to ~= "" and op.to or nil end end
        end
      end
      GearCompassDB.lastOp = op.id
    end
  end
end

-- ------------------------------------------------------------------ hints in the game
local lastMap
local function announce()
  local _, kind, _, _, _, _, _, map = GetInstanceInfo()
  if secret(map) then return end
  if kind == "none" then
    if lastMap and ns.left then ns.left() end
    lastMap = nil
    return
  end
  if map == lastMap then return end
  lastMap = map
  local out = {}
  for id in pairs(ns.list()) do
    local i = ns.app.info and ns.app.info[id]
    if i and not ns.done(id) and i.m then
      for _, m in ipairs(i.m) do
        if m == map then
          local name, q = ns.item(id)
          out[#out + 1] = "  " .. ns.color(q) .. name .. "|r – " .. (i[ns.lang()] or "")
          break
        end
      end
    end
  end
  if ns.entered then ns.entered(map) end
  if #out > 0 then
    ns.print(L.here:format(#out))
    for _, line in ipairs(out) do DEFAULT_CHAT_FRAME:AddMessage(line) end
  end
end

local function hookTooltip()
  if not (TooltipDataProcessor and Enum and Enum.TooltipDataType) then return end
  TooltipDataProcessor.AddTooltipPostCall(Enum.TooltipDataType.Item, function(tip, data)
    local id = data and data.id
    if not id or secret(id) or not ns.has(id) then return end
    tip:AddLine(L.wanted, 0.88, 0.71, 0.32)
    local i = ns.app.info and ns.app.info[id]
    if i and i[ns.lang()] then tip:AddLine(i[ns.lang()], 0.8, 0.85, 0.88, true) end
  end)
end

-- the item it would replace, next to the tooltip, as the game does for bags. For a gear set that is not worn, the
-- game can not know what to compare with, so the piece of that set is shown.
local twin
function ns.tooltip(owner, id, over, line)
  GameTooltip:SetOwner(owner, "ANCHOR_RIGHT")
  GameTooltip:SetHyperlink(ns.links[id] or "item:" .. id)
  if line then GameTooltip:AddLine(line, 0.88, 0.71, 0.32) end
  GameTooltip:Show()
  if twin then twin:Hide() end
  if not over then return end
  local lo = ns.loadout and ns.loadout()
  if (not lo or not lo.set or lo.on) and GameTooltip_ShowCompareItem then
    if pcall(GameTooltip_ShowCompareItem, GameTooltip) then return end
  end
  if not twin then
    twin = CreateFrame("GameTooltip", "GearCompassTwin", UIParent, "GameTooltipTemplate")
    twin:SetFrameStrata("TOOLTIP")
  end
  twin:SetOwner(GameTooltip, "ANCHOR_NONE")
  twin:ClearAllPoints()
  local right = (GameTooltip:GetRight() or 0) * GameTooltip:GetEffectiveScale() / UIParent:GetEffectiveScale()
  if right + 260 < UIParent:GetWidth() then twin:SetPoint("TOPLEFT", GameTooltip, "TOPRIGHT", 2, 0)
  else twin:SetPoint("TOPRIGHT", GameTooltip, "TOPLEFT", -2, 0) end
  twin:SetHyperlink(ns.links[over] or "item:" .. over)
  twin:AddLine(lo and lo.name and L.inset:format(lo.name) or L.worn, 0.88, 0.71, 0.32)
  twin:Show()
end
function ns.tooltipHide()
  GameTooltip:Hide()
  if twin then twin:Hide() end
end

-- ------------------------------------------------------------------ events
local pending = false
local function later()
  if pending then return end
  pending = true
  C_Timer.After(3, function() pending = false; if not InCombatLockdown() then ns.snapshot() end end)
end

local f = CreateFrame("Frame")
local on = {}
function on.ADDON_LOADED(name)
  if name ~= ADDON then return end
  f:UnregisterEvent("ADDON_LOADED")
  GearCompassDB = GearCompassDB or {}
  GearCompassDB.v = 1
  GearCompassDB.addon = C_AddOns and try(C_AddOns.GetAddOnMetadata, ADDON, "Version") or nil
  ns.version = GearCompassDB.addon
  GearCompassDB.chars = GearCompassDB.chars or {}
  ns.app = GearCompass_AppData or {}
  buildIndex()
  applyOps()
  hookTooltip()
end
function on.PLAYER_LOGIN()
  local name, realm = UnitName("player"), GetRealmName()
  local key = name .. "-" .. realm
  local me = GearCompassDB.chars[key] or {}
  GearCompassDB.chars[key] = me
  me.name, me.realm, me.list = name, realm, me.list or {}
  ns.me = me
  ns.sent = gearLine(me) -- this is what was saved, and so what the app has read
  if ns.setupUI then ns.setupUI() end
  if ns.setupAlert then ns.setupAlert() end
  if ns.setupRuns then ns.setupRuns() end
  if ns.setupLive then ns.setupLive() end
  later()
end
function on.PLAYER_ENTERING_WORLD() later(); C_Timer.After(2, announce) end
on.ZONE_CHANGED_NEW_AREA = function() C_Timer.After(2, announce) end
on.TRADE_SKILL_LIST_UPDATE = scanRecipes
function on.BANKFRAME_OPENED()
  ns.bankSeen = true
  C_Timer.After(1, function() if not InCombatLockdown() then ns.snapshot(true) end end)
end
function on.BAG_UPDATE_DELAYED() if ns.ready then ns.checkGot() end later() end
for _, e in ipairs({ "QUEST_TURNED_IN", "QUEST_ACCEPTED", "UPDATE_FACTION",
                     "SKILL_LINES_CHANGED", "PLAYER_LEVEL_UP", "PLAYER_EQUIPMENT_CHANGED",
                     "EQUIPMENT_SETS_CHANGED", "EQUIPMENT_SWAP_FINISHED" }) do on[e] = later end
f:SetScript("OnEvent", function(_, e, ...) on[e](...) end)
for e in pairs(on) do pcall(f.RegisterEvent, f, e) end

-- Ctrl+Alt+click on any item (bags, loot, chat, dungeon journal, other addons)
if HandleModifiedItemClick then
  hooksecurefunc("HandleModifiedItemClick", function(link)
    if not link or secret(link) or not (IsControlKeyDown() and IsAltKeyDown()) then return end
    local id = ns.parseItem(link)
    if id then ns.add(id) end
  end)
end

SLASH_GEARCOMPASS1, SLASH_GEARCOMPASS2 = "/gc", "/gearcompass"
SlashCmdList.GEARCOMPASS = function(msg)
  local cmd, rest = msg:match("^(%S*)%s*(.-)$")
  cmd = cmd:lower()
  if cmd == "" then ns.toggle()
  elseif cmd == "sync" then ns.sync()
  elseif cmd == "lang" and (rest == "de" or rest == "en") then GearCompassDB.lang = rest; ns.refresh()
  elseif cmd == "test" and ns.testAlert then ns.testAlert()
  elseif cmd == "add" and rest ~= "" then
    local id = ns.parseItem(rest)
    if not id then local r = ns.search(rest, 1)[1]; id = r and r.id end
    if id then ns.add(id) else ns.print(L.noresult) end
  else ns.print(L.help) end
end
function GearCompass_OnCompartmentClick() ns.toggle() end
