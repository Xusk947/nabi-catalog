package pkg

import (
	"nabi-catalog/internal/pkg/config"
	"nabi-catalog/internal/pkg/database"
	"nabi-catalog/internal/pkg/jwt"
	"nabi-catalog/internal/pkg/logger"
	"nabi-catalog/internal/pkg/middleware"
	"nabi-catalog/internal/pkg/server"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

var Module = fx.Options(
	config.Module,
	logger.Module,
	fx.WithLogger(func(log *zap.Logger, cfg *config.Config) fxevent.Logger {
		if cfg.Server.Production {
			return &fxevent.ZapLogger{Logger: log.Named("fx").WithOptions(zap.IncreaseLevel(zap.ErrorLevel))}
		}
		return &fxevent.ZapLogger{Logger: log.Named("fx")}
	}),
	database.Module,
	jwt.Module,
	server.Module,
	middleware.Module,
)
