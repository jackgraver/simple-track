package auth

import (
	"net/http"

	"be-simpletracker/internal/env"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.Engine, db *gorm.DB) {
	group := router.Group("/")
	registerEnabled := !env.IsProduction() && env.StringOr("REGISTER_ENABLED", "false") == "true"
	service := NewAuthService(GenerateToken)
	secret := []byte(env.OptionalString("JWT_SECRET"))
	loginProtection := NewLoginProtection(LoginProtectionConfigFromEnv(), newPostgresLimiterStore("login", secret), nil)
	// Setup links and password changes have their own limiter, so their attempts never use up a
	// source's sign-in budget (family members share one home IP).
	accountProtection := NewLoginProtection(LoginProtectionConfigFromEnv(), newPostgresLimiterStore("account", secret), nil)
	cookie := CookieConfig{
		Name:     AuthTokenCookieName,
		MaxAge:   CookieMaxAgeSeconds(),
		Secure:   CookieSecure(),
		SameSite: CookieSameSite(),
	}

	auth := group.Group("/auth")
	{
		if registerEnabled {
			auth.POST("/register", OutsideRequestTx(db), func(c *gin.Context) {
				register(c, service, cookie)
			})
		}
		auth.POST("/login", OutsideRequestTx(db), func(c *gin.Context) {
			login(c, service, cookie, loginProtection)
		})
		auth.POST("/logout", func(c *gin.Context) {
			logout(c, cookie)
		})
		auth.GET("/me", AuthMiddleware(db), func(c *gin.Context) {
			getCurrentUser(c, service, MustUser(c).ID)
		})
		auth.PATCH("/me", AuthMiddleware(db), func(c *gin.Context) {
			updateCurrentUser(c, service, MustUser(c).ID)
		})
		auth.POST("/password", AuthMiddleware(db), func(c *gin.Context) {
			changePassword(c, service, cookie, accountProtection, actor(c))
		})
		// Setup links: no session yet. They run in the request transaction (the token's row is
		// visible only through app.setup_token_hash) and hash the new password before it begins.
		auth.POST("/setup/inspect", func(c *gin.Context) {
			inspectSetupLink(c, service)
		})
		auth.POST("/setup", func(c *gin.Context) {
			completeSetup(c, service, cookie, accountProtection)
		})
	}

	admin := group.Group("/admin", AuthMiddleware(db), RequireAdmin)
	{
		admin.GET("/users", func(c *gin.Context) { listUsers(c, service) })
		admin.POST("/users", func(c *gin.Context) { createUser(c, service, actor(c)) })
		admin.POST("/users/:id/setup-link", func(c *gin.Context) { createSetupLink(c, service, actor(c)) })
		admin.POST("/users/:id/disable", func(c *gin.Context) { setUserDisabled(c, service, actor(c), true) })
		admin.POST("/users/:id/enable", func(c *gin.Context) { setUserDisabled(c, service, actor(c), false) })
		admin.PUT("/users/:id/features/:feature", func(c *gin.Context) { setUserFeature(c, service, actor(c)) })
		admin.GET("/auth-events", func(c *gin.Context) { listAuthEvents(c, service) })
	}
}

// actor is the signed-in user and client IP, for the audit log.
func actor(c *gin.Context) Actor {
	return Actor{UserID: MustUser(c).ID, ClientIP: c.ClientIP()}
}

// RequireAdmin answers 403 unless the signed-in user is the admin. Use after AuthMiddleware.
func RequireAdmin(c *gin.Context) {
	if user, ok := CurrentUser(c); !ok || !user.IsAdmin {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin only"})
		return
	}
	c.Next()
}
