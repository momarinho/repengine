# RepEngine

[![CI](https://github.com/momarinho/repengine/actions/workflows/ci.yml/badge.svg)](https://github.com/momarinho/repengine/actions/workflows/ci.yml)
[![Docker](https://github.com/momarinho/repengine/actions/workflows/docker.yml/badge.svg)](https://github.com/momarinho/repengine/actions/workflows/docker.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**RepEngine** is an offline-first, high-performance training routine studio and physical gym execution platform. It unifies a reactive web block architect, an asynchronous template clone engine, intelligent progression engines (Linear, Wave, Double Progression), an AI workout architect, and a native Flutter mobile companion designed for zero-latency execution in connectivity-challenged gyms.

Designed around the **Dual-Workflow Architecture**, RepEngine bridges the gap between deep routine programming at a desktop workstation and frictionless, sweat-proof workout tracking on mobile.

---

## 📷 Interface Showcase

| 🖥️ **Web Routine Architect** | 🛠️ **Block Studio & Progressions** |
|:---:|:---:|
| ![Dashboard](docs/screenshots/1-dashboard.png) | ![Block-Based Editor](docs/screenshots/2-editor.png) |
| ⚡ **Active Workout Player** | 📊 **Progression Analytics** |
| ![Active Workout Player](docs/screenshots/3-player.png) | ![Progression Analytics](docs/screenshots/4-history-analytics.png) |
| ⏱️ **Web Audio Interval Timer** | 📱 **Flutter Gym HUD (Kanagawa Dark)** |
| ![Hands-Free Interval Timer](docs/screenshots/5-interval-timer.png) | *(Thumb-First Mobile HUD with Local Drift SQLite)* |

---

## 🏗️ System Architecture

```mermaid
graph TD
    subgraph Client Tier
        Web[Web Studio - SvelteKit 5 Runes]
        Mobile[Mobile Player - Flutter / Riverpod / Drift SQLite]
    end

    subgraph Service Tier
        CoreAPI[Go Fiber Core API :8080 / Graph Engine v2]
        BFF[Optional Dev BFF - Dart Frog :8081]
    end

    subgraph Shared Core
        SharedPkg[repengine_core - Dart Sync & Graph Models]
    end

    subgraph Storage Tier
        DB[(PostgreSQL 16)]
        LocalDB[(Mobile SQLite / Drift)]
    end

    Web -- REST / Auth Cookie --> CoreAPI
    Web -. Optional Sports Science .-> BFF
    Mobile -- Local Reactive Streams --> LocalDB
    Mobile -.-> SharedPkg
    Mobile -- Direct HTTPS / Outbox Sync & Graph v2 Pull --> CoreAPI
    BFF -. Optional Dev Proxy .-> CoreAPI
    CoreAPI -- pgxpool --> DB
    CoreAPI -- Background Worker --> Queue[Clone Jobs Engine]
    Queue -- Async Clone --> DB
```

---

## 🚀 Key Engineering & Architecture Showcases

### 📱 1. Native Offline-First Gym Player (Flutter & Drift)
* **Focused Player Architecture**: Routine creation, Graph Studio, templates, and AI ingestion live exclusively on the Web; the Flutter app is engineered as a fast, distraction-free offline workout player and history tracker.
* **Thumb-Zone Ergonomics**: Built with an Atelier Kanagawa Dark high-contrast theme, thumb-reachable incremental pads (`-5`, `-2.5`, `+2.5`, `+5`), circular rest countdown timer, plate calculator, and in-workout exercise swaps.
* **Graph Engine v2 & Offline RepDB Demos**: Pulls server-resolved workout days (`/workflows/:id/graph/resolve-day`), `graph/state` (`cycle_count`, `week_count`, `current_day_id`), warm-ups, equipment caps, and supersets into local SQLite (`Drift`), alongside 65 bundled RepDB exercises (124 `.webp` start/peak illustrations + form cues) for 100% offline reference in the gym.
* **Direct Go Core Sync & Outbox Pattern**: Flushes pending offline sessions, set logs, and workout completions (`client_id`-idempotent) directly to the Go Core API (`/api` behind Nginx in production or `:8080` on LAN), automatically triggering Graph Engine evaluation on completion.
* **Zero-Config LAN Auto-Discovery**: Probes the local Wi-Fi `/24` subnet on port `8080` (`GET /health`) for local dev, or normalizes bare HTTPS production domains to `/api`.

### 🧩 2. Canonical Routine JSON Engine (Studio & Mobile Hub)
* **Unified Schema v1**: Routines are represented by a portable, canonical JSON specification (`schema_version: 1`, `sections`, `blocks`, and embedded `progression` nodes).
* **Cross-Platform Compatibility**: Full 1-click export and import across Web Studio, AI assistant prompts, and Mobile.
* **Defensive Parsing**: Validates required structural keys while gracefully tolerating alternative AI formats (`days`/`exercises` vs `sections`/`blocks`), providing clear validation diagnostics.

### 📈 3. Structured Progression Sub-blocks & Deload Protocols
* **First-Class Progression Models**: Integrated progression metadata directly into canonical `exercise` blocks, supporting:
  * **Linear Progression**: Configurable load increment (+kg per successful session) with autoregulation adjustments.
  * **Double Progression**: Rep range cycling (`min_reps` to `max_reps`). Reaching max reps across sets increases load and resets reps to the lower bound; otherwise maintains load and advances target reps.
* **Deload & Active Recovery Protection**: Routine-level `deload` block defining scheduled frequency (e.g., every 4 to 6 weeks), volume/intensity reduction percentages, and target RIR. When deload sessions are logged, the backend progression engine automatically intercepts evaluation to record `maintain` state while **strictly preserving pre-deload baseline loads**, preventing false regression upon returning to normal training.
* **Visual Graph Rendering**: The Web Studio renders visually connected progression badges, recovery protocol cards, and inline sub-block editors (`BlockExercise.svelte`, `BlockDeload.svelte`), eliminating detached legacy nodes while preserving backwards compatibility.

### 📊 4. Native SVG Analytics Engine (Zero Bloat)
* **Custom Vector Charts**: Built a native SVG-based chart renderer using Svelte 5 runes (`$derived`, `$state`) to compute coordinate projection scales dynamically on the client.
* **Zero Dependencies**: Completely avoids loading heavy chart libraries (like Chart.js or D3), keeping the web bundle ultralight.
* **Interactive Tooltips**: Supports mouse tracking to trigger tooltips displaying precise workout volume and RPE progression.

### 🔄 5. In-Memory Transactional Undo/Redo
* **State Snapshot Stack**: Implemented a localized state manager in the Svelte 5 editor storing deep-cloned snapshots of routine blocks.
* **Shortcut Bindings**: Intercepts keyboard events for `Ctrl+Z` / `Cmd+Z` (Undo) and `Ctrl+Y` / `Cmd+Y` / `Ctrl+Shift+Z` (Redo).
* **Visual Stack Depth**: Polished, reactive action buttons in the workspace header that enable/disable dynamically based on history depth.

### 🛡️ 6. Concurrency, Advisory Locks & Data Integrity
* **Optimistic Concurrency Control**: Edit conflicts in the block editor are prevented using timestamp comparisons (`updated_at`). Conflicting updates are rejected with `409 Conflict`, returning the server timestamp for reconciliation.
* **PostgreSQL Advisory Locks**: Schema migrations run automatically at boot via an embedded file system (`go:embed`), serialized across multiple application instances using transactional advisory locks.
* **Relational Hardening**: Strict database schema constraints (`CHECK` blocks, cascading foreign keys, unified metrics) maintain raw entry history while calculating normalized columns for progression engines.

### ⏱️ 7. Real-Time Web Audio Interval Engine
* **Zero-Dependency Synthesizer**: Built a native Web Audio API sound generator that dynamically creates audio cues (3-2-1 countdown beeps at 600Hz, sprint chimes, rest alerts, and victory chords) without external audio asset downloads.
* **Hands-Free Multi-Phase Execution**: Automatically parses interval protocols (`30/15/15`, Tabata `20/10`), cycling through phases, announcing switches, auto-logging completed rounds, and progressing hands-free.
* **High-Visibility HUD**: Features glowing phase badges, giant tabular countdown typography, round progress pills, audio toggles, and screen wake lock integration.

### 🧠 8. Athletic Intelligence & Sports Science Engine
* **Statistical 1RM Consensus**: Aggregates 5 canonical formulas (Brzycki, Epley, Mayhew, Wathen, Lombardi) adjusted for athlete RPE / Reps in Reserve.
* **ACWR Fatigue & Injury Prevention**: Calculates Acute:Chronic Workload Ratios via coupled rolling windows and EWMA models to detect non-functional overreaching and optimal training sweet-spots (0.8–1.3).
* **Autoregulation Engine**: Evaluates chronological workout sessions directly in the pure Dart core (`packages/repengine_core`) and Dart Frog BFF to recommend progressive overload (+increment), load maintenance, or periodization cycle resets (-15%).

### 📱 9. Mobile-First Responsive Web Studio & Preview Hub
* **Fluid Routine Previewing**: The Template Preview screen (`/templates/[id]`) and Studio preview tabs feature responsive 2x2 metadata metrics grids and nested block hierarchies, eliminating awkward horizontal scrolling and excessive vertical spacing on mobile screens.
* **Thumb-Calibrated Steppers**: The workout load override screen (`/play`) features auto-scaling stepper controls (`-5`, `-2.5`, `+2.5`, `+5`) that fit seamlessly into compact mobile viewports (320px–430px) alongside single-tap gym controls.
* **Crystal-Clear Auth Modes**: Distinct, dedicated Sign In (`/login`) and Register (`/register`) experiences with segmented navigation, explicit mode headers, and accessible password helpers.
* **High-Contrast Theming & Autofill Resilience**: Atelier Kanagawa palette optimized with standardized `.btn-primary-gradient` tokens, dark/light contrast integrity, and styled `-webkit-autofill` states preventing browser text-color clashes.

### 📸 10. Multi-Provider Multimodal AI Routine Vision & Smart Ingestion (Gemini & OpenAI)
* **Direct Paper-to-Studio Vision**: Upload or photograph physical gym sheets, whiteboard routines, or handwritten workout notes directly from mobile camera or desktop file picker.
* **Agnostic Multi-Provider Engine**: Supports both **Google Gemini** (`gemini-1.5-flash`) and **OpenAI** (`gpt-4o-mini`) via zero-configuration automatic key prefix detection (`AIzaSy...` vs. `sk-...` / `sk-proj-...`).
* **Deterministic Structured Extraction**: Enforces strict schema compliance through native `responseSchema` (Gemini) and JSON object mode with rigorous schema prompting (OpenAI) at low temperature (`0.1`), outputting 100% valid canonical RepEngine routines (`sections`, `exercise`, `superset`, `exercise_timed`, `rest_seconds`, `load_value`).
* **Unstructured Natural Language Parsing**: Converts messy pasted text (forum routines, coaches' messages, unstructured notes) into structured, editable workout canvas blocks without manual data entry.
* **Zero-Leakage BYOK (Bring Your Own Key)**: Users can supply their personal API key (free Google AI Studio or OpenAI key) directly in the browser—persisted safely in local storage with live provider badge detection—or rely on the server's global environment keys (`GEMINI_API_KEY` / `OPENAI_API_KEY`).

---

## 🛠️ Tech Stack

| Domain | Technologies |
|:---|:---|
| **Core API** | Go (1.25+), Fiber, `pgx/pgxpool` (native PostgreSQL driver), Graph Runtime v2, JWT, `slog`, Prometheus |
| **Mobile App** | Flutter (3.50+), Dart (3.13+), Riverpod 2, Drift (SQLite v3), bundled RepDB demos, `flutter_test` |
| **Shared Dart Core** | Pure Dart package (`repengine_core`), Sync & Graph Runtime DTOs, 1RM/ACWR/INOL helpers |
| **Optional Dev BFF** | Dart Frog (`server_mobile`, dev-only `:8081`, not required in production) |
| **Web Studio** | SvelteKit (Svelte 5 runes), TypeScript, TailwindCSS, Web Audio API, Screen Wake Lock API |
| **AI & Vision** | Provider-Agnostic LLM Engine (Google Gemini 1.5 Flash & OpenAI GPT-4o mini, Multimodal Vision, Structured Ingestion, BYOK) |
| **Database** | PostgreSQL 16 (Relational Core), SQLite 3 (Mobile Local-First) |
| **DevOps & Containers** | Docker Compose, GitHub Actions, Alpine Linux minimal runtime |

---

## 🏃 Running Locally

### 1. Full Stack with Docker (Recommended)

Starts PostgreSQL, Go Core API, Mobile BFF (Sports Science & AI), and the SvelteKit Web App:

```bash
docker compose -f docker-compose.dev.yml up --build
```

* **Web Studio**: [http://localhost:3000](http://localhost:3000)
* **Core API / Docs**: [http://localhost:8082/docs](http://localhost:8082/docs) (set `API_PORT=8080` if using `:8080` LAN auto-discovery)
* **Optional Dev BFF**: [http://localhost:8081](http://localhost:8081)

### 2. Running Flutter Mobile

From the `mobile/` directory:

```bash
cd mobile

# Run all 70 unit and widget tests
flutter test

# Run linter
flutter analyze --no-fatal-infos

# Launch on connected Android device or emulator
flutter run

# Build production release APK
flutter build apk --release
```

To install the release APK directly to a connected device via ADB:

```bash
adb install -r build/app/outputs/flutter-apk/app-release.apk
```

### 3. Production Deployment (VPS)

To deploy or update the production instance with zero downtime:

```bash
./deploy.sh
```

This single command automatically pulls the latest changes from Git, rebuilds and restarts the updated containers (`api` and `web`), prunes dangling build images to preserve disk space, and verifies the API healthcheck.

---

## 🧪 Validation & Tests

### Backend Unit Tests (Go)
```bash
cd api
CGO_ENABLED=0 go test ./...
```

### Shared Core Tests (Dart)
```bash
cd packages/repengine_core
dart test
```

### Mobile Tests (Flutter)
```bash
cd mobile
flutter test
```

### Frontend Unit Tests (Node native runner)
```bash
cd web
npm test
```

### Frontend Syntax & Type Checks (SvelteKit)
```bash
cd web
npm run check
```

### End-to-End Tests (Playwright)
```bash
cd web
npx playwright test
```

---

## 🗺️ Roadmap & Upcoming Milestones

- [x] **Local-First SQLite Architecture**: Instant $<5\text{ms}$ UI response with Drift outbox queue.
- [x] **Gym-Proof HUD**: Thumb-zone pads, steppers, rest countdown timer, and plate calculator.
- [x] **Structured Progression Models**: Native support for GZCLP, Linear Progression, and Double Progression.
- [x] **Deload & Active Recovery Protocol**: Routine Architect recovery block with automatic baseline preservation across deload sessions.
- [x] **Zero-Config LAN Auto-Discovery**: Automatic `/24` subnet probing for Go Core API (`:8080`).
- [x] **Bidirectional Outbox Sync**: Idempotent batch push and Graph Engine v2 pull directly against Go Core.
- [x] **Mobile Graph Engine v2 & Offline Demos**: Server-resolved days (`wave`, `deload`, warm-ups, equipment caps, supersets) and 65 bundled RepDB exercise demos synced into Flutter SQLite.
- [ ] **Wear OS & Health Connect Bridge**: Background rest timer alerts and heart rate sync.

---

## 📄 License & Attributions

This project is open-source software licensed under the [MIT License](LICENSE).

Exercise data and form illustrations by [RepDB (repdb.co)](https://repdb.co), used under the RepDB Free Tier License.
