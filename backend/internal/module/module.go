// Package module is how an API module is mounted: each one declares its URL prefix and the feature
// it belongs to, and Mount puts every route it registers behind that feature's gate. A module only
// ever gets a group that is already gated, so it can't add a route without its feature.
package module

import (
	"fmt"
	"strings"

	"be-simpletracker/internal/features"

	"github.com/gin-gonic/gin"
)

type Module struct {
	// Prefix is the URL prefix of every route, e.g. "/diet". Prefixes may nest ("/tracking" and
	// "/tracking/water") as long as no two modules register the same route.
	Prefix string
	// Feature gates every route; features.Core for always-on.
	Feature features.Key
	// Register adds the module's routes to g, which is mounted at Prefix behind the gate.
	Register func(g *gin.RouterGroup)
}

// Mount registers each module under its prefix behind gate(module.Feature).
func Mount(router gin.IRouter, gate func(features.Key) gin.HandlerFunc, modules ...Module) {
	seen := map[string]bool{}
	for _, m := range modules {
		if !strings.HasPrefix(m.Prefix, "/") || m.Register == nil {
			panic(fmt.Sprintf("module.Mount: module %q needs a /prefix and Register", m.Prefix))
		}
		if seen[m.Prefix] {
			panic(fmt.Sprintf("module.Mount: two modules at %q", m.Prefix))
		}
		seen[m.Prefix] = true
		m.Register(router.Group(m.Prefix, gate(m.Feature)))
	}
}
