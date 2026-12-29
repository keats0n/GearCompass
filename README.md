# GearCompass

Begleit-App und Addon für World of Warcraft: Forever. English version below.

## Start

1. [`GearCompass.exe` herunterladen](../../releases/latest), an einen Ort legen, an dem sie bleiben kann, und starten.
2. In der App auf „Addon installieren“ klicken und WoW Forever neu starten.
3. Im Spiel `/gc` eingeben, Items eintragen, auf „Mit App abgleichen“ klicken.

Windows warnt beim ersten Start, weil die Datei nicht signiert ist: „Weitere Informationen“, dann „Trotzdem ausführen“.

## Updates

Die App sucht stündlich nach neuen Versionen und zeigt oben einen Knopf. Ein Klick ersetzt App und Addon.
Neue Itemdaten holt sie ohne Klick. Fehlende deutsche Namen lädt sie von Wowhead nach und merkt sie sich.

## Im Spiel

- `/gc` öffnet das Fenster mit deinen Listen („To Get“) und „Dungeon“. Der Knopf an der Minikarte tut dasselbe, ein Rechtsklick darauf gleicht sofort ab.
- Unter „Dungeon“ wählst du, für welches deiner Gearsets die Upgrades gelten. Ohne Auswahl zählt, was du trägst.
- Beim Betreten eines Dungeons oder Raids zeigt ein Hinweis die besten Upgrades.
- Strg+Alt+Klick auf ein Item setzt es auf deine Liste.
- Der Stern neben einem Item setzt es auf die Liste und nimmt es wieder herunter. Rechtsklick: andere Liste wählen, bei Mats auch die Menge.
- Droppt etwas von deiner Liste, erscheint ein Banner neben dem Würfel- oder Lootfenster. Was du bekommst, wird abgehakt. `/gc test` zeigt, wie das aussieht.
- `/gc add <Name, ID oder Link>`, `/gc sync`, `/gc lang de` oder `en`

WoW schreibt Addon-Daten nur bei `/reload` oder beim Ausloggen auf die Festplatte. Deshalb lädt „Mit App abgleichen“ das Interface neu. Was die App daraus berechnet, zum Beispiel deine Upgrades je Dungeon, kommt oft erst beim nächsten Abgleich ins Spiel.

Loggst du dich mit einem anderen Charakter ein oder machst ein `/reload`, wechselt die App von selbst zu ihm. Beim allerersten Einloggen kennt sie ihn noch nicht, dann klappt es ab dem ersten Abgleich. Oben kannst du jederzeit einen anderen ansehen.

## Chance pro Run

Zu jedem Dungeon steht, wie viele Upgrades ein Run im Schnitt für dich droppt, oder die Chance darauf, wenn es meist höchstens eins ist. Grundlage sind die Drops, die Spieler bisher erfasst haben. Weil das bei manchen Bossen erst wenige Kills sind, rückt die App solche Werte in Richtung einer gleichmäßigen Verteilung. Rares und optionale Bosse zählen so oft mit, wie sie in echten Runs gelegt wurden. Set-Tokens fehlen in der Rechnung, und ob du den Wurf gewinnst, weiß die App auch nicht.

## Runs & Loot

Das Addon schreibt in jedem Dungeon und Raid mit, wann welcher Boss lag, was ab grüner Qualität gedroppt ist und wer es bekommen hat. Die Historie findest du unter „Dungeons“ bei „Runs & Loot“. Sie liegt nur auf deinem PC (`history.json` neben den Einstellungen), und jeden Run kannst du dort löschen. Ob WoW alles verrät, hängt vom Spiel ab: Hält es einen Gewinner geheim, bleibt das Feld leer.

## Live-Karte

Unter „Live“ zeigt die App den Dungeon, in dem du bist: Karte, Route, Bosse, deine Position und den möglichen Loot. Oben wählst du, für welche Spezialisierung die Upgrades gelten.

Betrittst du einen Dungeon oder Raid, öffnet sich die Seite von selbst, und beim Verlassen landest du wieder dort, wo du vorher warst. Läufst du als Geist zurück, bleibt sie stehen. In den Einstellungen kannst du das abschalten oder das Livedungeon-Popout wählen: Dann kommt die Karte in einem eigenen Fenster, zum Beispiel auf dem zweiten Bildschirm, und die App bleibt auf ihrer Seite.

