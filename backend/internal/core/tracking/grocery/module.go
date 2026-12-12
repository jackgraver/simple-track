package grocery

import (
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"
)

var Module = module.Module{Prefix: "/tracking/grocery", Feature: features.Grocery, Register: RegisterGroceryRoutes}
