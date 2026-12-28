-- Days are stored as midnight in the server's zone (America/Edmonton), but some workout logs and
-- diet days were saved at midnight UTC, mostly by a bulk import. Lookups by day miss them, so
-- opening one of those days made a second, empty row. Move them to the day they were meant for
-- (their UTC date), dropping the empty row of each pair first (simple-track-142).
--
-- If both rows of a pair hold data, the (user_id, date) unique index stops the migration.

-- migrate:up
CREATE TEMP TABLE utc_days ON COMMIT DROP AS
SELECT 'workout_logs' AS tbl, id, user_id, date AS stored,
       (date AT TIME ZONE 'UTC') AT TIME ZONE 'America/Edmonton' AS fixed
FROM workout_logs
WHERE deleted_at IS NULL AND (date AT TIME ZONE 'UTC')::time = '00:00'
UNION ALL
SELECT 'days', id, user_id, date, (date AT TIME ZONE 'UTC') AT TIME ZONE 'America/Edmonton'
FROM days
WHERE (date AT TIME ZONE 'UTC')::time = '00:00';

-- Both rows of every pair, with whether they hold anything the user entered.
CREATE TEMP TABLE day_pairs ON COMMIT DROP AS
SELECT u.tbl, u.id AS utc_id, w.id AS other_id
FROM utc_days u
JOIN workout_logs w ON w.user_id = u.user_id AND w.date = u.fixed AND w.deleted_at IS NULL
WHERE u.tbl = 'workout_logs'
UNION ALL
SELECT u.tbl, u.id, d.id
FROM utc_days u
JOIN days d ON d.user_id = u.user_id AND d.date = u.fixed
WHERE u.tbl = 'days';

CREATE TEMP TABLE empty_rows ON COMMIT DROP AS
SELECT 'workout_logs' AS tbl, w.id
FROM workout_logs w
WHERE w.id IN (SELECT unnest(ARRAY[utc_id, other_id]) FROM day_pairs WHERE tbl = 'workout_logs')
  AND NOT EXISTS (SELECT 1 FROM logged_exercises e WHERE e.workout_log_id = w.id)
  AND NOT EXISTS (SELECT 1 FROM cardios c WHERE c.workout_log_id = w.id)
  AND NOT EXISTS (SELECT 1 FROM workout_log_blocks b WHERE b.workout_log_id = w.id
                  AND (b.done_at IS NOT NULL OR b.skipped_at IS NOT NULL
                       OR b.skipped_exercise_ids IS NOT NULL OR b.mobility_checked IS NOT NULL))
UNION ALL
SELECT 'days', d.id
FROM days d
WHERE d.id IN (SELECT unnest(ARRAY[utc_id, other_id]) FROM day_pairs WHERE tbl = 'days')
  AND NOT EXISTS (SELECT 1 FROM day_logs l WHERE l.day_id = d.id)
  AND NOT EXISTS (SELECT 1 FROM planned_meals p WHERE p.day_id = d.id);

-- One row per pair goes: the UTC one when it's empty, else the other one when that is.
CREATE TEMP TABLE dropped_rows ON COMMIT DROP AS
SELECT p.tbl, CASE WHEN eu.id IS NOT NULL THEN p.utc_id ELSE p.other_id END AS id
FROM day_pairs p
LEFT JOIN empty_rows eu ON eu.tbl = p.tbl AND eu.id = p.utc_id
LEFT JOIN empty_rows eo ON eo.tbl = p.tbl AND eo.id = p.other_id
WHERE eu.id IS NOT NULL OR eo.id IS NOT NULL;

UPDATE workout_logs SET deleted_at = now()
WHERE id IN (SELECT id FROM dropped_rows WHERE tbl = 'workout_logs');
-- uq_days_user_date also covers soft-deleted rows, so an empty diet day is really deleted.
DELETE FROM days WHERE id IN (SELECT id FROM dropped_rows WHERE tbl = 'days');

UPDATE workout_logs w SET date = u.fixed
FROM utc_days u
WHERE u.tbl = 'workout_logs' AND u.id = w.id AND w.deleted_at IS NULL;
UPDATE days d SET date = u.fixed
FROM utc_days u
WHERE u.tbl = 'days' AND u.id = d.id;

-- migrate:down
-- Nothing to undo: the repaired days are valid for the older schema too.
SELECT 1;
