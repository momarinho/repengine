package db

import (
	"regexp"
	"strconv"
)

type templateSeed struct {
	Name        string
	Description string
	Category    string
	IsOfficial  bool
	Metadata    map[string]any
	Blocks      []templateBlockSeed
	GraphData   any
}

type templateBlockSeed struct {
	NodeTypeSlug string
	Data         map[string]any
}

func sectionBlock(title, subtitle, kind string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "section",
		Data: map[string]any{
			"title":     title,
			"subtitle":  subtitle,
			"kind":      kind,
			"collapsed": false,
		},
	}
}

func hybridWaveBlock(exercise string, restSeconds int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "wave",
		Data: map[string]any{
			"exercise_name":    exercise,
			"active_week":      1,
			"rest_seconds":     restSeconds,
			"week_1_reps":      "10/10/10",
			"week_1_intensity": "65/70/75",
			"week_1_rpe":       "7/7/8",
			"week_2_reps":      "8/8/8",
			"week_2_intensity": "70/75/80",
			"week_2_rpe":       "7/8/8",
			"week_3_reps":      "5/5/5",
			"week_3_intensity": "75/80/85",
			"week_3_rpe":       "8/8/9",
			"week_4_reps":      "10/10/10",
			"week_4_intensity": "67.5/72.5/77.5",
			"week_4_rpe":       "7/7/8",
			"week_5_reps":      "8/8/8",
			"week_5_intensity": "72.5/77.5/82.5",
			"week_5_rpe":       "8/8/9",
			"week_6_reps":      "5/5/5",
			"week_6_intensity": "77.5/82.5/87.5",
			"week_6_rpe":       "8/9/9",
		},
	}
}

func fiveThreeOneWaveBlock(exercise string, restSeconds int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "wave",
		Data: map[string]any{
			"exercise_name":    exercise,
			"active_week":      1,
			"rest_seconds":     restSeconds,
			"week_1_reps":      "5/5/5+",
			"week_1_intensity": "65/70/75",
			"week_1_rpe":       "7/8/9",
			"week_2_reps":      "3/3/3+",
			"week_2_intensity": "70/75/80",
			"week_2_rpe":       "8/8/9",
			"week_3_reps":      "5/3/1+",
			"week_3_intensity": "75/80/85",
			"week_3_rpe":       "8/9/9",
			"week_4_reps":      "5/5/5",
			"week_4_intensity": "40/50/60",
			"week_4_rpe":       "6/6/6",
		},
	}
}

func exerciseBlock(exercise, reps string, sets int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          sets,
			"reps":          reps,
			"rest_seconds":  90,
		},
	}
}

func exerciseBlockWithNotes(exercise, reps string, sets int, notes string) templateBlockSeed {
	block := exerciseBlock(exercise, reps, sets)
	block.Data["notes"] = notes
	return block
}

func supersetBlock(exA, exB, repsA, repsB string, sets, restSeconds int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "superset",
		Data: map[string]any{
			"exercise_a_name":    exA,
			"exercise_b_name":    exB,
			"sets":               sets,
			"reps_a":             repsA,
			"reps_b":             repsB,
			"progression_type_a": "none",
			"progression_type_b": "none",
			"rest_seconds":       restSeconds,
		},
	}
}

func hybridSupersetBlock(exA, exB, repsA, repsB string, sets int, progA, progB string, startLoadA, startLoadB float64, restSeconds int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "superset",
		Data: map[string]any{
			"exercise_a_name":    exA,
			"exercise_b_name":    exB,
			"sets":               sets,
			"reps_a":             repsA,
			"reps_b":             repsB,
			"progression_type_a": progA,
			"progression_type_b": progB,
			"start_load_a":       startLoadA,
			"start_load_b":       startLoadB,
			"increment_a":        2.5,
			"increment_b":        2.5,
			"load_unit_a":        "kg",
			"load_unit_b":        "kg",
			"progression_rule_a": "add_each_session",
			"progression_rule_b": "add_each_session",
			"rest_seconds":       restSeconds,
		},
	}
}

func timedExerciseBlock(exercise string, duration int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise_timed",
		Data: map[string]any{
			"exercise_name": exercise,
			"duration":      duration,
		},
	}
}

