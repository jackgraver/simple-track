package events_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"be-simpletracker/internal/core/diet/grocery"
	"be-simpletracker/internal/core/share"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/events"

	"github.com/gin-gonic/gin"
)

func TestGroceryChanges_reachListMembers(t *testing.T) {
	h := twousers.New(t)
	eventHub := events.NewEventHub()
	api := h.Router(func(g *gin.RouterGroup) {
		g.Use(events.Middleware(eventHub))
		grocery.Register(g.Group("/grocery"))
		share.Register(g.Group("/sharing"))
	})
	takes := map[string]func() []string{}
	for _, u := range []twousers.User{h.Alice, h.Bob} {
		take, err := eventHub.Subscribe(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		takes[u.Username] = take
	}
	told := func(what string, want ...twousers.User) {
		t.Helper()
		for _, u := range []twousers.User{h.Alice, h.Bob} {
			got := slices.Equal(takes[u.Username](), []string{"grocery"})
			if expected := slices.Contains(want, u); got != expected {
				t.Errorf("%s: %s told %v, want %v", what, u.Username, got, expected)
			}
		}
	}
	add := func(u twousers.User, name string, status int) {
		t.Helper()
		api.Do(u, http.MethodPost, "/grocery/items", map[string]any{"name": name}).Status(t, status)
	}

	add(h.Alice, "Milk", http.StatusOK)
	told("add before sharing", h.Alice)

	api.Do(h.Alice, http.MethodPost, "/sharing/grocery/invites", map[string]any{"user_id": h.Bob.ID})
	var membership struct{ Invites []struct{ ID uint } }
	api.Do(h.Bob, http.MethodGet, "/sharing/grocery", nil).Status(t, http.StatusOK).JSON(t, &membership)
	if len(membership.Invites) != 1 {
		t.Fatalf("Bob's invites: %+v", membership)
	}
	accepted := api.Do(h.Bob, http.MethodPost, fmt.Sprintf("/sharing/grocery/invites/%d/accept", membership.Invites[0].ID), nil)
	if accepted.Code >= http.StatusBadRequest {
		t.Fatalf("accept: %d %s", accepted.Code, accepted.Body)
	}
	told("accept", h.Alice, h.Bob)

	add(h.Bob, "Eggs", http.StatusOK)
	told("add on the shared list", h.Alice, h.Bob)
	add(h.Bob, " ", http.StatusBadRequest)
	told("refused add")
	api.Do(h.Bob, http.MethodGet, "/grocery/items", nil).Status(t, http.StatusOK)
	told("read")

	api.Do(h.Bob, http.MethodPost, "/sharing/grocery/leave", nil)
	told("leave", h.Alice, h.Bob)
	add(h.Bob, "Bread", http.StatusOK)
	told("add after leaving", h.Bob)
}
