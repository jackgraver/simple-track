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

// OwnerHeader names the user whose data a request is about (docs/ARCHITECTURE.md "Sharing").
// Without it, or set to the signed-in user, the request is about their own data.
const OwnerHeader = "X-Owner"

// NotSharedCode is the `code` of the 403 for a request about someone else's data that the route
// or the owner's grants don't allow. A refusal by Need also names the node and the access the
// route needs.
const NotSharedCode = "not_shared"

// Owner is the other user whose data a request acts on, once Need has allowed it.
type Owner struct {
	ID       uint
	Username string
	Module   sharing.Node
	grants   map[sharing.Node]sharing.Access
}

// Access is what the owner's grants give the signed-in user on node, which may be more than the
// route needs.
func (o Owner) Access(node sharing.Node) sharing.Access {
	if node.Module() != o.Module {
		return sharing.None
	}
	return sharing.Resolve(o.grants, node)
}

type pendingOwnerKey struct{}
type ownerKey struct{}

// pendingOwner is the user X-Owner names, left by Gate for the route's Need. found is false when
// no enabled user has that id: Need then refuses it exactly as one who shared nothing, so a
// refusal never tells whether an id exists.
type pendingOwner struct {
	user  models.User
	found bool
}

// CurrentOwner returns the owner when the request acts on someone else's data.
func CurrentOwner(ctx context.Context) (Owner, bool) {
	if gc, ok := ctx.(*gin.Context); ok {
		if gc.Request == nil {
			return Owner{}, false
		}
		ctx = gc.Request.Context()
	}
	s, ok := ctx.Value(ownerKey{}).(Owner)
	return s, ok
}

// Need lets a route act on another user's data (X-Owner) when the owner's grants give the
// signed-in user at least need on node and both have the module's feature on. It then makes them
// the request's owner (database.SetOwner), so Owned and the Owner stamp use their rows;
// row-level security still checks the grants itself. A request about one's own data passes
// untouched. Routes without Need are owner-only: Gate refuses X-Owner before they run.
func Need(node sharing.Node, need sharing.Access) gin.HandlerFunc {
	mustNode(node, need)
	feature := sharing.FeatureOf(node)
	return func(c *gin.Context) {
		pending, ok := c.Request.Context().Value(pendingOwnerKey{}).(pendingOwner)
		if !ok {
			return
		}
		owner, actor := pending.user, MustUser(c)
		if !pending.found || !actor.Features.Has(feature) || !owner.Features().Has(feature) {
			refuseOwner(c, node, need)
			return
		}
		var rows []sharing.Grant
		if err := database.From(c).Where("owner_id = ? AND grantee_id = ?", owner.ID, actor.ID).Find(&rows).Error; err != nil {
			apierr.Internal(c, err)
			c.Abort()
			return
		}
		o := Owner{ID: owner.ID, Username: owner.Username, Module: node.Module(), grants: map[sharing.Node]sharing.Access{}}
		for _, g := range rows {
			o.grants[g.Node] = g.Access
		}
		if o.Access(node) < need {
			refuseOwner(c, node, need)
			return
		}
		if err := database.SetOwner(c, owner.ID); err != nil {
			apierr.Internal(c, err)
			c.Abort()
			return
		}
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), ownerKey{}, o))
	}
}

// Can reports whether the request may act with need on node: always for one's own data, else
// when the owner's grants give that much.
func Can(ctx context.Context, node sharing.Node, need sharing.Access) bool {
	mustNode(node, need)
	o, ok := CurrentOwner(ctx)
	return !ok || o.Access(node) >= need
}

// NeedMore is Need inside a handler, for a request that needs more than its route does only in
// some cases. It answers the refusal and returns false when Can doesn't.
func NeedMore(c *gin.Context, node sharing.Node, need sharing.Access) bool {
	if Can(c, node, need) {
		return true
	}
	refuseOwner(c, node, need)
	return false
}

func mustNode(node sharing.Node, need sharing.Access) {
	if _, ok := sharing.Lookup(node); !ok {
		panic("auth: unknown sharing node " + string(node))
	}
	if need != sharing.Read && need != sharing.Write {
		panic("auth: Need " + string(node) + " with access " + need.String())
	}
}

// needName is how gin names Need's handlers, to find them in a route's chain.
var needName = runtime.FuncForPC(reflect.ValueOf(Need(sharing.All[0].Node, sharing.Read)).Pointer()).Name()

// requestOwner handles X-Owner for Gate: the user it names is loaded and left for the route's
// Need. A route without Need is refused, so an owner-only route never runs on someone else's
// behalf. It answers and returns false when the request can't go on. Whether the user exists
// isn't decided here, so it can't change the answer.
func requestOwner(c *gin.Context, lookup context.Context) bool {
	raw := c.GetHeader(OwnerHeader)
	if raw == "" {
		return true
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err == nil && uint(id) == MustUser(c).ID {
		return true
	}
	if err != nil || id == 0 || !slices.Contains(c.HandlerNames(), needName) {
		refuseOwner(c, "", sharing.None)
		return false
	}
	owner, err := FindUserByID(lookup, uint(id))
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		rejectSession(c, err)
		return false
	}
	pending := pendingOwner{user: owner, found: err == nil && owner.DisabledAt == nil}
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), pendingOwnerKey{}, pending))
	return true
}

func refuseOwner(c *gin.Context, node sharing.Node, need sharing.Access) {
	logx.EventFrom(c).Step("auth.not_shared")
	body := gin.H{"error": "This isn't shared with you", "code": NotSharedCode}
	if node != "" {
		body["node"] = node
		body["access"] = need
	}
	c.AbortWithStatusJSON(http.StatusForbidden, body)
}
