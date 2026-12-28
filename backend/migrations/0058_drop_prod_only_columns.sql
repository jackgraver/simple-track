-- migrate:up
-- Columns only production has: GORM AutoMigrate added them before migrations existed and nothing
-- reads them. The one value lost is contribution_start_age = 18 on the TFSA account type.
ALTER TABLE public.workout_logs DROP COLUMN IF EXISTS skipped_exercise_ids;
ALTER TABLE public.planned_meals DROP COLUMN IF EXISTS sort_order;
ALTER TABLE public.investment_account_types DROP COLUMN IF EXISTS contribution_start_age;

-- migrate:down
-- Nothing to undo: no migration created these columns and no code uses them.
SELECT 1;
