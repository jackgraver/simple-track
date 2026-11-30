-- Profile colour for the avatar (feat/custom-profile-color). Stored as #rrggbb; the default is a
-- light gray, which is also what existing users get.

-- migrate:up
ALTER TABLE public.users ADD COLUMN profile_color text NOT NULL DEFAULT '#d4d4d8';

-- migrate:down
ALTER TABLE public.users DROP COLUMN profile_color;
