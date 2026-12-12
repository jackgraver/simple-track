// Package module mounts the API modules listed in cmd/server's CreateFeatures. Register only ever
// gets a group already behind its feature's gate, so a module can't add an ungated route.
package module

import (
	"fmt"
	"strings"

	"be-simpletracker/internal/features"

	"github.com/gin-gonic/gin"
)

type Module struct {
	Prefix string
	// Feature gates every route; features.Core for always-on.
	Feature  features.Key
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
