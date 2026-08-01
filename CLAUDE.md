# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

A terminal (TUI) reimplementation of Slay the Spire in Go. Current scope: **Acts 1–4** and the **Ironclad** class. The other three classes (Silent, Defect, Watcher) have card *data* but no card *effects* yet.

Acts share one generator and one room loop: `actmap.GenerateAct(rng, act)` builds the map, `runRun` walks act after act up to `actmap.FinalAct`, and what differs per act (boss pool, encounter pools, event pool, upgraded-reward chance) is selected from `g.act`. Act 3 was added by filling in those tables, not by adding a loop.

Act 4, the Ending, is the one act that is not generated: `GenerateAct` hands act 4 to `generateEnding`, which returns the same three rooms every run — Rest, Shop, Elite — and the Corrupt Heart beyond them. It is the only act shorter than `ActFloors`, which is why floor arithmetic asks `actmap.FloorsIn(act)` rather than assuming 15, and the only one with no ? rooms and so no event pool. It is entered through a door rather than walked into: beating Act 3's boss leads to floor 51, where `runSpireGate` (`internal/game/keys.go`) asks for the Ruby, Emerald and Sapphire keys — all three open the Ending, anything less ends the run at the "Victory?" screen. The keys are run state (`Game.keys`, saved with the run), not relics: Ruby is recalled at any rest site in place of resting, Sapphire is taken from a treasure chest in place of its relic, and Emerald comes off the act's one burning elite, which `GenerateAct` marks (`MapNode.Burning`, shown as `K` on the map) and `presentCombatRewards` pays out. Act 3's boss and the Heart are also the two that pay nothing (`actmap.BossEndsTheClimb`): no rewards, no boss chest.

## Commands

```bash
go build ./...            # build everything
go run .                  # play (interactive; asks for a seed, Enter rolls one, then prints it)
go test ./...             # run all tests
go test ./internal/core/  # test one package
go test ./internal/game/ -run TestName   # run a single test (the game package holds most tests)
go test ./internal/game/ -run 'Debuff'   # run tests matching a regex
gofmt -l .                # list unformatted files (must be empty)
gofmt -w .                # format
go vet ./...              # vet
```

Standard verification cadence before committing: `gofmt -l . && go vet ./... && go build ./... && go test ./...`.

Note: most `*_test.go` files live in the **`internal/game`** package (they exercise the full game via `newTestGame`), even for logic that lives in `core`. They are named after their subject — `relics_combat_test.go`, `event_city_test.go`, `rewards_test.go` — and the scaffolding they share (`newTestGame`, `captureStdout`, `mustIroncladCard`, `newDummyEnemy`) is in `testhelpers_test.go`.

## Architecture

The repo root holds only `main.go`, a thin entry point that calls `game.Run()`. Everything else lives under `internal/`, with a strict dependency direction: `core` ← `enemies`/`cards`/`actmap` ← `game`. `core` is the engine and never imports the driver.

- **`internal/core/`** — the rules engine: combatants, cards, powers, relics, potions, RNG. No game loop, no I/O beyond `fmt.Print`.
- **`internal/enemies/`** — enemy definitions, three files per act: `exordium.go` / `exordium_elites.go` / `bosses_exordium.go`, and the same for `city` and `beyond`. The Ending has no normal fights, so it has only `ending_elites.go` and `bosses_ending.go`. An enemy that climbs into a later act's pools (the Cultist, the Looter, a lone Sentry) stays in the act it debuts in. Imports `core`.
- **`internal/cards/`** — the card catalog: the embedded `data/*.json` files and the loader that parses them into a `cards.Catalog`.
- **`internal/actmap/`** — act map generation: room types, the node graph, the boss pools, and the ? room `EventRampState`. Pure generation and rendering; it knows nothing about `Game`.
- **`internal/game/`** — the `Game` driver: combat loop, events, shop, rewards, save/load, input. Owns all interactive I/O.

`game` is one package by necessity, not by accident: nearly all of its logic is methods on `*Game`, and Go does not allow a type's methods to be spread across packages. Splitting it further means changing what `Game` is, so prefer adding a new file within the package. `cards` and `actmap` could be lifted out precisely because neither touches `Game`.

Within `game`, one file is one subject; a new subject earns a file, a handful of tests does not. The events are filed the way the enemies are: `event.go` holds the framework, the actions more than one event needs, and the four act pools; `event_exordium.go` / `event_city.go` / `event_beyond.go` hold each act's own events, including any action only that event uses; `event_shrines.go` holds the shrines every act draws from. Tests carry the same names as what they cover — `exordium_test.go`, `event_city_test.go`, `relics_combat_test.go`, `ui_test.go` — so where a test belongs is not a judgement call.

### core ↔ driver decoupling: the `GameState` interface

`core` card effects must reach driver operations (draw a card, choose a target, add to a pile) without importing `main`. This is bridged by the **`GameState` interface** (`internal/core/card_shared.go`), a composite of small role interfaces (`CardSelectionState`, `PileMutationState`, `CombatState`, …). `*Game` satisfies it. A `CardEffect` is `func(g GameState, r *Role, target *Combatant, card *Card)`.

The same pattern recurs: `*Game` also satisfies `core.PowerContext` (what power hooks may call) and `core.RelicContext` (what relic behaviors may call). When a power/relic hook needs a new driver capability, add a method to that context interface and implement it on `*Game`.

### Combatant / Role / Enemy

`core.Combatant` (`internal/core/combatant.go`) is the shared combat surface: HP, Block, stat modifiers, energy, the power system, and all combat math (`DealDamage`, `CalcDamage`, `ApplyBuff`, `GainBlock`, attack sequences). Both `core.Role` (the player — `Combatant` + deck/piles/relics/energy economy) and `enemies.Enemy` (`Combatant` + AI) embed it.

