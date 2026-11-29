# Cycling Race Simulator

A cycling race simulator in Go producing realistic men's WorldTour/ProSeries racing, played as a "race director" game (Wails desktop app) with a season mode. A physics model (power, drag, gravity, drafting, anaerobic reserve) with rider intent and team tactics on top.

This file describes the model **as it is now** and how to work on it. The full development log (every change, its measured effect, and the many variants tried and rejected) is in **`docs/model-history.md`**: read the relevant part before retrying an idea, and append dated entries there for new work.

## Working rules (from the user)
- **Physics or rider intent, never hardcoded gradient/distance/ability thresholds.** Deliberate special logic is fine when it's explicit; no test-chasing tweaks. One change at a time.
- **Judge on race character, not on recreating one edition.** A real race is one draw. Use calibration (do the sim's chances come true as often as it says) and each race's ~10-edition history (finish types, margins, GC gaps). Gap-error sums and real-winner rates are diagnostics only. A rider overperforming once is expected; the fit must not turn it into a rating.
- **2026 is the validation season** (`validate --sets 2 --season 2026`); 2024/2023 references are kept but not used for decisions. `validate --quick` (~10 min, noisy) for iterating.
- **Keep correct bug fixes**, even if they regress something; fix what was tuned around the bug.
- **Show the numbers** (per-rider tables) before committing model changes or new fitting rules. A routine refit after an approved model change is applied first and its table shown after (stop and ask first if any rider moves more than ~3 points or a favourite's correction changes sign). Back up the DB before `apply-ratings` (`sqlite3 ~/.config/CyclingSim/cycling_sim.db ".backup 'data/local/backups/<name>.db'"`; plain `cp` misses the WAL). Ask before `clear` + `seed` on the real DB.
- **Data sources:** no automated fetching from FirstCycling or ProCyclingStats: PCS blocks bots with Cloudflare (the `procyclingstats` package needs `cloudscraper` to get past it, Nov 2026), and we don't get around a site's bot protection. Pages the user saves in a browser can be read (`import-results`), kept in `data/local/` and never committed. Wikipedia is fine. PCM/WorldDB mod data is the mod authors': read it from the local install, never commit it or bulk-derived data (`data/local/` is gitignored). WorldDB values are one developer's attempt at realism: use them for facts (age, height, weight) and rank order only, never copy their numbers.
- Never call an LLM inside the race loop. Don't push without asking.
- Slow test runs are a concern: prefer exact speed-ups; avoid approximate caches that could shift results.

## Build & Test
```bash
export PATH=$HOME/go_install/go/bin:$HOME/go/bin:$PATH
go build -o bin/cycling-sim ./cmd/cycling-sim/   # CLI (bin/ is gitignored)
go test ./...                      # all tests (desktop app: go test -tags webkit2_41 ./...)
cd gui && npx tsc --noEmit         # frontend typecheck
wails generate module -tags webkit2_41   # after adding Go methods the GUI calls
scripts/install-windows.sh               # build the Windows .exe and install it to C:\Users\<you>\CyclingSim (+ data\); copies the WSL DB to %AppData%\CyclingSim only if none is there
```
The user plays the native Windows build (the WSL GUI is slow). Its save is %AppData%\CyclingSim\cycling_sim.db, separate from the WSL DB (~/.config/CyclingSim) that the CLI, fits and validation use: ratings changes made in WSL (apply-ratings, seed, import-stages) reach the Windows save only by running them against it (`CYCLING_SIM_DB=/mnt/c/Users/<you>/AppData/Roaming/CyclingSim/cycling_sim.db`, game closed, after a backup).
Go 1.24+, `modernc.org/sqlite` (pure Go). DB path: `CYCLING_SIM_DB`, default the app-data folder (`database.DefaultPath`: `~/.config/CyclingSim/cycling_sim.db` here, `%AppData%\CyclingSim` on Windows; WAL, auto-migrating schema). The `run-cycling-sim` skill drives the GUI headless. Profiling: `data/local/zz_prof_test.go.txt` (BenchmarkZZRaces); trace harnesses `data/local/zz_*_test.go.txt` (copy into `internal/simulation/` to run; `traceChase`/`traceEffort` hooks are nil in normal runs).

## Project structure
- `main.go` (+ `wails.json`) — the desktop app's entry point; `internal/app/` — the backend Wails binds (`app.go`, `interactive_*.go`, `season_api.go`, `rider_profile_api.go`); `gui/` React/Vite frontend, which reaches the backend only through `gui/src/api.ts` (calls, types as `app.X`, events)
- `cmd/cycling-sim/` — CLI; `cmd/dbcheck/` — DB inspection
- `internal/service/` — race loading, start lists, running and saving (shared by CLI and GUI; use it, don't duplicate)
- `internal/seed/` — riders and rating layers, WorldDB merge, courses, races, stage races (incl. real-route and 2026 editions, stand-ins)
- `internal/selection/` — start-list selection; `internal/calibrate/` — `fit-ratings`
- `internal/stagefile/` — PCM stage files (`.cds`) → segments; `internal/pcmdb/` — PCM database reader
- `internal/season/` — season mode; `internal/director/` — decision moments
- `internal/model/` — domain structs; `internal/database/` — SQLite CRUD
- `internal/simulation/` — the engine: `physics.go` (speed solver, forces, drafting), `power_ceiling.go`, `power_curve.go`, `fatigue.go` (W', durability, stage fatigue), `fuel.go`, `form.go`, `wind.go`, `altitude.go`, `peloton_follow.go` (groups, pace lines, draft), `peloton_groups.go` (effort, teams, attacks/moves), `peloton_segment.go` (steps), `tactics*.go`, `escape.go` (attacks, commitment, finishes), `chase.go` (race control), `engine.go`/`runner.go`, validation files (`validation_2026.go`, `calibration.go`, `validation_shape.go`, …)

## CLI
```bash
bin/cycling-sim seed | riders | courses | races
bin/cycling-sim run <race-id> [--incidents] [--seed N]
bin/cycling-sim run-stage-race <sr-id> [--seed N]
bin/cycling-sim validate --sets 2 --season 2026 [--holdout]   # the check for decisions (~30 min; --holdout adds the never-fitted 2024/2023 references, ~2x)
bin/cycling-sim validate --quick                  # one seed set, a third of the runs (~10 min)
bin/cycling-sim validate [-v] | --sets N [--cross-season]   # older 2024/2023 references
bin/cycling-sim fit-ratings --season=2026 [file]  # fit thresholds to every 2026 reference
bin/cycling-sim crossval                          # calibration out of sample: fit on half the 2026 references, judge the other half (~1.5 h)
bin/cycling-sim apply-ratings                     # re-apply rating layers to the DB in place (keeps results)
bin/cycling-sim import-stages <mod>/Stages        # real route profiles from the local WorldDB mod
bin/cycling-sim import-riders <mod dir>           # WorldDB riders → data/local/riders_worlddb.csv
bin/cycling-sim season ... | results <race-id> | gc <sr-id> <stage>
```

## How the model works

### Physics
- **Speed:** solve 0.5·ρ·CdA·(v+w)|v+w|·v + (gravity + rolling)·v = P for v (bracketed Newton, `solveSpeed`; unique positive root). Headwind w from segment headings and race wind (roads meander ±60°); altitude from integrated gradients, air density by standard atmosphere, aerobic power by Bassett 1999 (~92% at 2000 m).
- **Drafting:** CdA × `DraftFactor(position)`: 0.65 on one wheel → 0.25 deep in a packed bunch. A fast bunch keeps its depth of shelter (riders deep in it are not capped at the 5th wheel). Single file only on gravel (no shelter beyond the 5th wheel, 70% of the draft kept) and in crosswind echelons (riders beyond a 10-rider echelon lose shelter in the gutter when the front rides hard). Cobbles keep 40% of the draft. Pace lines rotate up to `maxRotation` riders.
- **Rough roads:** cobbles Crr by sector stars (0.008–0.020), gravel ~0.007–0.011, each × the rider's rough-road factor (`roughResistanceFactor`): −1%/point of Handling around 70 and (mass/72 kg)^−0.5 for vibration (half on gravel). Handling never changes power.
- **Descents:** a speed cap from Descending and technical roads.

### Riders
- **Threshold (FTP)** in watts; W/kg is the main lever. Ability modifiers (±0.2%/point around 70): Climbing (blended in by the climb factor), TT, Sprint (sprint power).
- **Anaerobic reserve W'**: body mass × 300 J/kg × (1 + 0.03·(Punch − 75)) (~14–28 kJ across the field, biggest for punchy and fast riders). Reconstitution (Skiba) faster with Repeatability. Fades with the day's work like threshold.
- **Short-effort ceiling:** above threshold a rider rides threshold + W' spread over the effort, never above maximal aerobic power + the fading part of his sprint: MAP + (sprint − MAP)·e^(−(t−5 s)/40 s), MAP = threshold × (1.17 + 0.007·(Punch − 75)) (~1.11 to 1.31). All bursts go through `maxPowerFor`.
- **Durability:** threshold and W' fade ~2.5%/1000 kJ of work (Endurance-scaled, cap 15%). **Fuel:** a carbohydrate store burned by intensity, threshold falling below 30% of it (70% at empty). **Surges:** riders deep in a bunch pay to regain speed lost to braking (accordion).
- **Form:** daily form ±~1% plus off days (1 in 15 for Consistency 75, 3–8% down); a race form drawn once per stage race; seasonal form (peaks by rider type) for real editions and the season mode. **Stage fatigue:** cumulative, FTP × (1 − 0.004·fatigue), floor 85%, reduced by Recovery.
- **Ratings pipeline** (`seed.BuildRiders`): `riders.csv` → `rider_llm.csv` → `rider_derived.csv` → `rider_overrides.csv` → thresholds scaled with mass^0.75 → WorldDB (real ages/heights; Endurance, Recovery, Handling, Descending, Tactical, Punch, Repeatability re-dealt in WorldDB's rank order, our values; Punch ranked by hill + acceleration − mountain on a normal spread, sd 6; threshold W/kg, sprint watts and CdA re-dealt by rank, CdA from the body by Heil frontal area ±4% by TT rank) → `rider_fitted.csv` last (FTP_scale corrections).
- **Fitting** (`fit-ratings --season=2026`): every 2026 reference (10 GC, 11 one-day), races on stand-in routes at half weight; ridge prior (the base counts as one race), bound ±10% shrinking with evidence (one race ±5%), per-pass rate limit; each rider is averaged from the pass he reached his level (his correction first turns back), and the fit stops once every rider's average is known to ±0.35% (`Precision`); warm-started from the installed fit, ~7 passes, ~25 min. Printed with each rider's spread.

### Groups and steps
- Segments are simulated in ≤2 km steps; one-day races after the early phase use 250 m steps with a 3 s contact range (10 s otherwise): riders within contact are one road group.
- A group's pace comes from a rotating pace line of workers (chasing, attacking, driving); a big group with nobody working holds a tempo set by its middle riders until the finale. Followers hold the pace with their draft and W', or are dropped. Cooperative chases pool W' (N workers sharing k slots spend it N/k faster). An attacker sets his group's pace at his burst; when a favourite attacks (or anyone in the final 20 km) the group answers at that pace.

### One-day races
- **Phases:** early (calm: nobody drives, a non-threatening break goes and the bunch eases), then the race opens where the remaining hard sections are half the course's hard riding (`openingKm`, never later than 60 km); final 20 km.
- **Leaders and favourites:** a team's leader is its rider fastest over the course's hard sections (`decisiveTime`); favourites are the 5 fastest over the course at threshold.
- **The finish** is judged on the finish: `finishTime`, each rider's time over the last km with the power he has left (the sprint decides flat finishes, W/kg uphill ones).
- **Attacks** (`attackPays`): only a leader who'd lose the finish to a rival leader in his group attacks (the best finisher waits); the strongest rival must be unable to hold the attack, ridden over the rest of the climb or sector (`attackKm`), and the solo time to the line must beat the chase, projected with its helpers pooled (`pooledTimeToLine`). On a climb attacks come as late as they still drop as many rivals. Leaders who'd lose the finish also attack on hard sections when they have as much W' left as their rivals and the attack drops one of them (`sprintLoserAttacks`) and press (`pressPays`); a favourite's team wears the field down (`wearDown`) against a better finisher it outrides. In a safe front selection (`frontSafe`) favourites don't press and an attack only has to beat the strongest rival; no attack a faster finisher can follow.
- **Driving:** a favourite's team sets the pace its leader can hold in the draft at the phase intensity (90% mid-race), but each domestique on the front is capped by what he can hold to the end of his job (the finale mid-race, the lead-out in the finale).
- **Commitment and chases:** a leader ahead commits while his group holds off a threatening rival (`escapeHolds`); behind, teams chase for their leaders (planned chase: a favourite's team wants the race; sprint teams chase a finish their sprinter can contest). A group behind a front no pace line can catch (`winGone`) races for places (riders who'd win its sprint sit on, grudging two-rider turns) — never against the main bunch (a group behind a bigger group rejoins it), the front projected as disorganised when it holds rival leaders of 2+ teams, the chase with its helpers pooled. Riders dropped behind the main field chase to rejoin it.

### Stage races (race control, `chase.go`)
- Teams chase a break only if it threatens what they ride for: the race leader's team defends the jersey at any cost; teams defending places 2–10 only when a steady tempo (`stageHuntMax` 85%) keeps the break within their allowance; a favourite's team hunts the stage when it decided to that morning (50% on ordinary stages, 100% at prestige 1, halved per stage won, lower with a big lead) and a tempo catches the break; a sprint team chases at any cost only if its sprinter survives the favourites racing the last 20 km (`sprinterSurvivesFinale`), otherwise like a hunter.
- With nobody chasing, the bunch rides easy (70%); a break with a group behind rides at its sustainable pace. GC contenders (leaders or GC top 20 within reach) are followed when they attack; a contender with a rival up the road limits his losses. Each team's GC leader is its best climber by W/kg; strong domestiques may be freed as co-leaders by a team plan drawn per race. Free riders may want the break (`setBreakIntent`). Time bonuses 10/6/4 s. Time cuts by climbing density.

### Validation (2026)
- References: `data/reference_2026.csv` (one-day top 10s, GC top 10s with gaps) and `data/startlists_2026.csv` (real fields), both from Wikipedia. Routes: real 2026 stage files for the Giro, Tirreno, Romandie, Strade, E3, Gent-Wevelgem, Flanders, Roubaix and Flèche; stand-ins (newest real route the mod has) for Paris-Nice (2025), the Basque Country and the Dauphiné (2023) and the Tour (the real 2023 route); generic courses for Suisse (2026 was 5 stages) and the Vuelta (no file in any year). Check for newer WorldDB updates (only spring 2026 routes exist so far).
- The check reports per race: gap errors (diagnostic), finish types and margins against **history** (`data/history_results.csv`, ~10 editions per race; ← flags values outside the range), GC spread, **calibration** (every starter's top-10 and win chances against what happened, by band; Brier; winners' log score) and **race shape** per race kind (how stages were won: sprint / breakaway / selection / TT; Giro, Tirreno, Romandie 2026 and the Tour 2023), with crashes, punctures and mechanicals on. Solo shares carry 95% ranges (Wilson: history over ~10 editions is wide, e.g. 4 of 10 → 17-69%); ← flags only non-overlapping ranges. Judge on totals and calibration first; per-race numbers are diagnostics. `--holdout` prints calibration on references the fit never sees: if 2026 improves while they get worse, that's overfitting. Those are 2024/2023 races with 2026 ratings, so rider changes between seasons are in their error: a warning light only. The honest out-of-sample calibration is `crossval` (two folds within 2026, ratings fitted cold on one half, judged on the other).

### Season mode
`internal/season` (CLI `cycling-sim season ...`, GUI `/season`, `internal/app/season_api.go`): a save game with its own copy of every rider (contract, salary, morale, racing load, potential, next-year signing), the seeded calendar in the season's year (stage races on their newest real-route edition, under the race's name; stand-alone TTs left out; the 2026 WorldTour calendar from January to October, 35 events: `internal/seed/worldtour2026.go` adds the races only the season uses, on the mod's newest routes; GP de Montréal is missing, the mod has no file), results with simplified UCI points and planned starts. Yearly programmes by prestige × fit (`Prestige`: lesser WorldTour races rank below the spring classics and the big week-long races; `planYear`: targets, ≤2 Grand Tours, load and race-day budgets, ≤2 leaders per team per event); racing applies load and morale factors and seasonal form. Rider value (`Values`: half physics — hard-section time, TT time, sprint — half ratings) sets salaries and asks. Board objectives and confidence move budgets (`NextBudget`; the Finances tab shows this year, next year's commitments and the projected budget). The player plans each rider's races and up to four form targets (`programme.go`: `RiderPlan`/`SetRiderPlan`; peaks stored as days of the year in `Rider.PeakDays`, used by `simulation.SeasonForm` instead of the specialty's). Transfers: AI teams renew the riders they want at the start of each year (`renewAITeams`, `EnsureRenewals` for older saves); other teams' riders can agree to join only from 1 August (`TransferOpens`) and ask 15% more to leave plus 3% per place of team strength they'd drop (`AskingSalaryTo`). Contracts, free agents, retirements, ageing and neo-pros at the year's end. Races never touch `race_results`.

### Desktop app
- **Look ("broadcast", Nov 2026):** tokens in `gui/src/styles/index.css` — near-black page, raised panels (hairline border, soft shadow), Archivo in sentence case with JetBrains Mono for numbers, one yellow accent (`--color-primary`, dark ink on it) for the player's things, the race front and the main action; team colours only as thin bars beside names; no emoji in the UI. Mockups of every screen: the "TV broadcast redesign" canvas (local copy in `data/local/design/`).
- Live race screen (`RaceDashboard`, `RaceTopBar`, `RoadView`, `TeamDock`); all live-race state in `gui/src/sim/useTeamControl.ts`, shared panels in `gui/src/components/race/`. `ProfileView` measures itself and draws at its real pixel size (gradient bands, named climbs, elevation scale).
- Team orders (`TeamOrderProvider`: chase, break, pace, protect, lead-out, stage ambition) and the player's rider commands reach the engine; a rider's own command always wins. Per rider, the player also sets how deep he digs to hold his group (any cost / keep a 30% reserve / own pace) and his pace when he works (tempo / threshold / all out) (`Dig`, `WorkPace`, `RiderStyleProvider`); each rider row shows his effort zone and what's draining his reserve (`effort_why.go`). The lead-out (sprint train) runs in the last 8 km in the group its sprinter is in (the player's chosen rider, or the team's fastest finisher in that group); teammates elsewhere race for themselves. AI teams, the CLI and validation are unaffected.
- Race director (`internal/director`): decision moments read from `simulation.RaceView` (rival favourite attacks, a card dropped, decisive climbs and cobbled sectors ahead, the finale, breaks); a race plan before one-day races and each road stage (leader, break, where to drive, where to attack). The team panel shows every order and command with who set it and why (`internal/app/interactive_live.go`). A watched race sends a frame every ~2 km even inside long segments (`RaceState.OnStep`, nil for the CLI and validation), so the director can stop it and orders land there. Playtest a whole race with the `run-cycling-sim` skill's `playtest.mjs`.
- Rider panel (`gui/src/components/RiderProfile.tsx`, `GetRiderProfile`): the model's power curve against the field's 10th–90th percentile band, a percentile strip, and every rating and body number as percentile bars; compare two riders.

## Data notes
- Course segments must sum to the stated distance (`fitToDistance`). `seed` on an existing DB adds missing courses, races and stage races by name (keeps results); changing existing seed data needs `clear` + `seed` (ask first). `apply-ratings` updates ratings and ages in place.
- Route profiles come from the locally installed WorldDB mod (Steam Workshop 2511310/3647555648, folder `Stages`): `data/stage_sources.csv` maps courses to files (optional `gravel` column); `import-stages` writes `data/local/course_profiles.json` (never commit). PCM units: distance 10 m, altitude 7.5 m.
- WorldDB riders: `import-riders` reads the mod database (`internal/pcmdb`); riders the base files lack get ratings from ridge fits of PCM attributes. Names match ignoring accents, middle names, double surnames and one-letter variants.
- `data/rider_llm.csv` (offline LLM-drafted profiles for templated riders, `data/llm/`); `data/stage_prestige.csv` (stage prestige); `data/results/` (saved pages for `import-results`).

## Open problems (Nov 2026, in priority order; only what's clearly outside the noise; baseline in docs/model-history.md, 2026-11-25 pacing check)
1. **Calibration:** top-10 chances overconfident in the 50-75% band (one-day 40%, GC 48%, said ~60%); held out (2024/2023) much worse (22% / 20%). Many GC misses are riders who really lost 10+ minutes (rode for a leader, prepared for classics, gave up GC); letting riders give up GC widened the spread and was reverted.
2. **Stage-race GC spread:** outside history at Romandie (2nd 2'50", 10th 6'53"), the Giro and Vuelta (10th 24-30'), the Dauphiné (10th 12'29"), Suisse (2nd), the Basque Country (10th too close).
3. **Week-long races:** too many sprints (2.3-2.4 vs 1.5 per race), too few selections (2.4-2.5 vs 3.5).
4. **Grand Tour breakaway wins** 7.0-7.3 per race (real 8.5; two or three real races, so weak evidence).
5. **One-day solo wins** 35% (33-38%) vs history 41% (33-50%): now overlapping; Roubaix and Lombardia lowest.
6. **Flèche** still splits ~60-75 km out in some runs (finish correct).

## Future tasks (game speed; the endgame is a Steam desktop game that feels fast, the user, Nov 2026)
Wails stays the shell: on Windows it is WebView2 calling Go in-process; the time goes to the engine. Exact speed-ups only (same results).
- Measured (2026-11-25, after the engine speed-up): a whole simulated season (21 events) takes ~20 s, ~1 s per event and ~4 s for a Grand Tour, 23 MB. Events depend on the state the previous one left (load, morale, date), so running them in parallel would save a few seconds a year: not worth it. If a Grand Tour's 4 s feels slow in the GUI, profile one (`BenchmarkZZRaces` with `ZZ_GT=1`).
