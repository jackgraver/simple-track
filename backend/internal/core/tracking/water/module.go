package water

import (
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"
)

// Module is water tracking: part of the Diet feature, though its URLs stay under /tracking.
var Module = module.Module{Prefix: "/tracking/water", Feature: features.Diet, Register: RegisterWaterRoutes}
