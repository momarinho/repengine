package graph_runtime

import "strings"

var catalogExerciseSlugs = map[string]string{
	// Barbell & Lower Body
	"squat":                                "barbell_squat",
	"back squat":                           "barbell_squat",
	"barbell squat":                        "barbell_squat",
	"barbell back squat":                   "barbell_squat",
	"barbell squat (bbb 5x10)":             "barbell_squat",
	"front squat":                          "barbell_front_squat",
	"barbell front squat":                  "barbell_front_squat",
	"deadlift":                             "barbell_deadlift",
	"conventional deadlift":                "barbell_deadlift",
	"barbell deadlift":                     "barbell_deadlift",
	"barbell deadlift (bbb 5x10)":          "barbell_deadlift",
	"romanian deadlift (rdl)":              "barbell_romanian_deadlift",
	"romanian deadlift":                    "barbell_romanian_deadlift",
	"rdl":                                  "barbell_romanian_deadlift",
	"barbell rdl":                          "barbell_romanian_deadlift",
	"dumbbell romanian deadlift":           "dumbbell_romanian_deadlift",
	"dumbbell single-leg rdl":              "single_leg_rdl",
	"hinge progression":                    "single_leg_rdl",
	"barbell hip thrust / glute bridge":    "barbell_hip_thrust",
	"barbell hip thrust":                   "barbell_hip_thrust",
	"hip thrust":                           "barbell_hip_thrust",
	"glute bridge":                         "barbell_hip_thrust",
	"machine hip thrust":                   "machine_hip_thrust",
	"lunges":                               "barbell_lunge",
	"lunge":                                "barbell_lunge",
	"barbell lunge":                        "barbell_lunge",
	"walking lunges":                       "barbell_lunge",
	"bulgarian split squat":                "bulgarian_split_squat",
	"smith machine squat":                  "smith_machine_squat",
	"leg press":                            "leg_press",
	"leg extension":                        "leg_extension",
	"leg extension machine":                "leg_extension",
	"leg curl":                             "leg_curl",
	"lying or seated leg curl":             "leg_curl",
	"seated leg curl":                      "seated_leg_curl",
	"lying or seated leg curl machine":     "seated_leg_curl",
	"machine hip abduction":                "hip_abduction",
	"seated hip abduction machine":         "hip_abduction",
	"standing calf raise":                  "standing_calf_raise",
	"standing or seated calf raise":        "standing_calf_raise",
	"seated calf raise":                    "seated_calf_raise",

	// Barbell & Upper Body
	"bench press":                          "barbell_bench_press",
	"barbell bench press":                  "barbell_bench_press",
	"flat barbell bench press":             "barbell_bench_press",
	"barbell bench press (bbb 5x10)":       "barbell_bench_press",
	"barbell floor press":                  "barbell_floor_press",
	"floor press":                          "barbell_floor_press",
	"incline bench press":                  "barbell_incline_bench_press",
	"incline barbell bench press":          "barbell_incline_bench_press",
	"overhead press (ohp)":                 "barbell_overhead_press",
	"overhead press":                       "barbell_overhead_press",
	"barbell overhead press":               "barbell_overhead_press",
	"overhead press (bbb 5x10)":            "barbell_overhead_press",
	"ohp":                                  "barbell_overhead_press",
	"military press":                       "barbell_overhead_press",
	"barbell bent-over row":                "barbell_bent_over_row",
	"barbell row":                          "barbell_bent_over_row",
	"bent-over row":                        "barbell_bent_over_row",
	"bent over row":                        "barbell_bent_over_row",
	"dumbbell / barbell row":               "barbell_bent_over_row",
	"pendlay row":                          "pendlay_row",
	"close-grip bench press":               "close_grip_bench_press",

	// Rings & Bodyweight
	"ring push-up (controlled depth)":      "ring_push_up",
	"ring push-up":                         "ring_push_up",
	"ring pushup":                          "ring_push_up",
	"push-up":                              "push_up",
	"push up":                              "push_up",
	"push-ups":                             "push_up",
	"push-up progression":                  "push_up",
	"pull-up (pronated grip)":              "pull_up",
	"pull-up":                              "pull_up",
	"pull up":                              "pull_up",
	"pull-ups":                             "pull_up",
	"pull-up progression":                  "pull_up",
	"chin-up (supinated grip)":             "chin_up",
	"chin-up":                              "chin_up",
	"chin up":                              "chin_up",
	"chin-ups":                             "chin_up",
	"inverted row (rings)":                 "inverted_row",
	"inverted row":                         "inverted_row",
	"inverted row progression":             "inverted_row",
	"ring row":                             "inverted_row",
	"ring dips":                            "ring_dips",
	"parallel bar dips":                    "parallel_bar_dips",
	"dips":                                 "parallel_bar_dips",
	"parallel dips":                        "parallel_bar_dips",
	"dip progression":                      "parallel_bar_dips",
	"pike push-up":                         "pike_push_up",
	"bodyweight squat":                     "bodyweight_squat",
	"squat progression":                    "bodyweight_squat",

	// Dumbbell & Isolation
	"dumbbell bench press":                 "dumbbell_bench_press",
	"incline dumbbell press":               "dumbbell_incline_press",
	"incline chest press machine":          "incline_chest_press_machine",
	"dumbbell shoulder press":              "dumbbell_shoulder_press",
	"single-arm dumbbell row":              "dumbbell_row",
	"lat pulldown":                         "lat_pulldown",
	"lat pulldown machine":                 "lat_pulldown",
	"lat pulldown (or chin-up)":            "lat_pulldown",
	"seated cable row":                     "seated_cable_row",
	"lateral raise":                        "dumbbell_lateral_raise",
	"dumbbell lateral raise":               "dumbbell_lateral_raise",
	"lateral raises":                       "dumbbell_lateral_raise",
	"face pull":                            "face_pull",
	"face pulls":                           "face_pull",
	"cable face pull":                      "face_pull",
	"bicep curl":                           "bicep_curl",
	"bicep curls":                          "bicep_curl",
	"dumbbell bicep curl":                  "bicep_curl",
	"dumbbell biceps curl":                 "bicep_curl",
	"dumbbell curl":                        "bicep_curl",
	"hammer curl":                          "hammer_curl",
	"hammer curls":                         "hammer_curl",
	"tricep pushdown":                      "tricep_pushdown",
	"triceps pushdown":                     "tricep_pushdown",
	"cable triceps pushdown (rope or bar)": "tricep_pushdown",
	"rope tricep pushdown":                 "tricep_pushdown",
	"overhead tricep extension":            "overhead_tricep_extension",

	// Core & Conditioning
	"ab wheel rollout / rkc plank":                  "ab_wheel_rollout",
	"ab wheel":                                      "ab_wheel_rollout",
	"ab wheel rollout":                              "ab_wheel_rollout",
	"anti-extension (ring rollout / plank)":         "ab_wheel_rollout",
	"banded pallof press":                           "banded_pallof_press",
	"pallof press":                                  "banded_pallof_press",
	"anti-rotation (pallof press / band rotation)":  "banded_pallof_press",
	"reverse hyperextension / arch body hold":       "reverse_hyperextension",
	"extension (reverse hyperextension / arch body)": "reverse_hyperextension",
	"hanging leg raise":                             "hanging_leg_raise",
	"hanging knee raise":                            "hanging_leg_raise",
	"hanging knee / leg raise":                      "hanging_leg_raise",
	"lying leg raise":                               "lying_leg_raise",
	"leg raise":                                     "lying_leg_raise",
	"leg raises":                                    "lying_leg_raise",
	"captain's chair knee raise":                    "captains_chair_knee_raise",
	"kneeling cable crunch":                         "cable_crunch",
	"machine crunch":                                "machine_crunch",
	"abdominal machine crunch":                      "machine_crunch",
	"dead bug":                                      "dead_bug",
	"dead bug (controlled bracing)":                 "dead_bug",
	"russian twist":                                 "russian_twist",
	"russian twists":                                "russian_twist",
	"hollow body hold":                              "hollow_body_hold",
	"isometric hold: hollow body (set 1: 20s)":      "hollow_body_hold",
	"isometric hold: hollow body (set 2: 20s)":      "hollow_body_hold",
	"isometric hold: hollow body (set 3: 20s)":      "hollow_body_hold",
	"plank":                                         "plank",
	"plank hold":                                    "plank",
	"plank hold (set 1: 45s)":                       "plank",
	"plank hold (set 2: 45s)":                       "plank",
	"plank hold (set 3: 45s)":                       "plank",
	"incline treadmill walk (zone 2)":               "treadmill_walk",
	"elliptical cardio (zone 2)":                    "elliptical_cardio",
	"elliptical or incline walk (zone 2)":           "elliptical_cardio",
	"cardio: light jogging / elliptical (20 min)":   "elliptical_cardio",
	"stationary bike (zone 2)":                      "stationary_bike",
	"stationary bike or incline walk (zone 2)":      "stationary_bike",
	"cardio: steady-state brisk walking / cycling (15 min)": "stationary_bike",

	// Warm-up & Mobility
	"dynamic warm-up & joint mobility":   "dynamic_warmup_mobility",
	"dynamic warm-up & joint prep":       "dynamic_warmup_mobility",
	"dynamic warm-up":                    "dynamic_warmup_mobility",
	"dynamic warmup":                     "dynamic_warmup_mobility",
	"shoulder dislocates & wrist prep":   "shoulder_dislocates_prep",
	"jump rope / light cardio warm-up":   "jump_rope_warmup",

	// PT-BR aliases (gentle / knee-friendly / no-equipment)
	"flexão de braços (inclinada / parede)":       "push_up",
	"flexão de braços":                            "push_up",
	"elevação de panturrilha sentada":             "seated_calf_raise",
	"elevação de panturrilha em pé":               "standing_calf_raise",
	"agachamento até a cadeira (amplitude curta)": "bodyweight_squat",
	"agachamento livre":                           "bodyweight_squat",
	"inseto morto (dead bug)":                     "dead_bug",
	"inseto morto":                                "dead_bug",
	"superman (extensão lombar)":                  "reverse_hyperextension",
	"elevação de pernas deitada":                  "lying_leg_raise",
	"prancha leve (inclinada ou no chão)":         "plank",
	"prancha leve":                                "plank",
	"mobilidade leve e aquecimento":               "dynamic_warmup_mobility",
	"torção de tronco sentada":                    "russian_twist",
	"isometria abdominal (hollow body leve)":      "hollow_body_hold",
}

