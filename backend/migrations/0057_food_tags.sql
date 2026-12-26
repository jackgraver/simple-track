-- Each user's own tags on foods, for the food picker's search (simple-track-19). Shared like recipes:
-- with someone who has access to diet.plans.

-- migrate:up
CREATE TABLE public.food_tags (
    id bigserial PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    user_id bigint NOT NULL,
    food_id bigint NOT NULL,
    name text NOT NULL,
    CONSTRAINT fk_food_tags_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_food_tags_food FOREIGN KEY (food_id) REFERENCES public.foods (id) ON DELETE CASCADE,
    CONSTRAINT food_tags_name CHECK (name <> '' AND char_length(name) <= 30)
);

CREATE UNIQUE INDEX uq_food_tags_user_food_name ON public.food_tags USING btree (user_id, food_id, name);
CREATE INDEX idx_food_tags_food_id ON public.food_tags USING btree (food_id);

ALTER TABLE public.food_tags ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.food_tags
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());
CREATE POLICY share_read ON public.food_tags FOR SELECT
  USING (user_id = ANY ((SELECT public.app_owners('diet.plans', 'read'))::bigint[]));
CREATE POLICY share_write ON public.food_tags
  USING (user_id = ANY ((SELECT public.app_owners('diet.plans', 'write'))::bigint[]))
  WITH CHECK (user_id = ANY ((SELECT public.app_owners('diet.plans', 'write'))::bigint[]));

-- migrate:down
DROP TABLE public.food_tags;
