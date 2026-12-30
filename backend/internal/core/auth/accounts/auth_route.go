package accounts

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/userday"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CookieConfig struct {
	Name     string
	MaxAge   int
	Secure   bool
	SameSite http.SameSite
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,max=128"`
	Password string `json:"password" binding:"required,max=256"`
	Email    string `json:"email" binding:"max=254"`
}

func register(c *gin.Context, service *AuthService, cookie CookieConfig) {
	setAuthResponseHeaders(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	result, err := service.Register(c.Request.Context(), RegisterInput{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidUsername), errors.Is(err, ErrPasswordTooShort), errors.Is(err, ErrPasswordTooLong):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, ErrUsernameExists):
			c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
		case errors.Is(err, ErrPasswordHash):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		case errors.Is(err, ErrUserCreation):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		case errors.Is(err, ErrTokenGeneration):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	setAuthCookie(c, cookie, result.Token)
	c.JSON(http.StatusCreated, newAuthResponse(result.User))
}

type AuthResponse struct {
	User        models.User `json:"user"`
	Username    string      `json:"username"`
	Environment string      `json:"environment"`
	// Features are the user's enabled features (features.Key), for the SPA to hide what the
	// server would refuse anyway.
	Features []features.Key `json:"features"`
	// Timezone decides the user's day (userday.Zone). Only /auth/me sends it: the other responses
	// are written before there is a session to read the setting with.
	Timezone string `json:"timezone,omitempty"`
}

func newAuthResponse(user models.User) AuthResponse {
	return AuthResponse{User: user, Username: user.Username, Environment: currentEnvironment(), Features: user.Features().List()}
}

// LoginRequest: max lengths only bound the body; a password over 72 bytes simply fails
// (PasswordMaxBytes).
type LoginRequest struct {
	Username string `json:"username" binding:"required,max=128"`
	Password string `json:"password" binding:"required,max=256"`
}

func login(c *gin.Context, service *AuthService, cookie CookieConfig, protection *auth.LoginProtection) {
	setAuthResponseHeaders(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid login request"})
		return
	}

	clientIP := c.ClientIP()
	// Whether the username exists is only looked up when something is logged, and only the
	// existing names are logged verbatim.
	logAttempt := func(outcome string) {
		_, err := auth.FindUserByUsername(c.Request.Context(), req.Username)
		protection.LogAttempt(c.Request.Context(), outcome, clientIP, req.Username, err == nil)
	}
	decision, err := protection.Allow(c.Request.Context(), clientIP, req.Username)
	if err != nil {
		logx.From(c).Error("login limiter failed", "event", "auth.login_limiter_failed", "err", err)
		logAttempt("server_error")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	if !decision.Allowed {
		if decision.LogRejection {
			outcome := "rate_limited"
			if decision.Reason == "credential_spray" {
				outcome = "credential_spray_blocked"
			}
			logAttempt(outcome)
			auth.RecordRejection(c.Request.Context(), models.AuthEvent{Event: models.EventLoginRateLimited, ClientIP: clientIP, Detail: decision.Reason})
		}
		respondLoginRateLimited(c, decision.RetryAfter)
		return
	}

	if !waitBackoff(c, protection, decision) {
		return
	}
	result, err := service.Login(c.Request.Context(), LoginInput{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			logx.EventFrom(c).Step("login.failed")
			recordLoginFailure(c, clientIP, err)
			sprayDecision, err := protection.RecordFailure(c.Request.Context(), clientIP, req.Username)
			if err != nil {
				// The attempt was already counted by Allow; only its spray tracking is lost.
				logx.From(c).Error("login limiter failed", "event", "auth.login_limiter_failed", "err", err)
			}
			if err == nil && !sprayDecision.Allowed {
				if sprayDecision.LogRejection {
					logAttempt("credential_spray_blocked")
				}
				respondLoginRateLimited(c, sprayDecision.RetryAfter)
				return
			}
			logAttempt("invalid_credentials")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		case errors.Is(err, ErrTokenGeneration):
			logAttempt("server_error")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		default:
			logAttempt("server_error")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	if err := auth.RecordEvent(c.Request.Context(), models.AuthEvent{Event: models.EventLoginOK, UserID: &result.User.ID, ClientIP: clientIP}); err != nil {
		logx.From(c).Error("login audit failed", "event", "auth.login_audit_failed", "err", err)
	}
	logx.EventFrom(c).Step("login.ok")
	setAuthCookie(c, cookie, result.Token)
	if err := protection.RecordSuccess(c.Request.Context(), clientIP, result.User.Username); err != nil {
		logx.From(c).Error("login limiter failed", "event", "auth.login_limiter_failed", "err", err)
	}
	protection.LogAttempt(c.Request.Context(), "success", clientIP, result.User.Username, true)
	c.JSON(http.StatusOK, newAuthResponse(result.User))
}

// recordLoginFailure audits a failed login: the account if the username exists, never the
// attempted name.
func recordLoginFailure(c *gin.Context, clientIP string, err error) {
	ev := models.AuthEvent{Event: models.EventLoginFailed, ClientIP: clientIP, Detail: "wrong_password"}
	var failure *LoginFailure
	if errors.As(err, &failure) {
		ev.Detail = failure.Reason
		if failure.UserID != 0 {
			id := failure.UserID
			ev.UserID = &id
		}
	}
	auth.RecordRejection(c.Request.Context(), ev)
}

func getCurrentUser(c *gin.Context, service *AuthService, userID uint) {
	setAuthResponseHeaders(c)
	user, err := service.CurrentUser(c.Request.Context(), userID)
	if err != nil {
		respondUserLookupError(c, err)
		return
	}
	zone, err := userday.Zone(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	res := newAuthResponse(user)
	res.Timezone = zone.String()
	c.JSON(http.StatusOK, res)
}

// updateProfileRequest: send any of the fields; each one present is updated.
type updateProfileRequest struct {
	BirthYear    *int    `json:"birth_year"`
	ProfileColor *string `json:"profile_color"`
}

func updateCurrentUser(c *gin.Context, service *AuthService, userID uint) {
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if req.BirthYear == nil && req.ProfileColor == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "birth_year or profile_color is required"})
		return
	}
	var user models.User
	if req.BirthYear != nil {
		var err error
		user, err = service.UpdateBirthYear(c.Request.Context(), userID, *req.BirthYear)
		if errors.Is(err, ErrInvalidBirthYear) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err != nil {
			respondUserLookupError(c, err)
			return
		}
	}
	if req.ProfileColor != nil {
		var err error
		user, err = service.UpdateProfileColor(c.Request.Context(), userID, *req.ProfileColor)
		if errors.Is(err, ErrInvalidProfileColor) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err != nil {
			respondUserLookupError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

// respondUserLookupError: the user vanished after the middleware checked it (404), or the
// database failed (503, so the client doesn't treat it as signed out).
func respondUserLookupError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Could not load user"})
}

func logout(c *gin.Context, cookie CookieConfig) {
	c.SetSameSite(cookie.SameSite)
	c.SetCookie(cookie.Name, "", -1, "/", "", cookie.Secure, true)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func setAuthCookie(c *gin.Context, cookie CookieConfig, token string) {
	c.SetSameSite(cookie.SameSite)
	c.SetCookie(cookie.Name, token, cookie.MaxAge, "/", "", cookie.Secure, true)
}

func setAuthResponseHeaders(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
}

func respondLoginRateLimited(c *gin.Context, retryAfter time.Duration) {
	retryAfterSeconds := int((retryAfter + time.Second - 1) / time.Second)
	if retryAfterSeconds < 1 {
		retryAfterSeconds = 1
	}
	c.Header("Retry-After", strconv.Itoa(retryAfterSeconds))
	c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many login attempts. Try again later"})
}

func currentEnvironment() string {
	return env.StringOr("APP_ENV", env.StringOr("GO_ENV", "development"))
}