- Damit alles sofort ankommt, zeichnet das Addon in Dungeons und Raids eine Linie an den oberen Rand des Spiels: einen Pixel hoch, 384 Pixel breit und fast schwarz. Die App liest nur diese Ecke vom Bildschirm ab. Nach dem Einloggen ist die Linie auch draußen für etwa 15 Sekunden da. So weiß die App, welcher Charakter gerade spielt. Sie liest keinen Speicher aus und schickt nichts ans Spiel. Das klappt im Fenster und im Vollbild, solange die Ecke frei ist. Ausschalten kannst du es in den Einstellungen.
- Rechnet WoW sein Bild auf eine andere Auflösung um, ist die feine Linie nicht lesbar. Die App merkt das und lässt das Addon nach dem nächsten `/reload` größer zeichnen.
- Ohne die Linie liest die App nur das Kampflog. Das schreibt WoW verzögert und in Schüben.
- Wo du in einem Dungeon stehst und wohin du schaust, gibt WoW an Addons nicht heraus. Genaue Punkte stehen nur im Kampflog, also nach Kämpfen und Zaubern. Der Pfeil erscheint nur, solange so ein Punkt stimmt. Läufst du weiter, bleibt dort ein Punkt stehen, und ein Kreis zeigt, wie weit du seitdem gekommen sein kannst. Damit neue Punkte schneller kommen, lässt das Addon WoW das Log alle zehn Sekunden schreiben, sofern es das Log selbst eingeschaltet hat. Dabei kommt jedes Mal eine zusätzliche Kopfzeile ins Log.
- Zieht ihr einen Boss an einer anderen Stelle als eingezeichnet, merkt sich die App den Platz.
- Karten und Dungeonbilder kommen aus deinen eigenen Spieldateien, die App liest sie nur.

## Quests

Unter „Quests“ stehen alle Quests aus Forever. Du suchst nach Quest, NPC, Item, ID oder Wowhead-Link, auf Deutsch und Englisch, und filterst nach Gebiet, Art, Stufe und Belohnung. Zu jedem Gebiet gibt es eine Karte mit den Questgebern: gelb kannst du annehmen, blau ist wiederholbar, grau geht noch nicht, und für Quests in deinem Log siehst du Ziele und Abgabe.

- Jede Quest zeigt Auftrag, NPCs, Fundorte mit Dropchance, Voraussetzungen, Belohnungen samt Ruf und die Questreihe mit allem, was danach kommt.
- NPCs und Objekte haben eigene Seiten mit Karte, Quests, Loot und Verkaufsware. Bei Items steht, für welche Quests du sie brauchst.
- Was du schon erledigt hast und was im Log ist, weiß die App vom Addon. Der Stand ist der vom letzten `/reload` oder Ausloggen.
- Fehlen den Daten der Auftrag, ein Name oder ein Ort, holt die App das von Wowhead, sobald du die Seite öffnest, und merkt es sich.

## BiS-Listen

Es gibt keine offizielle Liste von Blizzard. Die App fasst Wowhead, wowtbc.gg und WoWSims zusammen: Oben steht, was die meisten Quellen empfehlen.

Die Charakterseite zeigt aus derselben Liste, was dir noch fehlt und dich verbessert. Pre-Raid oder Raid stellst du auf beiden Seiten zusammen um.

Was es in Forever noch nicht gibt, empfiehlt die App nicht: Loot aus Raids, die nicht offen sind, von den alten Weltbossen und aus den Quests und Rezepten dazu. Sobald etwas davon in den Daten auftaucht, ist es von selbst wieder da.

## Grenzen

- Die Bewertung ist eine Schätzung: Hitcap, Setboni, Verzauberungen und viele Spezialeffekte zählen nicht mit. Unter Stufe 60 sind die Gewichte Faustregeln.
- Fundorte und Dropchancen von Materialien stammen aus Spielerdaten, ein Teil davon aus Classic.
- Für rund 1.100 der 12.547 Items ist noch keine Quelle bekannt, vor allem für neue Forever-Items.
- Manche Dropchancen stammen aus Classic. Die App schreibt es dann dazu.

Einstellungen liegen unter `%AppData%\GearCompass`.

---

# English

1. [Download `GearCompass.exe`](../../releases/latest), put it where it can stay and run it. It opens in its own window (Edge or Chrome).
2. Click “Install addon” in the app.
3. Start WoW Forever. If it was already running, restart it once.
4. Type `/gc` in the game, add items, click “Sync with app”.

Windows warns on first start because the file is not signed: “More info”, then “Run anyway”.
WoW only writes addon data to disk on `/reload` or logout, which is why syncing reloads the interface.

Every dungeon shows how many upgrades a run drops for you on average, or the chance of one. This is based on the drops players have recorded so far, sometimes from only a few kills. Rares and optional bosses count as often as they were killed in real runs, set tokens are left out, and winning the roll is up to you.

In every dungeon and raid the addon notes when each boss went down, what dropped (green or better) and who got it. The history is under “Dungeons”, “Runs & loot”. It stays on your PC, and you can delete any run there.

