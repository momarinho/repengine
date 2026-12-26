package graph_runtime

import (
	"fmt"
)

type gzclpExerciseSpec struct {
	Key         string
	Name        string
	Tier        string // "T1", "T2", "T3"
	Sets        int
	Reps        string
	MinReps     int
	MaxReps     int
	Load        float64
	Increment   float64
	Cap         float64
	RestSeconds int
	Notes       string
}

type gzclpDaySpec struct {
	DayID     string
	Name      string
	Subtitle  string
	X         float64
	Exercises []gzclpExerciseSpec
}

// GzclpHomeGymGraph returns the 4-day GZCLP Home Gym routine:
// T1: 3x5+ (120s rest), T2: 3x8-10 (90s rest), T3: 3x12+ (60s rest) + complementary T3,
// with 72kg barbell cap handling and day-isolated progression.
func GzclpHomeGymGraph() *WorkflowGraph {
	g := &WorkflowGraph{
		Version:     "2.0",
		Name:        "GZCLP Home Gym (4-Day 3x5+ / 3x12+)",
		Description: "4-day GZCLP adapted for home gym (72kg barbell cap + rings/bands): T1 3x5+ (2min rest), T2 3x8-10 (90s rest) with Dips & RDL, T3 3x12+ + complementary T3 per day.",
		Variables: map[string]any{
			"barbell_cap": 72.0,
		},
		Nodes: make([]Node, 0),
		Edges: make([]Edge, 0),
	}

	edgeCount := 1
	addEdge := func(src, tgt, srcHandle string) {
		g.Edges = append(g.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCount),
			Source:       src,
			Target:       tgt,
			SourceHandle: srcHandle,
			TargetHandle: "input",
		})
		edgeCount++
	}

	g.Nodes = append(g.Nodes, Node{
		ID:       "start",
		Type:     NodeStart,
		Position: Position{X: 1600, Y: 35},
		Data: map[string]any{
			"equipment_caps": map[string]any{
				"barbell": 72.0,
			},
		},
	})

	days := []gzclpDaySpec{
		{
			DayID:    "day_1",
			Name:     "Day 1 - Squat T1 & Dips T2",
			Subtitle: "Barbell Squat (3x5+), Dips (3x8-10), Inverted Row & Lunges (3x12+)",
			X:        80,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Barbell Squat", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 40.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ (last set AMRAP). 2min rest. At 72kg cap, expand reps or add pause."},
				{Key: "t2", Name: "Dips", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 90, Notes: "T2: 3x8-10 controlled depth. 90s rest. Add belt weight once hitting 3x10."},
				{Key: "t3a", Name: "Inverted Row (Rings)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ (last set AMRAP). Lower ring angle or elevate feet as it gets easy."},
				{Key: "t3b", Name: "Lunges", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 72.0, RestSeconds: 60, Notes: "T3 Leg Complement: 3x12+ per leg. 60s rest."},
			},
		},
		{
			DayID:    "day_2",
			Name:     "Day 2 - OHP T1 & RDL T2",
			Subtitle: "Overhead Press (3x5+), RDL (3x8-10), Chin-Up & Lateral Raise (3x12+)",
			X:        920,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Overhead Press (OHP)", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 30.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ strict standing OHP. 2min rest."},
				{Key: "t2", Name: "Romanian Deadlift (RDL)", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 40.0, Increment: 2.5, Cap: 72.0, RestSeconds: 90, Notes: "T2: 3x8-10 controlled eccentric hinge. 90s rest."},
				{Key: "t3a", Name: "Chin-Up (Supinated Grip)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ (band-assisted or bodyweight/weighted). 60s rest."},
				{Key: "t3b", Name: "Lateral Raise", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Shoulder Complement: 3x12+ with band or light plates. 60s rest."},
			},
		},
		{
			DayID:    "day_3",
			Name:     "Day 3 - Floor Press T1 & Squat T2",
			Subtitle: "Barbell Floor Press (3x5+), Barbell Squat (3x8-10), Inverted Row & Ring Push-Up (3x12+)",
			X:        1760,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Barbell Floor Press", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 40.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ with 1s controlled pause on floor. 2min rest."},
				{Key: "t2", Name: "Barbell Squat", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 30.0, Increment: 2.5, Cap: 72.0, RestSeconds: 90, Notes: "T2: 3x8-10 volume squats (independent progression from Day 1). 90s rest."},
				{Key: "t3a", Name: "Inverted Row (Rings)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ full scapular retraction. 60s rest."},
				{Key: "t3b", Name: "Ring Push-Up", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Chest/Triceps Complement: 3x12+ squeezing rings at top. 60s rest."},
			},
		},
		{
			DayID:    "day_4",
			Name:     "Day 4 - Deadlift T1 & OHP T2",
			Subtitle: "Deadlift (3x5+), OHP (3x8-10), Pull-Up & Ab Wheel Rollout (3x12+)",
			X:        2600,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Deadlift", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 50.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ conventional deadlift. 2min rest. At 72kg cap, expand reps or use paused reps."},
				{Key: "t2", Name: "Overhead Press (OHP)", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 20.0, Increment: 2.5, Cap: 72.0, RestSeconds: 90, Notes: "T2: 3x8-10 volume OHP (independent progression from Day 2). 90s rest."},
				{Key: "t3a", Name: "Pull-Up (Pronated Grip)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ pronated pull-ups (band-assisted or weighted). 60s rest."},
				{Key: "t3b", Name: "Ab Wheel Rollout", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Core Complement: 3x12+ controlled anti-extension rollouts. 60s rest."},
			},
		},
	}

	for _, day := range days {
		dayNodeID := "node_" + day.DayID
		g.Nodes = append(g.Nodes, Node{
			ID:       dayNodeID,
			Type:     NodeDayBlock,
			Position: Position{X: day.X, Y: 140},
			Data: map[string]any{
				"day_id":            day.DayID,
				"name":              day.Name,
				"subtitle":          day.Subtitle,
				"width":             740.0,
				"height":            2250.0,
				"estimated_minutes": 60,
			},
		})
		addEdge("start", dayNodeID, "output")

		prevNodeID := dayNodeID
		y := 240.0
		for i, ex := range day.Exercises {
			prefix := day.DayID + "_" + ex.Key
			exID := prefix + "_ex"
			chkID := prefix + "_check_failed"
			succID := prefix + "_adj_success"
			failID := prefix + "_adj_failed"
			mergeID := prefix + "_merge"

			exData := map[string]any{
				"exercise_name": ex.Name,
				"sets":          ex.Sets,
				"reps":          ex.Reps,
				"min_reps":      ex.MinReps,
				"max_reps":      ex.MaxReps,
				"target_load":   ex.Load,
				"load_unit":     "kg",
				"rest_seconds":  ex.RestSeconds,
				"notes":         ex.Notes,
			}
			if ex.Cap > 0 {
				exData["equipment_cap"] = ex.Cap
				exData["max_load"] = ex.Cap
			}

			succData := map[string]any{
				"exercise_name": ex.Name,
				"delta":         ex.Increment,
			}
			failData := map[string]any{
				"exercise_name": ex.Name,
				"delta":         0.0,
				"notes":         "Repeat load next session",
			}
			if ex.Cap > 0 {
				succData["equipment_cap"] = ex.Cap
				failData["equipment_cap"] = ex.Cap
			}

			g.Nodes = append(g.Nodes,
				Node{
					ID:       exID,
					Type:     NodeExercise,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y},
					Data:     exData,
				},
				Node{
					ID:       chkID,
					Type:     NodeIfFailed,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 140},
					Data: map[string]any{
						"name":          fmt.Sprintf("Hit %s (%s)?", ex.Tier, ex.Reps),
						"exercise_name": ex.Name,
					},
				},
				Node{
					ID:       succID,
					Type:     NodeAdjustWeight,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 256},
					Data:     succData,
				},
				Node{
					ID:       failID,
					Type:     NodeAdjustWeight,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 390, Y: y + 256},
					Data:     failData,
				},
				Node{
					ID:       mergeID,
					Type:     NodeMerge,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 372},
					Data: map[string]any{
						"name": fmt.Sprintf("Next after %s", ex.Name),
					},
				},
			)

			addEdge(prevNodeID, exID, "output")
			addEdge(exID, chkID, "output")
			addEdge(chkID, succID, "success")
			addEdge(chkID, failID, "failed")
			addEdge(succID, mergeID, "output")
			addEdge(failID, mergeID, "output")

			if i < len(day.Exercises)-1 {
				restID := prefix + "_rest"
				g.Nodes = append(g.Nodes, Node{
					ID:       restID,
					Type:     NodeRest,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 472},
					Data: map[string]any{
						"duration":         ex.RestSeconds,
						"duration_seconds": ex.RestSeconds,
						"rest_seconds":     ex.RestSeconds,
					},
				})
				addEdge(mergeID, restID, "output")
				prevNodeID = restID
				y += 580.0
			} else {
				prevNodeID = mergeID
				y += 500.0
			}
		}

		endID := day.DayID + "_end"
		g.Nodes = append(g.Nodes, Node{
			ID:       endID,
			Type:     NodeDayEnd,
			ParentID: dayNodeID,
			Position: Position{X: day.X + 30, Y: y},
			Data: map[string]any{
				"name": day.Name + " Complete",
			},
		})
		addEdge(prevNodeID, endID, "output")
	}

	for i := range g.Nodes {
		ApplyExerciseSlugsToMap(g.Nodes[i].Data, g.Nodes[i].Type)
	}

	return g
}

