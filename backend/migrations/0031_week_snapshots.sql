-- Frozen summaries of closed gym weeks (simple-track-126.4). A week is written once, by whoever
-- closes it first; the actions column is filled by the actions log (126.6).

-- migrate:up

CREATE TABLE public.week_snapshots (
    user_id bigint NOT NULL,
    week_start date NOT NULL,
    week_end date NOT NULL,
    engine_version integer NOT NULL,
    summary jsonb NOT NULL,
    diet_rating smallint,
    actions jsonb NOT NULL DEFAULT '[]',
    closed_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT uq_week_snapshots_user_week UNIQUE (user_id, week_start),
    CONSTRAINT ck_week_snapshots_diet_rating CHECK (diet_rating IS NULL OR diet_rating BETWEEN 1 AND 5),
    CONSTRAINT fk_week_snapshots_user FOREIGN KEY (user_id) REFERENCES public.users (id)
);
ALTER TABLE public.week_snapshots ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.week_snapshots
  USING (user_id = public.app_user_id()) WITH CHECK (user_id = public.app_user_id());

-- migrate:down

DROP TABLE public.week_snapshots;
