-- Run before upstream's Ollama migration so existing composite probes remain valid.
-- Preserve every installed provider rather than replacing the allowed catalog.
DO $$
DECLARE
    target RECORD;
    predicate TEXT;
BEGIN
    FOR target IN
        SELECT * FROM (VALUES
            ('channel_monitors', 'channel_monitors_provider_check'),
            ('channel_monitor_request_templates', 'channel_monitor_request_templates_provider_check')
        ) AS targets(table_name, constraint_name)
    LOOP
        SELECT pg_get_expr(conbin, conrelid) INTO predicate
          FROM pg_constraint
         WHERE conrelid = format('%I', target.table_name)::regclass
           AND conname = target.constraint_name AND contype = 'c';

        -- A missing CHECK already accepts both providers; do not narrow it.
        IF predicate IS NULL THEN
            CONTINUE;
        END IF;
        IF position(quote_literal('ollama_cloud') IN predicate) > 0
           AND position(quote_literal('composite') IN predicate) > 0 THEN
            CONTINUE;
        END IF;
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', target.table_name, target.constraint_name);
        EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I CHECK ((%s) OR provider IN (''ollama_cloud'', ''composite''))',
                       target.table_name, target.constraint_name, predicate);
    END LOOP;
END;
$$;