type gentleExerciseSpec struct {
	Key         string
	Name        string
	Slug        string
	Sets        int
	Reps        string
	MinReps     int
	MaxReps     int
	Duration    int // > 0 for timed exercises
	RestSeconds int
	Notes       string
}

type gentleDaySpec struct {
	DayID     string
	Name      string
	Subtitle  string
	X         float64
	Exercises []gentleExerciseSpec
}

// GentleKneeFriendlyPTBRGraph returns a 2-day alternating, zero-equipment,
// knee-friendly light exercise routine in PT-BR with bundled RepDB demo slugs
// and explicit inter-exercise NodeRest nodes.
func GentleKneeFriendlyPTBRGraph() *WorkflowGraph {
	g := &WorkflowGraph{
		Version:     "2.0",
		Name:        "Rotina Leve Sem Equipamento (Joelho Sensível)",
		Description: "Rotina leve em PT-BR, sem equipamentos e pensada para poupar os joelhos. Alterna Dia A e Dia B (3x/semana, ~25-30 min), com imagens de demonstração em todos os exercícios e pausas claras.",
		Nodes:       make([]Node, 0),
		Edges:       make([]Edge, 0),
	}

	edgeCount := 1
	addEdge := func(src, tgt, srcHandle string) {
		g.Edges = append(g.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCount),
			Source:       src,
			Target:       tgt,
			SourceHandle: srcHandle,
			TargetHandle: "input",
		})
		edgeCount++
	}

	g.Nodes = append(g.Nodes, Node{
		ID:       "start",
		Type:     NodeStart,
		Position: Position{X: 520, Y: 35},
		Data:     map[string]any{},
	})

	days := []gentleDaySpec{
		{
			DayID:    "day_a",
			Name:     "Dia A - Leve (Superior, Core e Postura)",
			Subtitle: "100% sem equipamento e sem máquinas. Comece com 2-3 min de caminhada leve e rotação suave dos ombros.",
			X:        80,
			Exercises: []gentleExerciseSpec{
				{
					Key:         "pushup",
					Name:        "Flexão de Braços (Inclinada / Parede)",
					Slug:        "push_up",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 90,
					Notes:       "Apoie as mãos na parede ou em uma bancada/mesa firme (evite apoiar os joelhos no chão). Desça devagar e empurre com controle.",
				},
				{
					Key:         "dead_bug",
					Name:        "Inseto Morto (Dead Bug)",
					Slug:        "dead_bug",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 60,
					Notes:       "Deitada de costas em um colchonete/tapete, mantenha a lombar apoiada e estenda um braço e a perna oposta devagar, só até onde for confortável.",
				},
				{
					Key:         "superman",
					Name:        "Superman (Extensão Lombar)",
					Slug:        "reverse_hyperextension",
					Sets:        2,
					Reps:        "10",
					MinReps:     8,
					MaxReps:     12,
					RestSeconds: 60,
					Notes:       "Deitada de bruços, eleve suavemente o peito e/ou as pernas sem forçar o pescoço. Excelente para postura, zero impacto no joelho.",
				},
				{
					Key:         "russian_twist",
					Name:        "Torção de Tronco Sentada",
					Slug:        "russian_twist",
					Sets:        2,
					Reps:        "10-12",
					MinReps:     10,
					MaxReps:     12,
					RestSeconds: 60,
					Notes:       "Sentada no tapete com os pés apoiados no chão e sem peso, gire suavemente o tronco de um lado para o outro mantendo a coluna ereta.",
				},
			},
		},
		{
			DayID:    "day_b",
			Name:     "Dia B - Leve (Pernas sem Dor e Estabilidade)",
			Subtitle: "Movimentos lentos e 100% sem máquinas. Se sentir qualquer dor no joelho, reduza a amplitude ou pare o exercício.",
			X:        920,
			Exercises: []gentleExerciseSpec{
				{
					Key:         "chair_squat",
					Name:        "Agachamento até a Cadeira (Amplitude Curta)",
					Slug:        "bodyweight_squat",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 90,
					Notes:       "Use uma cadeira firme atrás de você. Desça devagar apenas até encostar (ou menos, se houver desconforto) e levante empurrando o chão com os calcanhares.",
				},
				{
					Key:         "leg_raise",
					Name:        "Elevação de Pernas Deitada",
					Slug:        "lying_leg_raise",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 60,
					Notes:       "Deitada de costas, suba as pernas devagar (pode dobrar levemente os joelhos se achar mais leve). Pare antes da lombar desencostar do chão.",
				},
				{
					Key:         "hollow_hold",
					Name:        "Isometria Abdominal (Hollow Body Leve)",
					Slug:        "hollow_body_hold",
					Sets:        2,
					Duration:    15,
					RestSeconds: 60,
					Notes:       "Deitada de costas, mantenha a lombar colada no tapete. Para facilitar, mantenha os joelhos dobrados e os braços ao lado do corpo por 15s.",
				},
				{
					Key:         "plank",
					Name:        "Prancha Leve (Inclinada ou no Chão)",
					Slug:        "plank",
					Sets:        2,
					Duration:    20,
					RestSeconds: 60,
					Notes:       "Para ficar mais leve e poupar joelhos/ombros, apoie os antebraços ou mãos em uma mesa/sofá firme mantendo o corpo reto. Segure por 20s respirando normalmente.",
				},
			},
		},
	}

	for _, day := range days {
		dayNodeID := "node_" + day.DayID
		g.Nodes = append(g.Nodes, Node{
			ID:       dayNodeID,
			Type:     NodeDayBlock,
			Position: Position{X: day.X, Y: 140},
			Data: map[string]any{
				"day_id":            day.DayID,
				"name":              day.Name,
				"subtitle":          day.Subtitle,
				"width":             740.0,
				"height":            1280.0,
				"estimated_minutes": 25,
			},
		})
		addEdge("start", dayNodeID, "output")

		prevNodeID := dayNodeID
		y := 240.0
		for i, ex := range day.Exercises {
			exID := day.DayID + "_" + ex.Key
			var node Node
			if ex.Duration > 0 {
				node = Node{
					ID:       exID,
					Type:     NodeExerciseTimed,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y},
					Data: map[string]any{
						"exercise_name": ex.Name,
						"exercise_slug": ex.Slug,
						"sets":          ex.Sets,
						"duration":      ex.Duration,
						"rest_seconds":  ex.RestSeconds,
						"notes":         ex.Notes,
					},
				}
			} else {
				node = Node{
					ID:       exID,
					Type:     NodeExercise,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y},
					Data: map[string]any{
						"exercise_name": ex.Name,
						"exercise_slug": ex.Slug,
						"sets":          ex.Sets,
						"reps":          ex.Reps,
						"min_reps":      ex.MinReps,
						"max_reps":      ex.MaxReps,
						"target_load":   0.0,
						"load_unit":     "kg",
						"rest_seconds":  ex.RestSeconds,
						"notes":         ex.Notes,
					},
				}
			}

			g.Nodes = append(g.Nodes, node)
			addEdge(prevNodeID, exID, "output")

			if i < len(day.Exercises)-1 {
				restID := exID + "_rest"
				g.Nodes = append(g.Nodes, Node{
					ID:       restID,
					Type:     NodeRest,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 145},
					Data: map[string]any{
						"duration":         ex.RestSeconds,
						"duration_seconds": ex.RestSeconds,
						"rest_seconds":     ex.RestSeconds,
					},
				})
				addEdge(exID, restID, "output")
				prevNodeID = restID
				y += 260.0
			} else {
				prevNodeID = exID
				y += 160.0
			}
		}

		endID := day.DayID + "_end"
		g.Nodes = append(g.Nodes, Node{
			ID:       endID,
			Type:     NodeDayEnd,
			ParentID: dayNodeID,
			Position: Position{X: day.X + 30, Y: y},
			Data: map[string]any{
				"name": day.Name + " - Concluído!",
			},
		})
		addEdge(prevNodeID, endID, "output")
	}

	return g
}
