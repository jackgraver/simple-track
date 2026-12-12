package money

import (
	"be-simpletracker/internal/core/money/controller"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"
)

var Module = module.Module{Prefix: "/money", Feature: features.Finances, Register: controller.RegisterRoutes}
