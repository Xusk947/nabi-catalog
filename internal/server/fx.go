package server

import (
	"nabi-catalog/internal/server/catalog"

	"go.uber.org/fx"
)

var Module = fx.Options(
	catalog.Module,
)
