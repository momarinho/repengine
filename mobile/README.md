# RepEngine Mobile (`repengine_mobile`)

The official mobile client for **RepEngine**, engineered as a local-first, offline-hardened **gym workout player & tracker** using **Flutter**, **Riverpod 2**, and **Drift (SQLite)**.

Built around the **Dual-Workflow Architecture**: routines, graphs, templates, and AI ingestion are authored on **RepEngine Web (Graph Studio)**, while the mobile app focuses purely on fast, distraction-free execution in the gym with offline persistence and direct synchronization to the **Go Core API**.

---

## 📱 Key Features

### 🏋️ Gym Execution HUD (Thumb-First Ergonomics)
* **Kanagawa Dark Theme**: High-contrast, glare-resistant dark palette designed for dimly lit gyms.
* **Thumb Zone Pad**: Large tactile increment buttons (`-5kg`, `-2.5kg`, `+2.5kg`, `+5kg`), RPE/reps steppers, and a one-tap **LOG SET** button within natural thumb reach.
* **In-Workout Swaps**: Swap exercises on the fly (e.g. when gym equipment is occupied) without mutating the canonical Web workflow graph.
* **Plate Calculator**: Visual barbell plate loading breakdown for standard Olympic bars and plates.
* **Rest Timer with Haptic Feedback**: Circular Canvas rest countdown timer with tactile vibrations on 3-2-1 intervals.
* **Workout History**: Browse completed sessions and set logs locally in SQLite.

### 🧠 Graph Engine v2 & Offline RepDB Demos
* **Graph-Resolved Workouts**: Pulls resolved workout days (`/workflows/:id/graph/resolve-day`), `graph/state` (`current_day_id`, `cycle_count`, `week_count`), warm-ups, equipment caps, supersets, waves/deloads, and timed blocks directly from Go Core and caches them in Drift SQLite (schema v3).
* **Single Source of Truth**: Server-computed `resolve-day` prescriptions are displayed directly without conflicting client-side progression recalculation (while maintaining intra-session set continuity).
* **Bundled Offline RepDB Demos**: Ships with 65 catalog exercises (124 `.webp` start/peak illustrations, target muscles, instructions, and form cues in [`assets/demos/repdb/`](assets/demos/repdb/)) accessible offline from both the routine preview and the active HUD.

### 💾 Local-First SQLite Storage (Drift)
* **Zero Network Latency**: Reads and writes complete locally in milliseconds using Drift SQLite (`RoutinesTable`, `WorkoutSessionsTable`, `WorkoutSetLogsTable`, `ProgressionStatesTable`, `SyncQueueTable`).
* **Atomic Outbox Sync Queue**: Session starts, set logs, completions, and abandonments are queued transactionally and flushed idempotently (`client_id`) to Go Core (`POST /workflows/:id/sessions`, `POST /workout-sessions/:id/set-logs`, `POST /workout-sessions/:id/complete`).
* **Safe Offline Operation**: Fully functional in airplane/basement mode; completed workouts automatically evaluate the Graph Engine on the server upon reconnection.

### 🌐 Direct Go Core API & Auth
* **Direct REST Integration**: Connects straight to Go Core (`https://<your-domain>/api` behind Nginx in production, or `http://<lan-ip>:8080` in local dev) — no separate mobile BFF required in production.
* **LAN Auto-Discovery**: Automatically probes the local Wi-Fi `/24` subnet on port `8080` (`GET /health`) for quick local testing, and normalizes bare HTTPS production domains to `/api`.
* **Web Account Sign-In & Guest Mode**: Athletes log in via `POST /auth/login` using credentials created on Web (public registration is intentionally disabled on mobile/prod) or tap **Train Offline / Guest Mode** to train immediately with the built-in GZCLP sample routine.

---

## 🏗️ Architecture & Project Structure

```
mobile/
├── assets/
│   └── demos/repdb/       # 124 bundled RepDB .webp exercise illustrations
└── lib/
    ├── core/
    │   ├── database/      # Drift SQLite database (schema v3), tables & migrations
    │   ├── network/       # Server config, health checks & LAN API auto-discovery
    │   └── theme/         # Kanagawa Dark palette tokens & typography
    └── features/
        ├── auth/          # Athlete login, JWT persistence & guest mode
        ├── sync/          # Two-phase Outbox push -> Graph v2 pull SyncEngine
        └── workout_execution/
            ├── controller/    # Riverpod workout & timer providers
            ├── data/          # WorkoutRepository (Drift transactions + queries)
            ├── domain/        # Graph v2 routine parser, cycle info & RepDB demos
            └── presentation/  # Selector, active Gym HUD, Demo sheet, Plate Calc & History
```

Shared models (`Workflow`, `WorkoutSession`, `WorkoutSetLog`, `ProgressionState`, `ResolvedWorkoutDay`, `GraphState`) live in [`../packages/repengine_core`](../packages/repengine_core).

---

## 🛠️ Development & Tooling

### Prerequisites
* Flutter SDK (`3.50+` stable) & Dart (`3.13+`)
* Android SDK (API level 34–36, JDK 17+) for Android builds
* Running RepEngine Go API (`docker compose -f docker-compose.dev.yml up --build` — pass `API_PORT=8080` if testing LAN auto-discovery on `:8080`, or enter `:8082` manually)

### Useful Commands

```bash
cd mobile

# Install dependencies
flutter pub get

# Regenerate Drift database code after schema changes
dart run build_runner build --delete-conflicting-outputs

# Run static analyzer
flutter analyze --no-fatal-infos

# Run unit and widget test suite (70 tests)
flutter test

# Launch on connected Android device or emulator
flutter run

# Build release APK
flutter build apk --release
```

---

## 📦 Installing the Release APK

```bash
adb install -r build/app/outputs/flutter-apk/app-release.apk
```

In **Account & Sync -> Server Connection Settings** (or the Diagnostics drawer), set your endpoint (`https://<your-domain>/api` for VPS or `http://<your-lan-ip>:8080` for local dev).

---

## 🗺️ Roadmap

- [x] **Local-First SQLite Architecture**: Instant local UI & Drift transactional outbox (`schemaVersion = 3`).
- [x] **Gym-Proof Physical HUD**: Thumb-zone pads, steppers, circular rest timer, and plate calculator.
- [x] **Graph Engine v2 Sync**: Direct Go Core integration for `resolve-day`, `graph/state`, warm-ups, equipment caps, waves/deloads, and supersets.
- [x] **Offline RepDB Exercise Demos**: 65 catalog exercises (124 `.webp` frames + cues) bundled in app assets.
- [x] **Zero-Config LAN Auto-Discovery**: Automatic `/24` subnet probing for Go Core on port `8080`.
- [ ] **Wear OS & Health Connect Bridge**: Background wrist vibration alerts during rest intervals.
