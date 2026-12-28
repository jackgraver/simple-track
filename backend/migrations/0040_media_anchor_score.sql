-- A 1-10 score the user gives a completed save to calibrate its type's ranking (simple-track-26.2).
-- Only a few saves carry one: every other ranked save gets its score from where the comparisons
-- put it between these.

-- migrate:up
ALTER TABLE public.user_media ADD COLUMN anchor_score smallint,
  ADD CONSTRAINT user_media_anchor_score CHECK (anchor_score BETWEEN 1 AND 10);

-- migrate:down
ALTER TABLE public.user_media DROP COLUMN anchor_score;
