-- migrate:up

CREATE TABLE public.workout_log_plans (
    user_id bigint NOT NULL,
    workout_log_id bigint NOT NULL,
    workout_plan_id bigint NOT NULL,
    position integer NOT NULL,
    created_at timestamp with time zone,
    PRIMARY KEY (workout_log_id, workout_plan_id),
    CONSTRAINT ck_workout_log_plans_position CHECK (position >= 0),
    CONSTRAINT fk_workout_log_plans_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_workout_log_plans_log FOREIGN KEY (workout_log_id, user_id)
        REFERENCES public.workout_logs (id, user_id) ON DELETE CASCADE,
    CONSTRAINT fk_workout_log_plans_plan FOREIGN KEY (workout_plan_id, user_id)
        REFERENCES public.workout_plans (id, user_id) ON DELETE CASCADE
);
CREATE INDEX idx_workout_log_plans_user_log ON public.workout_log_plans USING btree (user_id, workout_log_id, position);
CREATE INDEX idx_workout_log_plans_plan ON public.workout_log_plans USING btree (workout_plan_id);
ALTER TABLE public.workout_log_plans ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.workout_log_plans
  USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id());

-- migrate:down

DROP TABLE public.workout_log_plans;
