# RepEngine Graph Runtime v2 Contract Specification

Status: Canonical Standard  
Applies to: Go API (`api/internal/graph_runtime`), Web Studio (`web/src/lib/workflow/graph/`), Mobile Player

---

## 1. Objective & Architectural Philosophy

RepEngine Graph v2 unifies workout definition, progression logic, and autoregulation into an **executable Directed Acyclic Graph (DAG)** with bounded cycles for progression loops.

### Key Tenets
1. **Single Source of Truth**: The graph topology and node parameters define both the workout prescription and the progression logic.
2. **Dual-Phase Deterministic Execution**:
   - **Phase 1: `ResolveDay(graph, state, dayId) -> LinearWorkoutDay`**:
     Given the workflow graph and the current user progression state, linearly extracts the exercises, supersets, loads, sets, and rep targets for the scheduled workout.
   - **Phase 2: `EvaluateSession(graph, state, sessionLogs) -> (NextState, TransitionLog)`**:
     Given the recorded workout performance (completed sets, actual load, reps, logged RPE/RIR, failure flags), walks the graph edges, executes condition evaluations and state mutators, and outputs the updated state and human-readable transition rationale.
3. **Equivalence & No-Drift**:
   The Go runtime is the authoritative canonical implementation. All state mutations, conditions, and calculations evaluate with identical float precision and string matching.
4. **Safety & Loop Bounds**:
   Progression loops (`loopStart` / `loopEnd`) have hardcoded bounds (`max_iterations`, default 52, hard cap 104) to prevent infinite loops from malicious or misconfigured user graphs.

---

## 2. Canonical Node Allowlist (v2)

Nodes belong to three functional categories:

### A. Structural / Layout Nodes
| Node Type | Description | Key Properties |
|---|---|---|
| `start` | Graph entry point; root config | `name`, `version`, `equipment_caps: Record<string, number>`, `default_state` |
| `programSetup` | Initializes global training variables | `variables: Record<string, any>`, `training_maxes: Record<string, number>` |
| `dayBlock` | Entry node for a discrete workout day | `day_id`, `name`, `subtitle`, `estimated_minutes` |
| `exerciseBlock` | Individual exercise prescription | `exercise_name`, `sets`, `reps`, `target_load`, `load_unit`, `rest_seconds`, `target_rpe`, `progression_type`, `increment`, `max_load` |
| `superset` | **First-class paired superset** | `exercise_a_name`, `exercise_b_name`, `sets`, `reps_a`, `reps_b`, `start_load_a`, `start_load_b`, `increment_a`, `increment_b`, `max_load_a`, `max_load_b`, `rest_seconds` |
| `dayEnd` | Final node for a workout day | `advance_day: boolean`, `next_day_id?: string` |

### B. Flow Control Nodes
| Node Type | Description | Key Properties |
|---|---|---|
| `ifCondition` | Evaluates a condition with float precision | `left_operand`, `operator` (`==`, `!=`, `<`, `<=`, `>`, `>=`), `right_operand` (float, string, or boolean) |
| `switchCase` | Multi-way branch matching variable | `variable_key`, `cases: Record<string, string>` (caseValue -> targetPortId), `default_port?: string` |
| `ifFailed` | Evaluates if the preceding exercise failed target reps/sets | Outputs to `failed` (true) or `success` (false) |
| `loopStart` | Starts bounded loop (e.g., 4-week cycle) | `loop_variable`, `start_value`, `end_value`, `step`, `max_iterations` (default 52) |
| `loopEnd` | Decrements/increments and branches back to loopStart or exits | `loop_start_node_id`, `exit_node_id` |
| `merge` | Fan-in node joining multiple branches | None (passthrough) |
| `milestone` | Signals an achievement or cycle boundary | `title`, `description`, `category` |

### C. Progression & Autoregulation Nodes
| Node Type | Description | Key Properties |
|---|---|---|
| `waveLoad` | Computes load from percentage wave | `percentage`, `base_variable` (e.g. `TM_Squat`), `round_to` (e.g. 2.5), `max_load` |
| `adjustWeight` | Increments or decrements exercise target load | `exercise_name`, `delta`, `unit`, `equipment_cap` |
| `adjustTM` | Adjusts Training Max (e.g. +2.5kg OHP/Bench, +5kg Squat/DL) | `lift_name`, `delta`, `min_value`, `max_value` |
| `adjustState` | Mutates custom state variable | `variable_name`, `operation` (`set`, `increment`, `decrement`, `toggle`), `value` |
| `changeStage` | Switches exercise stage (e.g., GZCLP Tier progression) | `exercise_name`, `new_stage`, `sets`, `reps` |
| `warmupSets` | Injects progressive warmup sets | `target_exercise_id`, `sets_distribution: [{pct: 50, reps: 5}, ...]` |
| `setRPE` | Adjusts prescribed RPE/RIR | `exercise_name`, `target_rpe`, `target_rir` |
| `testMax` | Flags exercise for AMRAP / Rep Max test | `exercise_name`, `target_reps`, `formula` (`epley`, `brzycki`) |
| `deload` | Triggers deload reduction | `exercise_name` or `all`, `reduction_percentage` (e.g. 15 for 85% reset) |

