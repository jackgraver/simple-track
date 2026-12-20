package auth

import (
	"context"
	"errors"
	"net/http"

	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Reasons a session is rejected. They wrap ErrInvalidToken and are logged, never returned to
// the client: every rejection answers 401 with the same generic body.
var (
	errNoUID           = invalidToken("token has no uid (issued before multi-user)")
	errUserGone        = invalidToken("user no longer exists")
	errUserDisabled    = invalidToken("user is disabled")
	errTokenRevoked    = invalidToken("token version does not match the user's (revoked)")
	errDevUserNotFound = invalidToken("DEV_AUTH_USER not found (run cmd/devuser)")
)

// AuthMiddleware is Gate for core routes (auth's own /auth/me and /admin).
func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	return Gate(db, features.Core)
}

// Gate validates the JWT in the httpOnly auth_token cookie, puts the signed-in user on the
// request context (UserID / MustUser) and refuses the route when feature is off for them. A
// request about someone else's data (X-Subject) goes on only to a route with Need.
// module.Mount puts it in front of each module's group.
//
// Every request loads the user row by primary key, so a disabled user, a bumped
// token_version or a removed admin flag takes effect on the next request. Missing or
// invalid tokens always produce 401; there is no default user.
//
// The user lookup runs on db (the pool), outside the request transaction, so that transaction
// still begins lazily: a handler that does external work before touching the database (media
// lookups) doesn't hold a connection meanwhile. The user then becomes the transaction's
// identity (app.user_id, app.is_admin) through database.SetIdentity.
func Gate(db *gorm.DB, feature features.Key) gin.HandlerFunc {
	if _, ok := features.Lookup(feature); !ok && feature != features.Core {
		panic("auth.Gate: unknown feature " + string(feature))
	}
	return func(c *gin.Context) {
		lookup := database.WithDB(c.Request.Context(), db)
		if crossSiteWrite(c.Request) {
			logx.EventFrom(c).Step("auth.cross_site_refused")
			logx.From(c).Warn("cross-site write refused", "event", "auth.cross_site_refused", "method", c.Request.Method, "route", routePattern(c), "sec_fetch_site", c.GetHeader("Sec-Fetch-Site"))
			c.JSON(http.StatusForbidden, gin.H{"error": "Cross-site request refused"})
			c.Abort()
			return
		}

		token, _ := c.Cookie(AuthTokenCookieName)

		if devTokenMatches(token) {
			user, err := resolveDevUser(lookup)
			if err != nil {
				rejectSession(c, err)
				return
			}
			if !admit(c, user, feature) || !requestSubject(c, lookup) {
				return
			}
			// Every `dev api` call takes this path, so debug, not warn. The backend refuses
			// DEV_AUTH_TOKEN in production (ValidateProductionConfig). After setRequestUser, so the
			// line carries user_id/username.
			logx.From(c).Debug("DEV_AUTH_TOKEN cookie bypass used", "event", "auth.dev_bypass")
			c.Next()
			return
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		claims, err := VerifyToken(token)
		if err != nil {
			rejectSession(c, err)
			return
		}
		user, err := resolveTokenUser(lookup, claims)
		if err != nil {
			rejectSession(c, err)
			return
		}

		if !admit(c, user, feature) || !requestSubject(c, lookup) {
			return
		}
		c.Next()
	}
}

// admit answers and returns false when the user can't have the route.
func admit(c *gin.Context, user models.User, key features.Key) bool {
	if !setRequestUser(c, user) {
		return false
	}
	c.Header(FeaturesHeader, MustUser(c).Features.Fingerprint())
	if !MustUser(c).Features.Has(key) {
		logx.EventFrom(c).Step("auth.feature_disabled")
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error":   "This feature isn't enabled for your account",
			"code":    FeatureDisabledCode,
			"feature": key,
		})
		return false
	}
	return true
}

// FeatureDisabledCode is the `code` of a 403 for a route whose feature is off for the user. The
// SPA re-reads /auth/me when it sees it, so a feature switched off mid-session drops out of the UI.
const FeatureDisabledCode = "feature_disabled"

// FeaturesHeader carries the user's enabled features (features.Set.Fingerprint) on every
// authenticated response. The SPA compares it with the list it got from /auth/me and re-reads
// that on a mismatch, so a feature switched on or off shows without a reload, in every tab.
const FeaturesHeader = "X-Features"

// OutsideRequestTx runs the rest of the route on the pool, without the request transaction. For
// /auth/login and /auth/register: there is no user yet, `users` has no row-level security, and
// they must not hold a connection while bcrypt runs (tens to hundreds of ms per attempt, so a
// burst of login attempts would otherwise pin the pool).
func OutsideRequestTx(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(database.WithDB(c.Request.Context(), db))
		c.Next()
	}
}

// crossSiteWrite reports a state-changing request a browser says came from another origin.
// The SPA only calls the API same-origin (Caddy and vite proxy /api), so anything else with
// the cookie attached is CSRF, including from sibling subdomains that SameSite=Lax lets through.
// Requests without the header (non-browser clients, browsers too old to send it) fall back to
// SameSite=Lax.
func crossSiteWrite(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
		return false
	}
	return true
}

// resolveTokenUser checks a signature-verified token against the user's current row.
func resolveTokenUser(ctx context.Context, claims *Claims) (models.User, error) {
	if claims.UID == 0 {
		return models.User{}, errNoUID
	}
	user, err := FindUserByID(ctx, claims.UID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.User{}, errUserGone
		}
		return models.User{}, err
	}
	if user.DisabledAt != nil {
		return models.User{}, errUserDisabled
	}
	if claims.Ver != user.TokenVersion {
		return models.User{}, errTokenRevoked
	}
	return user, nil
}

// setRequestUser puts user on the request context and makes them the request transaction's
// identity. It answers 503 and returns false if that fails.
func setRequestUser(c *gin.Context, user models.User) bool {
	if err := database.SetIdentity(c.Request.Context(), database.Identity{UserID: user.ID, IsAdmin: user.IsAdmin}); err != nil {
		rejectSession(c, err)
		return false
	}
	c.Request = c.Request.WithContext(WithUser(c.Request.Context(), User{
		ID:       user.ID,
		Username: user.Username,
		IsAdmin:  user.IsAdmin,
		Features: user.Features(),
	}))
	logx.EventFrom(c).SetUser(user.ID, user.Username, user.IsAdmin)
	// Kept for handlers that still read the gin key; new code uses UserID(ctx).
	c.Set("username", user.Username)
	return true
}

func rejectSession(c *gin.Context, reason error) {
	switch {
	case logx.ClientGone(c.Request.Context()):
		logx.From(c).Info("client gone", "event", "http.client_gone", "route", routePattern(c), "err", reason)
		c.Status(logx.StatusClientClosed)
	case errors.Is(reason, ErrInvalidToken):
		logx.EventFrom(c).Step("auth.session_rejected")
		logx.From(c).Warn("session rejected", "event", "auth.session_rejected", "route", routePattern(c), "err", reason)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired session"})
	default:
		// A database or config error is not the client's fault and must not sign them out.
		logx.EventFrom(c).Step("auth.session_unverifiable")
		logx.From(c).Error("could not verify session", "event", "auth.session_unverifiable", "route", routePattern(c), "err", reason)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Could not verify session"})
	}
	c.Abort()
}

// routePattern is the matched route (/media/:id), never the raw path: paths and queries can
// carry user data and stay out of logs.
func routePattern(c *gin.Context) string {
	if p := c.FullPath(); p != "" {
		return p
	}
	return "(no route)"
}
