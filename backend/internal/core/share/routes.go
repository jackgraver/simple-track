package share

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/events"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

func Register(g *gin.RouterGroup) {
	g.GET("/people", getPeople)
	g.GET("/grants", getGrants)
	g.PUT("/grants", putGrant)
	gr := g.Group("/grocery")
	{
		gr.GET("", getGrocery)
		gr.POST("/invites", postInvite)
		gr.POST("/invites/:list_id/accept", postAccept)
		gr.DELETE("/invites/:list_id", deleteInvite)
		gr.DELETE("/members/:user_id", deleteMember)
		gr.POST("/leave", events.Publishes(events.Grocery), postLeave)
	}
}

func getPeople(c *gin.Context) {
	people, err := People(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, people)
}

func getGrants(c *gin.Context) {
	grants, err := ListGrants(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, grants)
}

type grantBody struct {
	GranteeID uint         `json:"grantee_id" binding:"required"`
	Node      sharing.Node `json:"node" binding:"required"`
	// Access is read, write or inherit (SetGrant).
	Access string `json:"access" binding:"required"`
}

func putGrant(c *gin.Context) {
	var body grantBody
	if !bind.JSON(c, &body) {
		return
	}
	if err := SetGrant(c.Request.Context(), body.GranteeID, body.Node, body.Access); err != nil {
		apierr.Respond(c, err)
		return
	}
	getGrants(c)
}

func getGrocery(c *gin.Context) {
	g, err := GetGrocery(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, g)
}

func groceryAction(c *gin.Context, err error) {
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	getGrocery(c)
}

type inviteBody struct {
	UserID uint `json:"user_id" binding:"required"`
}

func postInvite(c *gin.Context) {
	var body inviteBody
	if !bind.JSON(c, &body) {
		return
	}
	groceryAction(c, Invite(c.Request.Context(), body.UserID))
}

func postAccept(c *gin.Context) {
	id, ok := bind.ID(c, "list_id")
	if !ok {
		return
	}
	groceryAction(c, Accept(c.Request.Context(), id))
}

func deleteInvite(c *gin.Context) {
	id, ok := bind.ID(c, "list_id")
	if !ok {
		return
	}
	groceryAction(c, Decline(c.Request.Context(), id))
}

func deleteMember(c *gin.Context) {
	id, ok := bind.ID(c, "user_id")
	if !ok {
		return
	}
	groceryAction(c, CancelInvite(c.Request.Context(), id))
}

func postLeave(c *gin.Context) {
	groceryAction(c, Leave(c.Request.Context()))
}
