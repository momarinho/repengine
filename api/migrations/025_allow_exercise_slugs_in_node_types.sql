-- Migration 025: Allow exercise_slug fields and min_amrap_reps in node_types schemas
UPDATE node_types
SET schema = schema || '{"exercise_slug": null}'::jsonb
WHERE slug IN ('exercise', 'exercise_timed', 'wave');

UPDATE node_types
SET schema = schema || '{"exercise_slug": null, "min_amrap_reps": null}'::jsonb
WHERE slug = 'linear_progression';

UPDATE node_types
SET schema = schema || '{"exercise_a_slug": null, "exercise_b_slug": null}'::jsonb
WHERE slug = 'superset';

-- Down
UPDATE node_types
SET schema = schema - 'exercise_slug'
WHERE slug IN ('exercise', 'exercise_timed', 'wave');

UPDATE node_types
SET schema = schema - 'exercise_slug' - 'min_amrap_reps'
WHERE slug = 'linear_progression';

UPDATE node_types
SET schema = schema - 'exercise_a_slug' - 'exercise_b_slug'
WHERE slug = 'superset';