func repeatBlock(title string, rounds int, reps string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "repeat",
		Data: map[string]any{
			"title":  title,
			"times":  rounds,
			"rounds": rounds,
			"reps":   reps,
		},
	}
}

func intervalRepeatBlock(title string, rounds int, reps string, phases []map[string]any) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "repeat",
		Data: map[string]any{
			"title":           title,
			"times":           rounds,
			"rounds":          rounds,
			"reps":            reps,
			"interval_phases": phases,
		},
	}
}

var digitPattern = regexp.MustCompile(`\d+`)

func parseRepsMinMax(reps string) (int, int) {
	matches := digitPattern.FindAllString(reps, -1)
	if len(matches) == 0 {
		return 8, 12
	}
	first, _ := strconv.Atoi(matches[0])
	if len(matches) == 1 {
		return first, first
	}
	last, _ := strconv.Atoi(matches[len(matches)-1])
	if last < first {
		last = first
	}
	return first, last
}

func calisthenicsDoubleProgressionBlock(exercise, reps string, sets int, restSeconds int, notes string) templateBlockSeed {
	minReps, maxReps := parseRepsMinMax(reps)
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          sets,
			"reps":          reps,
			"load_value":    0.0,
			"load_unit":     "kg",
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":      "double",
				"min_reps":  minReps,
				"max_reps":  maxReps,
				"increment": 2.5,
			},
		},
	}
}

func calisthenicsStepProgressionBlock(exercise, reps, sequence string, restSeconds int, notes string) templateBlockSeed {
	minReps, maxReps := parseRepsMinMax(reps)
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          3,
			"reps":          reps,
			"load_value":    0.0,
			"load_unit":     "kg",
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":          "double",
				"min_reps":      minReps,
				"max_reps":      maxReps,
				"increment":     2.5,
				"fail_sequence": sequence,
			},
		},
	}
}

func calisthenicsSupersetBlock(exA, exB, repsA, repsB string, sets, restSeconds int, notes string) templateBlockSeed {
	minA, maxA := parseRepsMinMax(repsA)
	minB, maxB := parseRepsMinMax(repsB)
	return templateBlockSeed{
		NodeTypeSlug: "superset",
		Data: map[string]any{
			"exercise_a_name":    exA,
			"exercise_b_name":    exB,
			"sets":               sets,
			"reps_a":             repsA,
			"reps_b":             repsB,
			"progression_type_a": "double",
			"progression_type_b": "double",
			"start_load_a":       0.0,
			"start_load_b":       0.0,
			"increment_a":        2.5,
			"increment_b":        2.5,
			"load_unit_a":        "kg",
			"load_unit_b":        "kg",
			"min_reps_a":         minA,
			"max_reps_a":         maxA,
			"min_reps_b":         minB,
			"max_reps_b":         maxB,
			"rest_seconds":       restSeconds,
			"notes":              notes,
		},
	}
}

func linearProgressionBlock(exercise, reps, loadUnit string, sets int, startLoad, increment float64, restSeconds int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          sets,
			"reps":          reps,
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         "",
			"progression": map[string]any{
				"type":      "linear",
				"increment": increment,
				"rule":      "add_each_session",
			},
		},
	}
}

func gzclpT1Block(exercise string, startLoad float64, loadUnit string, increment float64, restSeconds int, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          3,
			"reps":          "5+",
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":               "linear",
				"rule":               "gzclp_standard_t1",
				"increment":          increment,
				"fail_sequence":      "3x5+ -> 5x3+ -> 6x2+",
				"bounce_to_base":     false,
				"reset_percent":      0.85,
				"rounding_precision": 2.5,
			},
		},
	}
}

func gzclpT2Block(exercise string, startLoad float64, loadUnit string, increment float64, restSeconds int, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          3,
			"reps":          "10",
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":               "linear",
				"rule":               "gzclp_standard_t2",
				"increment":          increment,
				"fail_sequence":      "3x10 -> 3x8 -> 3x6",
				"bounce_to_base":     false,
				"reset_percent":      0.85,
				"rounding_precision": 2.5,
			},
		},
	}
}

