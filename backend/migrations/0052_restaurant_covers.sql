-- A picture for each restaurant (simple-track-172): the link to its website, and our own resized
-- copy of one image from it. The bytes have their own table so listing restaurants skips them.

-- migrate:up
ALTER TABLE public.restaurants ADD COLUMN website text NOT NULL DEFAULT '';

CREATE TABLE public.restaurant_covers (
    id bigserial PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    user_id bigint NOT NULL,
    restaurant_id bigint NOT NULL,
    image bytea NOT NULL,
    content_type text NOT NULL,
    fit text NOT NULL,
    background text NOT NULL DEFAULT '',
    source_url text NOT NULL,
    version text NOT NULL,
    CONSTRAINT fk_restaurant_covers_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_restaurant_covers_restaurant FOREIGN KEY (restaurant_id, user_id)
      REFERENCES public.restaurants (id, user_id) ON DELETE CASCADE,
    CONSTRAINT uq_restaurant_covers_restaurant UNIQUE (restaurant_id),
    CONSTRAINT restaurant_covers_type CHECK (content_type IN ('image/jpeg', 'image/png')),
    CONSTRAINT restaurant_covers_fit CHECK (fit IN ('cover', 'contain')),
    CONSTRAINT restaurant_covers_size CHECK (octet_length(image) <= 4194304)
);

CREATE INDEX idx_restaurant_covers_user_id ON public.restaurant_covers USING btree (user_id);

ALTER TABLE public.restaurant_covers ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.restaurant_covers
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());

-- migrate:down
DROP TABLE public.restaurant_covers;
ALTER TABLE public.restaurants DROP COLUMN website;
