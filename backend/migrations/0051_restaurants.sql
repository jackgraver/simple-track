-- Restaurants (simple-track-172): each user's own list of places, want to try or tried, and the
-- dishes they had at each one with a rating. The restaurant's rating is derived from its dishes on
-- read unless rating_override is set.

-- migrate:up
CREATE TABLE public.restaurants (
    id bigserial PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    user_id bigint NOT NULL,
    name text NOT NULL,
    cuisine text NOT NULL DEFAULT '',
    location text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    status character varying(16) NOT NULL,
    priority integer,
    rating_override numeric(2,1),
    CONSTRAINT fk_restaurants_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT uq_restaurants_id_user UNIQUE (id, user_id),
    CONSTRAINT restaurants_status CHECK (status IN ('want_to_try', 'tried')),
    CONSTRAINT restaurants_rating_override CHECK (rating_override BETWEEN 0.5 AND 5)
);

CREATE INDEX idx_restaurants_user_id ON public.restaurants USING btree (user_id);
CREATE INDEX idx_restaurants_deleted_at ON public.restaurants USING btree (deleted_at);

ALTER TABLE public.restaurants ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.restaurants
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());

CREATE TABLE public.restaurant_dishes (
    id bigserial PRIMARY KEY,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    user_id bigint NOT NULL,
    restaurant_id bigint NOT NULL,
    name text NOT NULL,
    rating numeric(2,1),
    notes text NOT NULL DEFAULT '',
    CONSTRAINT fk_restaurant_dishes_user FOREIGN KEY (user_id) REFERENCES public.users (id),
    CONSTRAINT fk_restaurant_dishes_restaurant FOREIGN KEY (restaurant_id, user_id)
      REFERENCES public.restaurants (id, user_id) ON DELETE CASCADE,
    CONSTRAINT restaurant_dishes_rating CHECK (rating BETWEEN 0.5 AND 5)
);

CREATE INDEX idx_restaurant_dishes_user_id ON public.restaurant_dishes USING btree (user_id);
CREATE INDEX idx_restaurant_dishes_restaurant_id ON public.restaurant_dishes USING btree (restaurant_id);
CREATE INDEX idx_restaurant_dishes_deleted_at ON public.restaurant_dishes USING btree (deleted_at);
CREATE UNIQUE INDEX uq_restaurant_dishes_name ON public.restaurant_dishes USING btree (restaurant_id, lower(name))
  WHERE deleted_at IS NULL;

ALTER TABLE public.restaurant_dishes ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON public.restaurant_dishes
  USING (user_id = public.app_user_id())
  WITH CHECK (user_id = public.app_user_id());

-- migrate:down
DROP TABLE public.restaurant_dishes;
DROP TABLE public.restaurants;
