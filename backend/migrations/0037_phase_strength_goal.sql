-- What a phase expects of strength (simple-track-145): accept_loss, hold or progress. NULL is the
-- phase kind's default (hold on a cut, progress otherwise).

-- migrate:up
ALTER TABLE public.phases
  ADD COLUMN strength_goal text,
  ADD CONSTRAINT ck_phases_strength_goal CHECK (strength_goal IN ('accept_loss', 'hold', 'progress'));

-- migrate:down
ALTER TABLE public.phases DROP COLUMN strength_goal;
