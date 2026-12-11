-- Per-user feature toggles. The features and their defaults live in code
-- (internal/core/auth/features); this column holds only where a user differs from the default,
-- e.g. {"finances": false}. Everyone starts at the defaults, so changing a default in code
-- reaches every user without an override for it. Keys the code no longer knows are ignored.

-- migrate:up
ALTER TABLE public.users ADD COLUMN feature_overrides jsonb NOT NULL DEFAULT '{}'::jsonb
  CONSTRAINT users_feature_overrides_object CHECK (jsonb_typeof(feature_overrides) = 'object');

-- migrate:down
ALTER TABLE public.users DROP COLUMN feature_overrides;
