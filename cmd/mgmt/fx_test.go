package main

import (
	"testing"
	"time"

	"go.uber.org/fx"
)

// TestAppWiring tests that all Fx dependencies are properly wired
func TestAppWiring(t *testing.T) {
	err := fx.ValidateApp(
		// Same providers as main.go
		Providers,
		fx.Provide(NewServer),

		// Same invocations as main.go - these define what needs to be resolved
		fx.Invoke(StartServer),
		fx.Invoke(RegisterHooks),

		fx.StartTimeout(5*time.Second),
		fx.StopTimeout(1*time.Second),
	)

	if err != nil {
		t.Fatalf("Dependency graph validation failed: %v", err)
	}

	t.Log("Dependency graph validated successfully")
}
