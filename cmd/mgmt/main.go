package main

import (
	"go.uber.org/fx"
)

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
