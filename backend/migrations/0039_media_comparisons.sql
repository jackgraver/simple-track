-- Pairwise preferences between a user's own media saves (simple-track-26): "which did you prefer,
-- left or right?", or a tie. The answers are the source of truth; rankings are computed from them
-- on read and never stored. The composite foreign keys keep both sides on the comparing user's
-- own saves.

-- migrate:up
ALTER TABLE public.user_media ADD CONSTRAINT uq_user_media_id_user UNIQUE (id, user_id);

CREATE TABLE public.media_comparisons (
    id bigserial PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    user_id bigint NOT NULL,
    left_id bigint NOT NULL,
    right_id bigint NOT NULL,
    outcome character varying(8) NOT NULL,
    CONSTRAINT fk_media_comparisons_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_media_comparisons_left FOREIGN KEY (left_id, user_id) REFERENCES public.user_media (id, user_id),
    CONSTRAINT fk_media_comparisons_right FOREIGN KEY (right_id, user_id) REFERENCES public.user_media (id, user_id),
    CONSTRAINT media_comparisons_distinct CHECK (left_id <> right_id),
    CONSTRAINT media_comparisons_outcome CHECK (outcome IN ('left', 'right', 'tie'))
);

CREATE INDEX idx_media_comparisons_user_id ON public.media_comparisons USING btree (user_id, created_at);
CREATE INDEX idx_media_comparisons_deleted_at ON public.media_comparisons USING btree (deleted_at);
CREATE INDEX idx_media_comparisons_left_id ON public.media_comparisons USING btree (left_id);
CREATE INDEX idx_media_comparisons_right_id ON public.media_comparisons USING btree (right_id);

ALTER TABLE public.media_comparisons ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.media_comparisons
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());

-- migrate:down
DROP TABLE public.media_comparisons;
ALTER TABLE public.user_media DROP CONSTRAINT uq_user_media_id_user;
