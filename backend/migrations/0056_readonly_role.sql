-- simpletrack_readonly: the login role behind `./bin/dev prod:query` (docs/ARCHITECTURE.md,
-- "Database roles"). SELECT only, and BYPASSRLS so it sees every user's rows.
--
-- LOGIN without a password: it can connect only from inside the Postgres container, where the
-- image's pg_hba.conf trusts local connections. Over the network Postgres asks for a password it
-- doesn't have.
--
-- Roles are cluster-wide, so those steps tolerate a concurrent migration in another database
-- (see 0010).

-- migrate:up
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'simpletrack_readonly') THEN
    BEGIN
      CREATE ROLE simpletrack_readonly LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION BYPASSRLS;
    EXCEPTION WHEN duplicate_object OR unique_violation THEN
      NULL;
    END;
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_db_role_setting s
                 WHERE s.setrole = 'simpletrack_readonly'::regrole AND s.setdatabase = 0
                   AND s.setconfig @> ARRAY['default_transaction_read_only=on', 'statement_timeout=15s',
                                            'idle_in_transaction_session_timeout=30s']) THEN
    BEGIN
      ALTER ROLE simpletrack_readonly SET default_transaction_read_only = on;
      ALTER ROLE simpletrack_readonly SET statement_timeout = '15s';
      ALTER ROLE simpletrack_readonly SET idle_in_transaction_session_timeout = '30s';
    EXCEPTION WHEN unique_violation OR internal_error THEN
      NULL; -- "tuple concurrently updated": a concurrent migration set them
    END;
  END IF;
END $$;

GRANT USAGE ON SCHEMA public TO simpletrack_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO simpletrack_readonly;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO simpletrack_readonly;

-- Credentials stay unreadable: password hashes and setup/reset token hashes. A table-level SELECT
-- can't exclude a column, so users is granted per column and a new users column needs its own GRANT.
REVOKE SELECT ON public.user_setup_tokens FROM simpletrack_readonly;
REVOKE SELECT ON public.users FROM simpletrack_readonly;
GRANT SELECT (id, created_at, updated_at, deleted_at, username, email, birth_year, is_admin,
              token_version, disabled_at, profile_color, feature_overrides)
  ON public.users TO simpletrack_readonly;

-- migrate:down
-- Leaves the role itself: other databases on the same server may use it.
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE SELECT ON TABLES FROM simpletrack_readonly;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM simpletrack_readonly;
REVOKE USAGE ON SCHEMA public FROM simpletrack_readonly;
