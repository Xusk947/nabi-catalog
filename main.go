package main

import (
	"nabi-catalog/internal/pkg"
	"nabi-catalog/internal/server"

	"go.uber.org/fx"

	_ "nabi-catalog/docs"
)

// @title           Nabi Catalog API
// @version         latest
// @description     Catalog service handles product management, including categories, products, and variants.

// @host      localhost:8002
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	fx.New(fx.Options(pkg.Module, server.Module)).Run()
}
