-- Migration 023: Allow max_load and on_max_load fields in node_types schema for superset
UPDATE node_types
SET schema = schema || '{"max_load_a": null, "on_max_load_a": null, "max_load_b": null, "on_max_load_b": null, "max_load": null, "on_max_load": null}'::jsonb
WHERE slug = 'superset';

-- Down
UPDATE node_types
SET schema = schema - 'max_load_a' - 'on_max_load_a' - 'max_load_b' - 'on_max_load_b' - 'max_load' - 'on_max_load'
WHERE slug = 'superset';
