# Slay the Spire — a terminal reimplementation in Go

A playable reimplementation of Slay the Spire as a Go TUI. The climb is whole:
Neow's blessing, four acts, the map and every room type, the combat engine, and
the Ironclad from the first Strike to the Corrupt Heart.

## Play it

Download the archive for your platform from the
[latest release](https://github.com/qtbytes/slay_the_spire/releases/latest).
Inside is one file: the game. There is nothing to install, and no runtime to
have first — the card catalog is compiled into the binary.

| Platform | File |
| --- | --- |
| Windows (Intel/AMD, Arm) | `slay_the_spire_<version>_windows_amd64.zip`, `…_windows_arm64.zip` |
| macOS (Apple silicon, Intel) | `slay_the_spire_<version>_darwin_arm64.tar.gz`, `…_darwin_amd64.tar.gz` |
| Linux (Intel/AMD, Arm) | `slay_the_spire_<version>_linux_amd64.tar.gz`, `…_linux_arm64.tar.gz` |

**Windows** — unzip, then run `slay_the_spire.exe` from Windows Terminal or
PowerShell. (Double-clicking works, but the window closes when the run ends.)

**macOS** — the binary is unsigned, so Gatekeeper quarantines anything
downloaded from a browser. Strip the quarantine flag once, then play:

```bash
tar xzf slay_the_spire_*_darwin_arm64.tar.gz
cd slay_the_spire_*_darwin_arm64
xattr -d com.apple.quarantine slay_the_spire
./slay_the_spire
```

**Linux** — `tar xzf slay_the_spire_*_linux_amd64.tar.gz`, then `./slay_the_spire`.

The run's autosave is written to a `saves/` folder beside wherever you *ran* the
game from, so start it from the same place each time to resume a climb.

Verify a download against `checksums.txt` from the same release if you like:
`sha256sum -c checksums.txt` (`shasum -a 256 -c` on macOS).

## Build it

With a Go toolchain (see `go.mod` for the version):

```bash
go install github.com/qtbytes/slay_the_spire@latest   # into $GOPATH/bin
```

or from a clone:

```bash
go run .          # play — asks for a seed, Enter rolls one and prints it
go test ./...     # the suite
gofmt -l . && go vet ./... && go build ./... && go test ./...   # what runs before a commit
```

Releases are cut by pushing a version tag — `git tag v1.0.0 && git push origin
v1.0.0`. `.github/workflows/release.yml` runs the pre-commit cadence, cross-
compiles the six targets above from one runner, and publishes the archives with
their checksums.

Numbers come from `data/Slay the Spire Reference.xlsx`, extracted into
`internal/cards/data/*.json` by `data/extract.py`; the notes in `data/*.md`
(acts, events, relics, global statistics) are the reference for everything else.
`CLAUDE.md` describes the architecture, `todo.md` holds working notes and
findings not yet acted on.

## Roadmap at a glance

| Area | Status |
| --- | --- |
| The climb — Acts 1–4, map generation, rooms, keys, the Heart | **done** |
| Combat engine — cards, powers, relics, potions, enemy AI | **done** |
| The Ironclad | **done** — 75 / 75 cards |
| Shared content — relics, potions, events, enemies, shops, rest sites | **done** |
| Run shell — save/load, quick restart, colour, overlays | **done** |
| The Silent / The Defect / The Watcher | **card data only** — no effects |
| Their relics (29) and potions (9) | **waiting on the classes** |
| Class mechanics — orbs, stances, poison, Retain | **waiting on the classes** |
| Ascension levels, daily climbs | **not started** (out of scope today) |

The structure is finished: adding a class is filling in tables and writing one
card-effect file, not touching the room loop, the combat loop or the map.

## Done

### The climb

- **Acts 1–4** off one generator (`actmap.GenerateAct`) and one room loop
  (`runRun`). What differs per act — boss pool, encounter pools, event pool,
  upgraded-reward chance — is table lookup on `g.act`.
- **15 floors an act**, the node graph, path rules, and the map view with
  visited/next markers and the act's boss shown from the start.
- Every room type: Monster, Elite, Rest Site, Shop, Treasure, ? (event), Boss,
  plus the boss chest and the act's one burning elite.
- **The Ending (Act 4)**: the fixed Rest / Shop / Elite and the Corrupt Heart,
  behind the spire gate — the Ruby, Emerald and Sapphire keys, each taken at the
  price the game asks (a rest, a chest's relic, a burning elite).
- **Neow's blessing** at floor 0, and the run summary either side of it.

### Combat

- `core.Combatant` shared by player and enemy: HP, Block, stat modifiers,
  damage math, attack sequences, buff application.
- **54 powers and statuses** as self-contained `Power` structs — every Ironclad
  power, every duration debuff with the game's asymmetric tick, and the enemy
  side (Mode Shift, Sharp Hide, Flying, Malleable, Curiosity, Life Link, Time
  Warp, Invincible, Beat of Death…).
- **48 encounter definitions** across the acts (38 normal, 10 elite), **76 enemy
  constructors**, and **10 bosses** — three per act plus the Heart — with intent
  preview, split, death and on-hit hooks.
- **51 events**: 14 shared shrines plus each act's own pool.

### The Ironclad

- **75 / 75 cards** implemented, upgrades included.
- **39 / 51 colorless cards** — the 12 left are the "Special" ones other classes'
  cards conjure (see below).
- All 14 curses and 5 statuses, with their real behaviour (Burn's damage,
  Necronomicurse's return, Pain, Regret, Writhe…).

### Relics, potions, economy

- **149 of the game's 178 relics**: all 138 shared and all 11 Ironclad ones —
  59 registered `RelicBehavior`s plus the passive ones read at their decision
  point (shop pricing, reward shaping, pile views).
- **33 potions**: the 30 shared, plus the Ironclad's Blood Potion, Elixir and
  Heart of Iron.
- Shop (cards, relics, potions, card removal and its rising price), rest sites
  (rest, smith, Girya's lift, Peace Pipe's toke, Shovel's dig, the Ruby recall),
  card and gold rewards, the potion drop ramp, bottles.

### The shell

- Save and resume mid-run, per-room checkpoints, and quick restart ('r') at
  every prompt.
- Overlays for the map, deck, draw / discard / exhaust piles and relics, from
  any prompt.
- Colour added last and never as the only channel — every painted string has a
  plain twin the layout is measured on.
- ~1,045 tests, most of them driving the whole game through `newTestGame`.

## Waiting for implementation

Everything below is the same shape of work: the other three characters and what
belongs to them.

### The three classes — 219 card effects

`internal/cards/data/{Silent,Defect,Watcher} Cards.json` already hold all 75
cards each; only Strike and Defend resolve today, through the shared basics. Each
class needs its own `internal/core/card_<class>.go` registering the other 73,
then `Implemented: true` in `allCharacters()` (`internal/game/run.go`) — the same
path the Ironclad took.

- **The Silent** — 73 cards, plus Shivs and the poison mechanic.
- **The Defect** — 73 cards, plus orbs: Channel, Evoke, orb slots, Lightning /
  Frost / Dark / Plasma. `Combatant.Focus` exists as a stat; nothing channels
  yet.
- **The Watcher** — 73 cards, plus stances (Calm, Wrath, Divinity), Mantra, and
  scry.

### Engine pieces those classes need

- **Retain** — no card keeps itself in hand today; the Watcher's Special
  colorless cards are built on it.
- **Poison** — as a `Power`, the way every other status already is.
- **Orbs and stances** — the two genuinely new subsystems; Plated Armor already
  exists (enemies use it) and can be reused as-is.

### 12 colorless cards

All "Special" rarity, all created by cards that do not exist yet: Shiv, Smite,
Miracle, Insight, Safety, Through Violence, Beta, Omega, Expunger, Become
Almighty, Live Forever, Fame and Fortune. They arrive with whatever conjures
them.

### 29 class relics

| Class | Missing | Notes |
| --- | --- | --- |
| The Silent | 11 | Ring of the Snake, Snecko Skull, Ninja Scroll, Paper Krane, The Specimen, Tingsha, Tough Bandages, Twisted Funnel, Hovering Kite, Ring of the Serpent, Wrist Blade |
| The Defect | 9 | Cracked Core, Data Disk, Gold-Plated Cables, Symbiotic Virus, Emotion Chip, Runic Capacitor, Frozen Core, Inserter, Nuclear Battery |
| The Watcher | 9 | Pure Water, Damaru, Duality, Teardrop Locket, Cloak Clasp, Golden Eye, Melange, Holy Water, Violet Lotus |

The three starter relics exist as data on their character definitions so the
select screen can name them, but they do nothing yet.

### 9 class potions

- **The Silent** — Poison Potion, Cunning Potion, Ghost in a Jar.
- **The Defect** — Focus Potion, Potion of Capacity, Essence of Darkness.
- **The Watcher** — Bottled Miracle, Stance Potion, Ambrosia.

`core.PotionsForClass` already filters the pool by the character holding it, so
these are additions to `BasicPotionPool` and their effects — nothing structural.

### Beyond that

Ascension levels, daily climbs and custom runs are not implemented and are not
part of the current scope. Enemy numbers throughout are Ascension 0.

## Reference

- [Slay the Spire reference spreadsheet](https://docs.google.com/spreadsheets/d/1ZsxNXebbELpcCi8N7FVOTNGdX_K9-BRC_LMgx4TORo4/edit?gid=1913130206#gid=1913130206)
- [Map Generation in Slay the Spire](https://steamcommunity.com/sharedfiles/filedetails/?id=2830078257)
