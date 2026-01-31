package main

import (
	_ "github.com/mandacode-com/mandacode-idp/docs/auth"
	"go.uber.org/fx"

	_ "github.com/mandacode-com/mandacode-idp/docs/mgmt"
)

// @title			MandaCode IDP Auth API
// @version		1.0
// @description	Authentication API for MandaCode IDP
// @contact.name	API Support
// @contact.email	sauce@mandacode.com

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