Consequences to remember:
- Attack/target-facing methods take `*Combatant`, so either side can be source or target. Pass `&x.Combatant` when you have a `*Role` or `*Enemy`.
- Enemy **actions** receive the player as `*core.Role` (their effects touch player piles: Slimed/Burn/Daze, gold theft). Player card effects take the enemy as `*core.Combatant`.

### Power / status system — the extensibility spine

Every stackable status (Weak, Vulnerable, Frail, Entangle, Ritual, Artifact, and all Ironclad powers like Demon Form / Metallicize / Combust) is a **`Power`** (`internal/core/power.go`), not a `Role` field. A `Power` is a struct embedding `BasePower` (no-op hook defaults) that overrides only the hooks it uses (`OnStartOfTurn`, `OnCardPlayed`, `OnAttacked`, …). `newPower` maps a `PowerID` to its struct.

- Add a status = one `Power` struct + a `newPower` case. No `Role` field, no `ApplyBuff` case, no combat-loop edit.
- Hooks are **broadcasts**: every power on a combatant sees each event (`TriggerAttacked`, `TriggerCardPlayed`, etc.).
- Duration debuffs (Weak/Vulnerable/Frail/Entangle) use an **asymmetric tick** that must be preserved: the player decrements at *start* of turn with "arming" (a debuff is not spent the turn it lands — `TickDebuffDurationsPlayer`), enemies decrement *plainly* at *end* of their turn (`TickDebuffDurationsEnemy`). Collapsing this changes game balance.
- `ApplyBuff` routes named buffs to the power system; `statusLinePowerIDs` controls which render inline in `Combatant.String()` vs. the separate powers list.

### Relic behavior system

Reactive relic logic lives in **`RelicBehavior`** (`internal/core/relic_behavior.go`), self-registered by name via `RegisterRelicBehavior` in `init()`, dispatched by `g.fireRelicHook(...)` at lifecycle points (`OnCombatStart`, `OnPlayerTurnStart/End`, `OnCardPlayed`, `OnEnemyKilled`, `OnCombatEnd`). The plain `Relic{Name, Desc}` struct stays pure data.

Not every relic is a behavior: passive queries read at a decision point (shop pricing, reward shaping, enemy-HP scaling, pile view) and a few order-coupled/flow-entangled relics stay as inline `HasRelic("...")` checks. The doc comment at the top of `relic_behavior.go` lists these deliberate exceptions — read it before deciding where a new relic goes.

### Card effects: name→effect registry

Card effects are a single **`map[string]CardEffect` registry** (`internal/core/card_shared.go`), populated from `init()` in each source file via `RegisterCardEffects(map[...])` — Ironclad (`card_ironclad.go`), Colorless (`card_colorless.go`), the universal Strike/Defend basics (`card_basic.go`), and no-op statuses/curses (`registerNoOpCards`). `RegisterCardEffects` panics on a duplicate name. Effects are built from helpers like `MakeAttackEffect` / `MakeBlockEffect` / `upgradedValue`; `ResolveCardEffect` falls back to a no-op for unregistered names.

Card **data** (name, cost, description, rarity) is separate: embedded JSON in `internal/cards/data/*.json`, loaded by `internal/cards/loader.go` into a `cards.Catalog`. A card = catalog data + a registry effect, joined in `core.NewCard`.

### Characters (classes)

`Character` (`internal/game/run.go`) is a **declarative class definition** (stats, starter relic, catalog pool selector, starting deck), listed in `allCharacters()`. Ironclad is `Implemented: true`; the others are `false` (their cards resolve to no-ops) so role selection shows them as "coming soon" and falls back to Ironclad. Completing a class = write its card-effect resolver file, fill in effects, flip `Implemented`.

### Enemy AI

An `Enemy` (`internal/enemies/enemy.go`) is a `Combatant` + a list of `EnemyAction`s + a `selectNext` function (fixed sequences or weighted-random patterns). `TakeTurn` runs the current action and advances; `Intent` previews the next action's damage (via `Combatant.CalcDamage`). Death/split/on-hit behavior is wired through fields (`OnDeath`, `OnSplit`, `OnLoseHP`, `PostTurn`).

## Conventions

- **The recurring design invariant:** adding content (a status, a relic, a card, a class, an enemy) should be a new self-contained unit — a new struct + one registry/constructor entry — not an edit to the combat loop or a shared switch. Follow this when extending; it is the whole point of the current structure.
- Refactors are expected to be **behavior-preserving and test-verified** at each step; the suite is the regression guard.
- **Colour is added last** (`internal/core/color.go`). `core.Paint` is a no-op until `Run()` turns colour on for a real terminal, so tests and piped output stay plain and no assertion has to know it exists. Two rules when adding any: never make colour the only channel (the map's letters stay letters, a rarity is still named), and never hand a painted string to `%-*s` — a column is measured on the plain text and laid out with `core.PadTo(painted, plain, width)`. The plain form stays the canonical one for that reason: `MapNode.Icon` / `paintedIcon`, `cardOfferName` / `paintedOfferName`, `shopCardLabel` / `shopCardLabelPainted`. The tests for this compare a painted render, escapes stripped, against the plain one — they must be identical.
- `internal/cards/data/*.json` is extracted from `data/Slay the Spire Reference.xlsx` by `data/extract.py` (run from the repo root); treat the spreadsheet/JSON as the source of truth for card/enemy/relic numbers. The rest of `data/` is reference notes.
- `fixme.md` and `todo.md` are working notes and audit findings; some entries are already resolved — verify against the current code before acting on them.