The live page shows the map of the dungeon you are in, with route, bosses, position and possible loot. It opens by itself when you enter a dungeon or raid and goes back to the page before when you leave; the settings can turn that off, or open it as a popout, a window of its own for your second screen. So that everything arrives at once, the addon draws a line along the upper edge of the game while you are inside, and for about 15 seconds after you log in, so the app knows which character is playing: one pixel high, 384 wide and nearly black. The app reads that corner of the screen; it reads no memory and sends nothing to the game, and the settings can turn it off. Without it the app follows the combat log, which WoW writes in chunks and with a delay. WoW does not tell addons where exactly you stand inside a dungeon. Exact spots come from the log only, so after fights and spells. The arrow is there only while such a spot is right. When you walk on, a dot stays behind and a circle shows how far you can have come since. To get new spots sooner the addon has WoW write its log every ten seconds, provided the addon turned the log on itself; each time this adds a header line to the log. Maps and dungeon pictures come from your own game files.

“Quests” holds every quest of Forever. Search by quest, NPC, item, ID or Wowhead link, filter by zone, kind, level and reward, and see the quest givers of a zone on its map: yellow is ready to pick up, blue is repeatable, grey has to wait, and quests in your log show their objectives and where to turn them in. Every quest has its task, NPCs, places with drop chances, requirements, rewards including reputation, and its chain with everything that follows. NPCs and objects have pages of their own, and items tell you which quests need them. What is done or in your log comes from the addon, as of the last `/reload` or logout. If the data lacks a task, a name or a place, the app looks it up at Wowhead when you open the page, and remembers it.

The character page shows the picks of the BiS list you are still missing. The app does not recommend what Forever does not have yet: loot from raids that are not open, from the old world bosses, and from the quests and recipes that go with them. It comes back by itself once it shows up in the data.

The app looks for new versions every hour; one click replaces app and addon. Item data updates by itself.

## Publish a new version

Raise the number in `version.txt` and `addon/GearCompass/GearCompass.toc`, describe the change in `notes.json`, push to `main`.
The workflow tests, builds and publishes it. Every running app then offers the update.

## Build from source

Go 1.24 or newer, no other packages: `go build -ldflags "-H windowsgui" -o GearCompass.exe .`
Tests: `go test .`, `python tests/e2e.py <binary>` (needs `lupa`), `python tests/monkey.py <binary>` (random characters and clicks), `python tests/ui.py` (needs Playwright and a running app) `python tests/close.py <binary>` (closing the window, needs Playwright) and `python tests/update.py`. `tools/prep.py` rebuilds the data snapshot, `tools/icons.py` the pictures of quest items, `tools/guide.py` the dungeon guides and quest texts.

## Licence and data

GPL-3.0, see LICENSE. Data:

- Zenial Gear Data (GPL-3.0), built from game tables, Questie/QuestieDB and vmangos: https://github.com/ZenialAddons/Zenial-Gear-Data
- Icons and tooltips: Wowhead, fetched one by one when an item is shown and kept on disk
- Icon names: https://github.com/wowdev/wow-listfile
- Fonts: Almendra and Alegreya Sans (SIL Open Font License), see FONTS-LICENSE.txt
- Talent trees, best in slot lists, tier 0.5 and Undermine Reals: ForeverTrackerPlus (GPL-3.0), https://github.com/imfleek/ForeverTrackerPlus
- Where materials and recipes drop: forever-db (GPL-3.0; merges QuestieDB, VMaNGOS, cMaNGOS, AllTheThings, pfQuest and Drop Tables by the Drop Tables contributors, CC BY-SA 4.0), https://github.com/Woulve/forever-db
- QuestieDB, places, German names and quest requirements (GPL-3.0 terms): https://github.com/Questie/QuestieDB
- Dungeon routes, rooms, places of the bosses and how the maps fit together: Forever Dungeon Routes (GPL-3.0), https://github.com/checkov23/foreverdungeonroutes
- Quest texts, German names and the models of creatures: cMaNGOS classic-db (GPL-3.0), https://github.com/cmangos/classic-db
- Reading the game's archives (`casc.go`) follows OBS Forever Dungeon Live Map (GPL-3.0), https://github.com/catubba/obs-forever-dungeon-live-map
- Pictures of creatures and zone maps: Wowhead, fetched when they are shown and kept on disk
- Data: Danpiel's LibForeverLoot, LibForeverFactions, LibForeverProfessions and LibForeverQuests (MIT), built from World of Warcraft: Forever's game data (names and game content (c) Blizzard Entertainment), EG Link data by Efficient Games (https://efficient.games, CC BY 4.0, changed: combined, filtered, rounded) and AllTheThings (MIT).

Not affiliated with or endorsed by Blizzard Entertainment.