func gzclpT3Block(exercise string, startLoad float64, loadUnit string, increment float64, restSeconds int, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          3,
			"reps":          "15+",
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":           "linear",
				"rule":           "gzclp_standard_t3",
				"increment":      increment,
				"min_amrap_reps": 25,
			},
		},
	}
}

func gzclpHypertrophyT1Block(exercise string, startLoad float64, loadUnit string, increment float64, restSeconds int, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          5,
			"reps":          "3+",
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":               "linear",
				"rule":               "gzclp_hypertrophy_t1",
				"increment":          increment,
				"fail_sequence":      "5x3+ -> 6x2+",
				"bounce_to_base":     true,
				"reset_percent":      0.85,
				"rounding_precision": 2.5,
			},
		},
	}
}

func gzclpHypertrophyT2Block(exercise string, startLoad float64, loadUnit string, increment float64, restSeconds int, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          3,
			"reps":          "10",
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":               "linear",
				"rule":               "gzclp_hypertrophy_t2",
				"increment":          increment,
				"fail_sequence":      "3x10 -> 3x8 -> 3x6",
				"bounce_to_base":     true,
				"reset_percent":      0.85,
				"rounding_precision": 2.5,
			},
		},
	}
}

func gzclpHypertrophyT3Block(exercise string, reps string, sets int, startLoad float64, loadUnit string, increment float64, restSeconds int, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          sets,
			"reps":          reps,
			"load_value":    startLoad,
			"load_unit":     loadUnit,
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":              "linear",
				"rule":              "gzclp_hypertrophy_t3",
				"increment":         increment,
				"min_amrap_reps":    20,
				"min_total_reps":    50,
				"strict_total_reps": true,
			},
		},
	}
}

func wendler531WaveBlock(exercise string, restSeconds int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "wave",
		Data: map[string]any{
			"exercise_name":    exercise,
			"active_week":      1,
			"rest_seconds":     restSeconds,
			"notes":            "Jim Wendler 5/3/1 Wave (Percentages of Training Max). Week 1: 3x5+ (65/75/85%). Week 2: 3x3+ (70/80/90%). Week 3: 5/3/1+ (75/85/95%). Week 4: Deload 3x5 (40/50/60%).",
			"week_1_reps":      "5/5/5+",
			"week_1_intensity": "65/75/85",
			"week_1_rpe":       "7/8/9",
			"week_2_reps":      "3/3/3+",
			"week_2_intensity": "70/80/90",
			"week_2_rpe":       "8/8/9",
			"week_3_reps":      "5/3/1+",
			"week_3_intensity": "75/85/95",
			"week_3_rpe":       "8/9/9",
			"week_4_reps":      "5/5/5",
			"week_4_intensity": "40/50/60",
			"week_4_rpe":       "6/6/6",
		},
	}
}

func linearProgressionBlockWithNotes(exercise, reps, loadUnit string, sets int, startLoad, increment float64, restSeconds int, notes string) templateBlockSeed {
	block := linearProgressionBlock(exercise, reps, loadUnit, sets, startLoad, increment, restSeconds)
	block.Data["notes"] = notes
	return block
}

func restBlock(duration int) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "rest",
		Data: map[string]any{
			"duration": duration,
		},
	}
}

func doubleProgressionBlock(exercise, reps string, sets int, targetLoad, increment float64, restSeconds int, notes string) templateBlockSeed {
	minReps, maxReps := parseRepsMinMax(reps)
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          sets,
			"reps":          reps,
			"load_value":    targetLoad,
			"load_unit":     "kg",
			"rest_seconds":  restSeconds,
			"notes":         notes,
			"progression": map[string]any{
				"type":      "double",
				"min_reps":  minReps,
				"max_reps":  maxReps,
				"increment": increment,
			},
		},
	}
}

func cardioBlock(exercise, duration, notes string) templateBlockSeed {
	return templateBlockSeed{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": exercise,
			"sets":          1,
			"reps":          duration,
			"load_value":    0.0,
			"load_unit":     "kg",
			"rest_seconds":  0,
			"notes":         notes,
			"progression": map[string]any{
				"type": "none",
			},
		},
	}
}
