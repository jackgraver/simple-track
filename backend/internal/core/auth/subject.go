package auth

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"runtime"
	"slices"
	"strconv"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SubjectHeader names the user whose data a request is about (docs/ARCHITECTURE.md "Sharing").
// Without it, or set to the signed-in user, the request is about their own data.
const SubjectHeader = "X-Subject"

// NotSharedCode is the `code` of the 403 for a request about someone else's data that the route
// or the owner's grant doesn't allow. A refusal by Need also names the module and the level the
// route needs.
const NotSharedCode = "not_shared"

// Subject is the user whose data a request acts on, once Need has allowed it.
type Subject struct {
	ID       uint
	Username string
	Module   sharing.ModuleKey
	// Level is what the owner granted, which may be more than the route needs.
	Level sharing.Level
}

type pendingSubjectKey struct{}
type subjectKey struct{}

// CurrentSubject returns the request's subject when it acts on someone else's data.
func CurrentSubject(ctx context.Context) (Subject, bool) {
	if gc, ok := ctx.(*gin.Context); ok {
		if gc.Request == nil {
			return Subject{}, false
		}
		ctx = gc.Request.Context()
	}
	s, ok := ctx.Value(subjectKey{}).(Subject)
	return s, ok
}

// Need lets a route act on another user's data (X-Subject) when the owner granted the signed-in
// user at least level in module and both have the module's feature on. It then makes the subject
// the request's owner (database.SetSubject), so Owned and the Owner stamp use their rows;
// row-level security still checks the grant itself. A request about one's own data passes
// untouched. Routes without Need are owner-only: Gate refuses a subject before they run.
func Need(module sharing.ModuleKey, level string) gin.HandlerFunc {
	m, need := mustLevel(module, level)
	return func(c *gin.Context) {
		owner, ok := c.Request.Context().Value(pendingSubjectKey{}).(models.User)
		if !ok {
			return
		}
		actor := MustUser(c)
		if !actor.Features.Has(m.Feature) || !owner.Features().Has(m.Feature) {
			refuseSubject(c, &m, need)
			return
		}
		var granted sharing.Level
		err := database.From(c).Raw(`SELECT level FROM access_grants WHERE owner_id = ? AND grantee_id = ? AND module = ?`,
			owner.ID, actor.ID, module).Scan(&granted).Error
		if err != nil {
			apierr.Internal(c, err)
			c.Abort()
			return
		}
		if granted < need {
			refuseSubject(c, &m, need)
			return
		}
		if err := database.SetSubject(c, owner.ID); err != nil {
			apierr.Internal(c, err)
			c.Abort()
			return
		}
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), subjectKey{},
			Subject{ID: owner.ID, Username: owner.Username, Module: module, Level: granted}))
	}
}

// Allows reports whether the request may act at level in module: always for one's own data,
// else when the subject's grant is for module and at least level.
func Allows(ctx context.Context, module sharing.ModuleKey, level string) bool {
	_, need := mustLevel(module, level)
	s, ok := CurrentSubject(ctx)
	return !ok || (s.Module == module && s.Level >= need)
}

// Require is Need inside a handler, for a request that needs more than its route does only in
// some cases. It answers the refusal and returns false when Allows doesn't.
func Require(c *gin.Context, module sharing.ModuleKey, level string) bool {
	if Allows(c, module, level) {
		return true
	}
	m, need := mustLevel(module, level)
	refuseSubject(c, &m, need)
	return false
}

func mustLevel(module sharing.ModuleKey, level string) (sharing.Module, sharing.Level) {
	m, ok := sharing.Lookup(module)
	if !ok {
		panic("auth: unknown module " + string(module))
	}
	need, ok := m.Level(level)
	if !ok {
		panic("auth: module " + string(module) + " has no level " + level)
	}
	return m, need
}

// needName is how gin names Need's handlers, to find them in a route's chain.
var needName = runtime.FuncForPC(reflect.ValueOf(Need(sharing.All[0].Key, sharing.All[0].Levels[0])).Pointer()).Name()

// requestSubject handles X-Subject for Gate: the user it names is loaded and left for the route's
// Need. A route without Need is refused, so an owner-only route never runs on someone else's
// behalf. It answers and returns false when the request can't go on.
func requestSubject(c *gin.Context, lookup context.Context) bool {
	raw := c.GetHeader(SubjectHeader)
	if raw == "" {
		return true
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err == nil && uint(id) == MustUser(c).ID {
		return true
	}
	if err != nil || id == 0 || !slices.Contains(c.HandlerNames(), needName) {
		refuseSubject(c, nil, sharing.None)
		return false
	}
	owner, err := FindUserByID(lookup, uint(id))
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		refuseSubject(c, nil, sharing.None)
		return false
	case err != nil:
		rejectSession(c, err)
		return false
	case owner.DisabledAt != nil:
		refuseSubject(c, nil, sharing.None)
		return false
	}
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), pendingSubjectKey{}, owner))
	return true
}

func refuseSubject(c *gin.Context, m *sharing.Module, need sharing.Level) {
	logx.EventFrom(c).Step("auth.not_shared")
	body := gin.H{"error": "This isn't shared with you", "code": NotSharedCode}
	if m != nil {
		body["module"] = m.Key
		body["level"] = m.Levels[need-1]
	}
	c.AbortWithStatusJSON(http.StatusForbidden, body)
}
