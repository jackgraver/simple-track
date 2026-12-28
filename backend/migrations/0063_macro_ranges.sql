-- Optional gram ranges a calorie quick action keeps protein and fat in (simple-track-128).

-- migrate:up
ALTER TABLE public.progress_settings
    ADD COLUMN protein_min_g integer,
    ADD COLUMN protein_max_g integer,
    ADD COLUMN fat_min_g integer,
    ADD COLUMN fat_max_g integer,
    ADD CONSTRAINT ck_progress_settings_protein_range CHECK (
        protein_min_g BETWEEN 0 AND 1000 AND protein_max_g BETWEEN 0 AND 1000 AND protein_min_g <= protein_max_g),
    ADD CONSTRAINT ck_progress_settings_fat_range CHECK (
        fat_min_g BETWEEN 0 AND 1000 AND fat_max_g BETWEEN 0 AND 1000 AND fat_min_g <= fat_max_g);

-- migrate:down
ALTER TABLE public.progress_settings
    DROP COLUMN protein_min_g,
    DROP COLUMN protein_max_g,
    DROP COLUMN fat_min_g,
    DROP COLUMN fat_max_g;
