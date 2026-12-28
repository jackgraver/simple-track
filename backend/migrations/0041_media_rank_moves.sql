-- Manual adjustments to a media ranking (simple-track-26.3): the user put save moved_id directly
-- below above_id, or (without one) directly above below_id. One row per moved save; moving it
-- again replaces the row, and clears the other rows' references to it. Rankings apply the moves
-- on read, oldest first.

-- migrate:up
CREATE TABLE public.media_rank_moves (
    id bigserial PRIMARY KEY,
    created_at timestamp with time zone,
    user_id bigint NOT NULL,
    moved_id bigint NOT NULL,
    above_id bigint,
    below_id bigint,
    CONSTRAINT fk_media_rank_moves_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_media_rank_moves_moved FOREIGN KEY (moved_id, user_id) REFERENCES public.user_media (id, user_id),
    CONSTRAINT fk_media_rank_moves_above FOREIGN KEY (above_id, user_id) REFERENCES public.user_media (id, user_id),
    CONSTRAINT fk_media_rank_moves_below FOREIGN KEY (below_id, user_id) REFERENCES public.user_media (id, user_id),
    CONSTRAINT uq_media_rank_moves_moved UNIQUE (user_id, moved_id),
    CONSTRAINT media_rank_moves_neighbour CHECK (above_id IS NOT NULL OR below_id IS NOT NULL),
    CONSTRAINT media_rank_moves_distinct CHECK (moved_id <> above_id AND moved_id <> below_id AND above_id <> below_id)
);

CREATE INDEX idx_media_rank_moves_above_id ON public.media_rank_moves USING btree (above_id);
CREATE INDEX idx_media_rank_moves_below_id ON public.media_rank_moves USING btree (below_id);

ALTER TABLE public.media_rank_moves ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.media_rank_moves
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());

-- migrate:down
DROP TABLE public.media_rank_moves;
