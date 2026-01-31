package main

import (
	_ "github.com/mandacode-com/mandacode-idp/docs/mgmt"
	"go.uber.org/fx"

	_ "github.com/mandacode-com/mandacode-idp/docs/mgmt"
)

// @title			MandaCode IDP Management API
// @version		1.0
// @description	Management API for MandaCode IDP
// @contact.name	API Support
// @contact.email	support@mandacode.com

func main() {
	app := fx.New(
		// Dependency providers
		Providers,

		// Server startup
		fx.Provide(NewServer),
		fx.Invoke(StartServer),

		// Lifecycle hooks
		fx.Invoke(RegisterHooks),
	)

	// Run until interrupted
	app.Run()
}
