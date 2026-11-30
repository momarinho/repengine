-- Migration 024: Create workflow graphs and graph states
-- Adds graph_data JSONB to workflows and templates, and creates workflow_graph_states table.

ALTER TABLE workflows
    ADD COLUMN IF NOT EXISTS graph_data JSONB;

ALTER TABLE templates
    ADD COLUMN IF NOT EXISTS graph_data JSONB;

CREATE TABLE IF NOT EXISTS workflow_graph_states (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    workflow_id INTEGER NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    current_day_id VARCHAR(100) NOT NULL DEFAULT 'day_1',
    cycle_count INTEGER NOT NULL DEFAULT 1,
    week_count INTEGER NOT NULL DEFAULT 1,
    variables JSONB NOT NULL DEFAULT '{}'::jsonb,
    training_maxes JSONB NOT NULL DEFAULT '{}'::jsonb,
    exercise_states JSONB NOT NULL DEFAULT '{}'::jsonb,
    history JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT uq_workflow_graph_states_user_workflow UNIQUE(user_id, workflow_id)
);

CREATE INDEX IF NOT EXISTS idx_workflow_graph_states_user_id
    ON workflow_graph_states(user_id);

CREATE INDEX IF NOT EXISTS idx_workflow_graph_states_workflow_id
    ON workflow_graph_states(workflow_id);
