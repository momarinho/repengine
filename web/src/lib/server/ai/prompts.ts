import { GRAPH_V2_AI_GUIDELINES } from './catalogPrompt.ts';
import type { AiGenerateInput } from './types.ts';

export const ROUTINE_JSON_SCHEMA_PROMPT = `
You must respond STRICTLY with a valid JSON object, without any explanatory text before or after.
The JSON must strictly follow the schema structure below:
{
  "name": "Routine Name",
  "description": "Brief routine description",
  "sections": [
    {
      "title": "Day 1 - Push",
      "subtitle": "Chest, Shoulders & Triceps",
      "kind": "day",
      "blocks": [
        {
          "node_type_slug": "exercise",
          "exercise_name": "Bench Press",
          "exercise_slug": "barbell_bench_press",
          "sets": 3,
          "reps": "8-12",
          "load_value": 60,
          "load_unit": "kg",
          "rest_seconds": 90,
          "notes": "",
          "progression": {
            "type": "double",
            "min_reps": 8,
            "max_reps": 12,
            "increment": 2.5
          }
        },
        {
          "node_type_slug": "superset",
          "exercise_a_name": "Pull-Up (Pronated Grip)",
          "exercise_a_slug": "pull_up",
          "exercise_b_name": "Ring Dips",
          "exercise_b_slug": "ring_dips",
          "sets": 3,
          "reps_a": "5-8",
          "reps_b": "5-8",
          "start_load_a": 0,
          "start_load_b": 0,
          "increment_a": 2.5,
          "increment_b": 2.5,
          "rest_seconds": 90
        },
        {
          "node_type_slug": "exercise_timed",
          "exercise_name": "Plank",
          "exercise_slug": "plank",
          "duration": 60
        },
        {
          "node_type_slug": "rest",
          "duration": 90
        }
      ]
    }
  ]
}
`;

export function buildParseRoutinePrompt(text?: string): string {
	return `
You are an expert strength and conditioning specialist and sports scientist.
Your mission is to extract or convert the provided routine information (whether a gym routine photo, handwritten notes, or free text) into the formal RepEngine workout structure.

Key rules:
1. Identify routine days (e.g. Day 1, Workout A, Push Day, etc.) and map them to "sections".
2. For each exercise:
   - If conventional exercise, use node_type_slug: "exercise" with "sets", "reps", "load_value" (if specified, otherwise 0), "rest_seconds" (default 90 if omitted), and "progression" rules (or { "type": "none" } if non-progressing).
   - If superset (two exercises paired back-to-back), use node_type_slug: "superset" populating exercise_a_name, exercise_a_slug, increment_a, exercise_b_name, exercise_b_slug, increment_b.
   - If 5/3/1 periodized lift, use node_type_slug: "wave" with week_1..week_3 reps/intensity and tm_increment.
   - If cardio or timed plank/hold, use node_type_slug: "exercise_timed" with "duration" in seconds.
3. Standardize exercise names and slugs in English using the catalog below whenever possible.

${GRAPH_V2_AI_GUIDELINES}
${text?.trim() ? `\nUser provided text:\n${text.trim()}` : ''}
`;
}

export function buildGenerateRoutinePrompt(input: AiGenerateInput): string {
	return `
You are an elite strength and conditioning coach and sports scientist. Create a structured, periodized workout routine based on the following preferences:
- Primary goal: ${input.goal || 'Hypertrophy'}
- Routine split: ${input.split || 'Full Body'}
- Athlete level: ${input.level || 'Intermediate'}
- Available equipment: ${input.equipment || 'Full Commercial Gym'}
- Constraints / Notes: ${input.constraints || 'None'}
- User specific request: "${input.prompt}"

Rules:
1. Structure the routine into organized days (sections).
2. For each exercise, specify sets, reps, estimated starting load in kg (load_value), rest in seconds (rest_seconds), and explicit progression rules so Graph Studio generates progression and flow-control nodes automatically.
3. Respect any equipment cap mentioned in Constraints/Available equipment using max_load / max_load_a / max_load_b.
4. Use clean English exercise names matched to the catalog slugs below.

${GRAPH_V2_AI_GUIDELINES}
`;
}
