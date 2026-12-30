-- Login rate-limiter state, shared by every backend node (internal/core/auth/limiter_store.go).
-- One row per counter, credential-spray window or trusted source, keyed by an HMAC of the
-- client address and attempted username, so neither is stored (a mistyped password often lands
-- in the username field). members holds the HMACs (32 bytes each, concatenated) of the usernames
-- a spray window has seen.
-- No row-level security: rows are written before a request has an identity and belong to no
-- user. Expired rows are deleted by the server (expires_at).

-- migrate:up
CREATE TABLE public.login_limiter (
    scope text NOT NULL,
    key bytea NOT NULL,
    count integer NOT NULL DEFAULT 0,
    reset_at timestamp with time zone,
    next_at timestamp with time zone,
    blocked_until timestamp with time zone,
    members bytea NOT NULL DEFAULT ''::bytea,
    rejection_logged boolean NOT NULL DEFAULT false,
    expires_at timestamp with time zone NOT NULL,
    PRIMARY KEY (scope, key)
);

CREATE INDEX idx_login_limiter_expires_at ON public.login_limiter USING btree (expires_at);

-- migrate:down
DROP TABLE public.login_limiter;
