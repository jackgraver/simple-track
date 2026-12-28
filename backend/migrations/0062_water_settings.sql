-- Water goal and display unit per user, moved out of the browser (simple-track-65). NULL means the
-- user never chose one: the app shows its default, and a device may still upload the value it had saved.
--
-- Read with diet, like the water logs the goal is shown against. The goal is a target, so changing it
-- for someone else is plan work, like the drink sizes. The unit is only how its owner reads amounts:
-- viewers use their own, and the API doesn't let them change the owner's.

-- migrate:up
CREATE TABLE public.water_settings (
    user_id bigint PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    goal_oz double precision,
    display_unit text,
    CONSTRAINT ck_water_settings_goal_oz CHECK (goal_oz > 0),
    CONSTRAINT ck_water_settings_display_unit CHECK (display_unit IN ('oz', 'ml')),
    CONSTRAINT fk_water_settings_user FOREIGN KEY (user_id) REFERENCES public.users (id)
);
ALTER TABLE public.water_settings ENABLE ROW LEVEL SECURITY;
CREATE POLICY share_read ON public.water_settings FOR SELECT
  USING (user_id = ANY ((SELECT public.app_owners('diet', 'read'))::bigint[]));
CREATE POLICY share_write ON public.water_settings
  USING (user_id = ANY ((SELECT public.app_owners('diet.plans', 'write'))::bigint[]))
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet.plans', 'write'))::bigint[]));

-- migrate:down
DROP TABLE public.water_settings;