---

## 3. Canonical Signals (Player -> Engine)

When the user finishes a workout or exercise, the Player constructs an execution session log. The signals emitted into the post-workout evaluation context are strictly normalized:

| Signal Key | Type | Description | Example |
|---|---|---|---|
| `exercise_name` | `string` | Canonical name of the exercise | `"Squat"` |
| `exercise_node_id` | `string` | Graph node ID of the exercise | `"node_ex_squat"` |
| `sets_completed` | `int` | Number of completed sets | `3` |
| `sets_prescribed` | `int` | Number of sets required | `3` |
| `failed` | `bool` | True if user failed to hit minimum required reps on any set | `false` |
| `rpe` | `float64` | Logged Rate of Perceived Exertion (1.0 to 10.0, step 0.5) | `8.5` |
| `rir` | `float64` | Logged Reps in Reserve (0.0 to 5.0) | `1.5` |
| `amrap_reps` | `int` | Reps completed on the final AMRAP set (if applicable) | `7` |
| `target_reps` | `int` | Target reps prescribed | `5` |
| `min_reps` | `int` | Minimum reps threshold | `5` |
| `max_reps` | `int` | Maximum reps threshold (double progression window) | `8` |
| `actual_load` | `float64` | Load used in the session | `70.0` |
| `target_load` | `float64` | Load prescribed in the session | `70.0` |
| `equipment_cap` | `float64` | Maximum load physically available | `72.0` |
| `at_max_load` | `bool` | True if `actual_load >= equipment_cap` | `false` |
| `current_stage` | `string` | Current stage identifier | `"T1_Stage1"` |

---

## 4. Graph Structure Schema

```json
{
  "version": "2.0",
  "name": "GZCLP Linear Progression (Graph v2)",
  "description": "Full GZCLP 3-tier failure progression with autoregulated AMRAP increments.",
  "nodes": [
    {
      "id": "node_start",
      "type": "start",
      "position": { "x": 0, "y": 0 },
      "data": {
        "equipment_caps": {
          "barbell": 72.0
        }
      }
    },
    {
      "id": "node_day_1",
      "type": "dayBlock",
      "position": { "x": 200, "y": 0 },
      "data": {
        "day_id": "day_1",
        "name": "Day 1 - Squat T1 & Bench T2"
      }
    }
  ],
  "edges": [
    {
      "id": "edge_start_to_day_1",
      "source": "node_start",
      "target": "node_day_1",
      "sourceHandle": "output",
      "targetHandle": "input"
    }
  ],
  "variables": {
    "current_day": "day_1",
    "cycle_count": 1
  }
}
```

---

## 5. Progression State Model (`workflow_graph_states`)

The user's progression state for a graph workflow is stored in PostgreSQL:

```sql
CREATE TABLE workflow_graph_states (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    current_day_id VARCHAR(100) NOT NULL DEFAULT 'day_1',
    cycle_count INT NOT NULL DEFAULT 1,
    week_count INT NOT NULL DEFAULT 1,
    variables JSONB NOT NULL DEFAULT '{}'::jsonb,
    training_maxes JSONB NOT NULL DEFAULT '{}'::jsonb,
    exercise_states JSONB NOT NULL DEFAULT '{}'::jsonb,
    history JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_workflow_graph_state UNIQUE(user_id, workflow_id)
);
```

### Exercise State Sub-Schema:
```json
{
  "stage": "T1_Stage1",
  "load": 70.0,
  "max_load": 72.0,
  "reps": "5",
  "min_reps": 5,
  "max_reps": 8,
  "sets": 3,
  "consecutive_successes": 2,
  "consecutive_failures": 0,
  "at_equipment_cap": false
}
```

---

## 6. Execution Rules & Safety Invariants

1. **Cycle Limit Protection**:
   The engine tracks visited nodes during `EvaluateSession`. If any loop exceeds `max_iterations` (default 52, hard cap 104) or recursion depth exceeds 500 nodes, evaluation aborts with `ErrInfiniteLoopDetected`.
2. **Float Comparison Precision**:
   Condition checks (`<`, `<=`, `>`, `>=`, `==`, `!=`) parse numbers into `float64` with epsilon `1e-6` for equality comparisons to prevent floating-point inaccuracy.
3. **Equipment Limit Adherence**:
   When `adjustWeight` or `waveLoad` computes a target load exceeding `equipment_cap` (e.g. 72 kg for barbell), it caps at `equipment_cap` and automatically sets `at_max_load: true`. Downstream `ifCondition` nodes can check `vars.at_max_load` to branch into double progression (expanding reps) or bodyweight leverage progressions.
4. **Idempotency & Replayability**:
   `ResolveDay` is a pure function: given identical `(graph, state, dayId)`, it always produces identical workout blocks.
