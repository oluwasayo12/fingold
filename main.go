package main

import (
	"os"

	"github.com/goravel/fingold/bootstrap"
	"github.com/goravel/fingold/routes"
	"github.com/goravel/framework/facades"
)

func main() {
	// This bootstraps the framework and registers service providers
	bootstrap.Boot()

	if len(os.Args) > 1 {
		facades.Artisan().Run(os.Args, true)
		return
	}

	// Register Routes
	routes.Api()

	// Run Database Migrations
	if err := facades.Artisan().Call("migrate"); err != nil {
		facades.Log().Error("Migration Error: %v", err)
	}

	// Start the HTTP Server
	go func() {
		if err := facades.Route().Run(); err != nil {
			facades.Log().Error("Server Start Error: %v", err)
		}
	}()

	select {}
}