// ResolveExerciseSlug returns the canonical catalog slug for an exercise name or alias.
func ResolveExerciseSlug(name string) string {
	clean := strings.ToLower(strings.TrimSpace(name))
	if clean == "" {
		return ""
	}
	return catalogExerciseSlugs[clean]
}

// ApplyExerciseSlugsToMap populates missing exercise_slug / exercise_a_slug / exercise_b_slug fields in-place.
func ApplyExerciseSlugsToMap(data map[string]any, blockOrNodeType string) {
	if data == nil {
		return
	}
	if blockOrNodeType == "superset" || blockOrNodeType == NodeSuperset {
		if ToString(data["exercise_a_slug"]) == "" {
			if slug := ResolveExerciseSlug(ToString(data["exercise_a_name"])); slug != "" {
				data["exercise_a_slug"] = slug
			}
		}
		if ToString(data["exercise_b_slug"]) == "" {
			if slug := ResolveExerciseSlug(ToString(data["exercise_b_name"])); slug != "" {
				data["exercise_b_slug"] = slug
			}
		}
		return
	}

	if exName := ToString(data["exercise_name"]); exName != "" && ToString(data["exercise_slug"]) == "" {
		if slug := ResolveExerciseSlug(exName); slug != "" {
			data["exercise_slug"] = slug
		}
	}
}
