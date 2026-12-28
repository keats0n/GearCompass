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
- Klick auf ein Item im Fenster: andere Liste wählen, bei Mats auch die Menge.
- `/gc add <Name, ID oder Link>`, `/gc sync`, `/gc lang de` oder `en`

WoW schreibt Addon-Daten nur bei `/reload` oder beim Ausloggen auf die Festplatte. Deshalb lädt „Mit App abgleichen“ das Interface neu. Was die App daraus berechnet, zum Beispiel deine Upgrades je Dungeon, kommt oft erst beim nächsten Abgleich ins Spiel.

## BiS-Listen

Es gibt keine offizielle Liste von Blizzard. Die App fasst Wowhead, wowtbc.gg und WoWSims zusammen: Oben steht, was die meisten Quellen empfehlen.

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

The app looks for new versions every hour; one click replaces app and addon. Item data updates by itself.

## Publish a new version

Raise the number in `version.txt` and `addon/GearCompass/GearCompass.toc`, describe the change in `notes.json`, push to `main`.
The workflow tests, builds and publishes it. Every running app then offers the update.

## Build from source

Go 1.24 or newer, no other packages: `go build -ldflags "-H windowsgui" -o GearCompass.exe .`
Tests: `go test .`, `python tests/e2e.py <binary>` (needs `lupa`) and `python tests/update.py`. `tools/prep.py` rebuilds the data snapshot.

## Licence and data

GPL-3.0, see LICENSE. Data:

- Zenial Gear Data (GPL-3.0), built from game tables, Questie/QuestieDB and vmangos: https://github.com/ZenialAddons/Zenial-Gear-Data
- Icons and tooltips: Wowhead, fetched one by one when an item is shown and kept on disk
- Icon names: https://github.com/wowdev/wow-listfile
- Fonts: Almendra and Alegreya Sans (SIL Open Font License), see FONTS-LICENSE.txt
- Talent trees, best in slot lists, tier 0.5 and Undermine Reals: ForeverTrackerPlus (GPL-3.0), https://github.com/imfleek/ForeverTrackerPlus
- Where materials and recipes drop: forever-db (GPL-3.0; merges QuestieDB, VMaNGOS, cMaNGOS, AllTheThings, pfQuest and Drop Tables by the Drop Tables contributors, CC BY-SA 4.0), https://github.com/Woulve/forever-db
- QuestieDB, places, German names and quest requirements (GPL-3.0 terms): https://github.com/Questie/QuestieDB
- Data: Danpiel's LibForeverLoot, LibForeverFactions, LibForeverProfessions and LibForeverQuests (MIT), built from World of Warcraft: Forever's game data (names and game content (c) Blizzard Entertainment), EG Link data by Efficient Games (https://efficient.games, CC BY 4.0, changed: combined, filtered, rounded) and AllTheThings (MIT).

Not affiliated with or endorsed by Blizzard Entertainment.
