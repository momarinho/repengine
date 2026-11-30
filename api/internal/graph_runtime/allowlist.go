package graph_runtime

import (
	"fmt"
	"strconv"
	"strings"
)

// Canonical Node Types in Graph Runtime v2
const (
	// Structural
	NodeStart         = "start"
	NodeProgramSetup   = "programSetup"
	NodeDayBlock      = "dayBlock"
	NodeExerciseBlock  = "exerciseBlock"
	NodeSuperset       = "superset"
	NodeDayEnd         = "dayEnd"

	// Flow Control
	NodeIfCondition = "ifCondition"
	NodeSwitchCase  = "switchCase"
	NodeIfFailed    = "ifFailed"
	NodeLoopStart   = "loopStart"
	NodeLoopEnd     = "loopEnd"
	NodeMerge       = "merge"
	NodeMilestone   = "milestone"

	// Progression & Autoregulation
	NodeWaveLoad     = "waveLoad"
	NodeAdjustWeight = "adjustWeight"
	NodeAdjustTM     = "adjustTM"
	NodeAdjustState  = "adjustState"
	NodeChangeStage  = "changeStage"
	NodeWarmupSets   = "warmupSets"
	NodeSetRPE       = "setRPE"
	NodeTestMax      = "testMax"
	NodeDeload       = "deload"

	// Legacy / Compatibility aliases
	NodeExercise      = "exercise"
	NodeExerciseTimed = "exercise_timed"
	NodeRest          = "rest"
)

// KnownNodeTypes tracks all recognized node types.
var KnownNodeTypes = map[string]bool{
	NodeStart:         true,
	NodeProgramSetup:   true,
	NodeDayBlock:      true,
	NodeExerciseBlock:  true,
	NodeSuperset:       true,
	NodeDayEnd:         true,
	NodeIfCondition:    true,
	NodeSwitchCase:     true,
	NodeIfFailed:       true,
	NodeLoopStart:      true,
	NodeLoopEnd:        true,
	NodeMerge:          true,
	NodeMilestone:      true,
	NodeWaveLoad:       true,
	NodeAdjustWeight:   true,
	NodeAdjustTM:       true,
	NodeAdjustState:    true,
	NodeChangeStage:    true,
	NodeWarmupSets:     true,
	NodeSetRPE:         true,
	NodeTestMax:        true,
	NodeDeload:         true,
	NodeExercise:       true,
	NodeExerciseTimed:  true,
	NodeRest:          true,
}

// IsKnownNodeType checks if a node type is supported.
func IsKnownNodeType(nodeType string) bool {
	return KnownNodeTypes[nodeType]
}

// ToFloat64 converts any supported numeric or string representation into a float64.
func ToFloat64(val any) (float64, bool) {
	if val == nil {
		return 0, false
	}
	switch v := val.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	case string:
		clean := strings.TrimSpace(v)
		clean = strings.TrimSuffix(clean, "kg")
		clean = strings.TrimSuffix(clean, "lbs")
		clean = strings.TrimSpace(clean)
		f, err := strconv.ParseFloat(clean, 64)
		if err == nil {
			return f, true
		}
	}
	return 0, false
}

// ToString converts any value to its string representation.
func ToString(val any) string {
	if val == nil {
		return ""
	}
	return fmt.Sprintf("%v", val)
}

// ToInt converts any supported representation into an int.
func ToInt(val any) (int, bool) {
	if val == nil {
		return 0, false
	}
	switch v := val.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case float32:
		return int(v), true
	case string:
		f, err := strconv.Atoi(strings.TrimSpace(v))
		if err == nil {
			return f, true
		}
	}
	return 0, false
}
