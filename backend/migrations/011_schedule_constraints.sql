WITH duplicate_schedules AS (
    SELECT id, row_number() OVER (
        PARTITION BY company_id, work_order_id
        ORDER BY updated_at DESC, created_at DESC, id
    ) AS position
    FROM schedules
    WHERE cancelled_at IS NULL
)
UPDATE schedules
SET status = 'Cancelled', cancelled_at = NOW(), updated_at = NOW()
WHERE id IN (SELECT id FROM duplicate_schedules WHERE position > 1);

CREATE UNIQUE INDEX IF NOT EXISTS idx_schedules_active_work_order
    ON schedules(company_id, work_order_id)
    WHERE cancelled_at IS NULL;
