# HolyArrs German (Fork)

Dieser Fork von [HolyArrs/HolyArrs](https://github.com/HolyArrs/HolyArrs) ergänzt einen Filter für deutsche Usenet-Releases (German DL/ML, TRaSH-Sprachformate, eigene Sprach-Traits). Subbed/OmU und die von Hand gewählte Doppelfolge kann Upstream seit 1.3.21 selbst (#1242, #1247).

## Test-Image

`.github/workflows/german-image.yml` baut bei jedem Push auf `main` oder `german-*` ein Docker-Image:

```
ghcr.io/redzacmx3/holyarrs_german:<branch>   # z. B. :main oder :german-usenet-filter
```

## Upstream-Stand übernehmen

`.github/workflows/upstream-sync.yml` läuft jeden Montag um 4:17 UTC (oder von Hand unter *Actions*):

1. holt `HolyArrs/HolyArrs` `main` und merged es in den Branch `upstream-sync` (von diesem `main` aus),
2. gibt eigenen Migrationen eine neue Nummer, wenn Upstream ihre Nummer belegt hat (`.github/scripts/renumber-fork-migrations.sh`),
3. baut und testet die Teile des Forks,
4. öffnet einen Pull Request „Upstream-Update …“, den du prüfst und mergst.

Bei einem Merge-Konflikt bricht der Lauf ab; die Zusammenfassung des Laufs nennt die Dateien.

Damit der Lauf auch geänderte Upstream-Workflows pushen kann und die Checks auf dem PR laufen, braucht er ein Repository-Secret `SYNC_TOKEN`: ein Fine-grained Token nur für dieses Repository mit *Contents*, *Pull requests* und *Workflows* (Lesen und Schreiben). Ohne das Secret klappt es, solange Upstream nichts unter `.github/workflows` ändert.

## Deutsch fest eingebaut

Ab HolyArrs 1.3.0 ist nur Englisch im Programm, alle anderen Sprachen lädt der Server als signierte Pakete vom Upstream. Bis 1.3.14 passte ein Paket nur zu genau der Schlüsselliste, aus der es gebaut wurde, also wäre im Fork alles Englisch geblieben. Ab 1.3.15 nennen die Pakete ihre Schlüssel und passen auch zu anderen Builds; die eigenen Texte des Forks fehlen darin aber und blieben Englisch. Darum bleibt Deutsch im Fork fest eingebaut: `builtInWords` in `app/frontend/src/lib/core/i18n/i18n.svelte.ts` (Frontend; eine eigene Datei ginge über die 40-Dateien-Grenze von `lib/core`) und `app/backend/internal/plugins/languages_fork.go` (der Server meldet Deutsch als eingebaut und lädt dafür nie ein Paket). Neue Texte also wie bisher in `messages/de/*.json` pflegen.

Seit 1.4.0 liegen die Übersetzungen nicht mehr im Upstream-Repo, sondern in [HolyArrs/HolyArrs-Languages](https://github.com/HolyArrs/HolyArrs-Languages) (`languages/de/*.json`). Beim Abgleich darum `messages/de/*.json` aus dem Stand von HolyArrs-Languages zum neuen Release übernehmen und die eigenen Fork-Schlüssel (alle, die in `messages/en` nur der Fork hat) wieder dazulegen; `node scripts/check-lang.mjs de` muss "missing 0" melden.

## Migrationen

HolyArrs führt jede noch nicht gelaufene Migration aus, auch eine mit kleinerer Nummer als die neueste schon gelaufene. Eine umnummerierte Fork-Migration wird über ihren Namen wiedererkannt und nicht doppelt ausgeführt (`app/backend/internal/core/database/migrate.go`, Test `TestForkMigrationRenumberedBehindUpstream`). So kann ein NAS mit dem Fork-Image jederzeit auf einen neueren Stand gehen.

Achtung bei der Reihenfolge: Das Umbenennen verschiebt einen Eintrag nur auf eine freie Nummer. Bis 1.3.25 lief es in einem Durchgang; seit dem 1.3.28-Abgleich wiederholt es die Durchgänge, bis sich nichts mehr bewegt, weil sonst beim Verschieben aller Fork-Migrationen um wenige Nummern die ersten auf noch belegte Nummern träfen und doppelt liefen. Darum behält das Skript die Nummern der Fork-Migrationen, die nicht kollidieren, und hängt nur die kollidierenden hinten an. Wenn dadurch zwei Fork-Migrationen dieselbe Tabelle umbauen und die Reihenfolge kippt (beim 1.3.6-Abgleich `own_trait_language` nach `own_trait_per_minute`), muss die spätere alle Werte der früheren mitnehmen. `TestFork136Renumbering` prüft beides: ein NAS mit dem alten Stand und eine neue Datenbank. Für jeden späteren Abgleich mit neuen Upstream-Migrationen gibt es einen eigenen Test (`TestFork1315Renumbering`, `TestFork1325Renumbering`, `TestFork1328Renumbering`, `TestFork140Renumbering`, `TestFork148Renumbering`, `TestFork1414Renumbering`, `TestFork1416Renumbering`, `TestFork1426KeepsNumbers`); die Fork-Migrationen liegen seit 1.4.16 auf 0245–0250. Upstream lässt seit 1.4.26 Lücken (0275 bis 0338) und belegt diese Nummern nicht, darum bleiben sie dort.

Seit 1.4.0 hat Upstream `own_traits.renamed` (0216), seit 1.4.14 baut Upstream `own_traits` in `0234_own_trait_specs` selbst neu, damit `specs`-Merkmale gespeichert werden können. Der Fork ändert in dieser Upstream-Datei nur die Prüfung: sie nimmt auch die Fork-Merkmale `language` und `size_per_minute` an. Sonst würde das Update auf einer Datenbank mit solchen Merkmalen scheitern. Die früheren Fork-Umbauten von `own_traits` (heute 0246, 0247 und 0250) sind darum leer: sie liefen nach 0234 und könnten nur Spalten verlieren. Datenbanken, die sie schon ausgeführt haben, behalten ihren Eintrag. Ein späterer Fork-Umbau von `own_traits` muss alle Spalten (auch `renamed`) mitnehmen. `TestFork1414Renumbering` prüft ein NAS mit Sprach-, Pro-Minute- und umbenanntem Merkmal.

## Fork-Teile in eigenen Dateien

Damit Upstream-Dateien unter der 800-Zeilen-Grenze bleiben und beim Abgleich weniger Konflikte entstehen:
- `app/backend/internal/accounts/scopes_fork.go`: Rechte der Fork-Routen (Upkeep, Wünsche).
- `app/backend/internal/core/parts/table_fork.go`: Bereich (Part) der Fork-Routen (Upkeep, Wünsche); seit 1.4.0, weil `parts/table.go` sonst über 800 Zeilen käme.
- `app/frontend/src/lib/mediafiles/fork-types.ts`: Fork-Felder an Upstream-Typen (`release_numbers`, `tags`, `decide_why`), per `declare module`.

## Von Hand

```
git remote add upstream https://github.com/HolyArrs/HolyArrs.git
git fetch upstream
git checkout -b upstream-sync main && git merge upstream/main
sh .github/scripts/renumber-fork-migrations.sh upstream/main
go test ./app/backend/tools/structurecheck -update
```

Als Patch: `git format-patch upstream/main..main` und auf einem frischen Stand `git am *.patch`.
