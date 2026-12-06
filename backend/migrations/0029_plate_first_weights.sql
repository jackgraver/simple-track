-- Plates first (simple-track-102). Each user's exercise settings get a base weight (bar, sled or
-- starting weight; NULL = the load type's default: 45 with the bar, else 0) and a weight step (the
-- automatic increase and the +/- step; NULL = 5 lb). Each logged set keeps a snapshot of the plates
-- it was lifted with: {"base": 45, "mode": "per_side", "plates": {"45": 1, "2.5": 1}}.

-- migrate:up
ALTER TABLE public.exercise_settings
    ADD COLUMN base_weight numeric CONSTRAINT ck_exercise_settings_base_weight CHECK (base_weight >= 0),
    ADD COLUMN weight_step numeric CONSTRAINT ck_exercise_settings_weight_step CHECK (weight_step > 0);

ALTER TABLE public.logged_sets ADD COLUMN plate_setup jsonb;

-- migrate:down
ALTER TABLE public.logged_sets DROP COLUMN plate_setup;

ALTER TABLE public.exercise_settings
    DROP COLUMN weight_step,
    DROP COLUMN base_weight;
