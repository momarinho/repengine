package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var Pool *pgxpool.Pool

func Connect() error {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("godotenv: %w", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	config.MaxConns = 20
	config.MinConns = 2
	config.MaxConnLifetime = 1 * time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	var pool *pgxpool.Pool
	var lastErr error
	maxRetries := 10

	for i := 1; i <= maxRetries; i++ {
		pool, err = pgxpool.NewWithConfig(context.Background(), config)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			lastErr = pool.Ping(pingCtx)
			cancel()

			if lastErr == nil {
				Pool = pool
				return nil
			}
			pool.Close()
		} else {
			lastErr = err
		}

		if i < maxRetries {
			slog.Warn("database connection attempt failed, retrying...", "attempt", i, "max_retries", maxRetries, "err", lastErr)
			time.Sleep(2 * time.Second)
		}
	}

	return fmt.Errorf("ping after %d attempts: %w", maxRetries, lastErr)
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}

// RunMigrations is now in migrations.go

type nodeTypeSeed struct {
	slug, name, description, icon string
	schema                        string
}

func nodeTypeSeedData() []nodeTypeSeed {
	return []nodeTypeSeed{
		{"exercise", "Exercise", "A single exercise node", "dumbbell",
			`{"exercise_name": "", "exercise_slug": null, "sets": 3, "reps": "", "rest_seconds": 90, "notes": "", "load_value": null, "load_unit": "kg", "progression": null, "load": null, "target_load": null, "max_load": null, "on_max_load": null}`},
		{"exercise_timed", "Timed Exercise", "Exercise with duration", "timer",
			`{"exercise_name": "", "exercise_slug": null, "duration": 30, "progression": null}`},
		{
			"wave",
			"Wave",
			"Progressive exercise block with set-by-set intensities and week presets",
			"activity",
			`{
				"exercise_name": "",
				"exercise_slug": null,
				"active_week": 1,
				"rest_seconds": 120,
				"week_1_reps": "5/5/5+",
				"week_1_intensity": "65/70/75",
				"week_1_rpe": "7/8/9",
				"week_2_reps": "3/3/3+",
				"week_2_intensity": "70/75/80",
				"week_2_rpe": "8/8/9",
				"week_3_reps": "5/3/1+",
				"week_3_intensity": "75/80/85",
				"week_3_rpe": "8/9/9",
				"week_4_reps": "5/5/5",
				"week_4_intensity": "40/50/60",
				"week_4_rpe": "6/6/6",
				"week_5_reps": "",
				"week_5_intensity": "",
				"week_5_rpe": "",
				"week_6_reps": "",
				"week_6_intensity": "",
				"week_6_rpe": "",
				"week": "",
				"intensity_percent": "",
				"rpe": "",
				"reps": ""
			}`,
		},
		{
			"linear_progression",
			"Linear Progression",
			"Session-to-session load progression",
			"trending_up",
			`{
				"exercise_name": "",
				"exercise_slug": null,
				"sets": 3,
				"reps": "5+",
				"start_load": null,
				"load_unit": "kg",
				"increment": 2.5,
				"progression_rule": "gzclp_standard_t1",
				"rest_seconds": 180,
				"fail_sequence": "3x5+ -> 5x3+ -> 6x2+",
				"reset_percent": 0.85,
				"rounding_precision": 2.5,
				"notes": "",
				"deload_weeks": null,
				"deload_percent": null,
				"progression": null,
				"load": null,
				"load_value": null,
				"target_load": null,
				"max_load": null,
				"on_max_load": null,
				"min_amrap_reps": null
			}`,
		},
		{
			"superset",
			"Superset",
			"Alternating pull/push or multi-exercise group",
			"layers",
			`{
				"exercise_a_name": "",
				"exercise_b_name": "",
				"exercise_a_slug": null,
				"exercise_b_slug": null,
				"sets": 3,
				"reps_a": "5-8",
				"reps_b": "5-8",
				"progression_type_a": "none",
				"progression_type_b": "none",
				"start_load_a": null,
				"start_load_b": null,
				"increment_a": 2.5,
				"increment_b": 2.5,
				"load_unit_a": "kg",
				"load_unit_b": "kg",
				"min_reps_a": 5,
				"max_reps_a": 8,
				"min_reps_b": 5,
				"max_reps_b": 8,
				"progression_rule_a": "add_each_session",
				"progression_rule_b": "add_each_session",
				"rest_seconds": 120,
				"notes": "",
				"load_value_a": null,
				"load_value_b": null,
				"load_a": null,
				"load_b": null,
				"target_load_a": null,
				"target_load_b": null,
				"max_load_a": null,
				"on_max_load_a": null,
				"max_load_b": null,
				"on_max_load_b": null,
				"max_load": null,
				"on_max_load": null,
				"min_amrap_reps": null
			}`,
		},
		{
			"repeat",
			"Repeat",
			"Repeat block",
			"repeat",
			`{
				"title": "",
				"times": 3,
				"rounds": 3,
				"reps": "",
				"interval_phases": []
			}`,
		},
		{"rest", "Rest", "Rest period between sets", "pause", `{"duration": 30}`},
		{"section", "Section", "Logical section or training day divider", "folder",
			`{
				"title": "Day 1",
				"subtitle": "",
				"kind": "day",
				"collapsed": false,
				"label": ""
			}`},
		{
			"deload",
			"Deload & Recovery",
			"Configures scheduled active recovery or deload parameters for routine blocks",
			"battery_charging_full",
			`{
				"title": "Deload & Recovery Protocol",
				"frequency_weeks": 4,
				"strategy": "volume",
				"volume_reduction_percent": 40,
				"intensity_reduction_percent": 15,
				"target_rir": 3,
				"notes": "Reduce fatigue and promote joint recovery. Cap sets and stop well before failure.",
				"is_active": false
			}`,
		},
	}
}

func SeedNodeTypes(ctx context.Context) error {
	for _, n := range nodeTypeSeedData() {
		_, err := Pool.Exec(ctx,
			`INSERT INTO node_types (slug, name, description, icon, schema)
               VALUES ($1, $2, $3, $4, $5)
               ON CONFLICT (slug) DO UPDATE
               SET
                 name = EXCLUDED.name,
                 description = EXCLUDED.description,
                 icon = EXCLUDED.icon,
                 schema = EXCLUDED.schema`,
			n.slug, n.name, n.description, n.icon, n.schema)
		if err != nil {
			return err
		}
	}
	return nil
}
