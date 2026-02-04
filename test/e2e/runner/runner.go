package runner

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// Runner manages a server process
type Runner struct {
	cmd       *exec.Cmd
	port      string
	binary    string
	buildPath string
	configEnv map[string]string
}

// NewRunner creates a new server runner
func NewRunner(name string, port string) *Runner {
	return &Runner{
		port:      port,
		binary:    name,
		buildPath: filepath.Join(os.TempDir(), "mc-idp-e2e-"+name),
		configEnv: make(map[string]string),
	}
}

// SetEnv sets an environment variable for the server
func (r *Runner) SetEnv(key, value string) {
	r.configEnv[key] = value
}

// Build builds the server binary
func (r *Runner) Build() error {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", r.buildPath, fmt.Sprintf("./cmd/%s", r.binary))
	cmd.Dir = getProjectRoot()
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to build %s: %w\nOutput: %s", r.binary, err, string(output))
	}

	return nil
}

// Start starts the server process
func (r *Runner) Start(ctx context.Context) error {
	// Don't tie the server to the test context - it should run independently
	r.cmd = exec.Command(r.buildPath)
	r.cmd.Dir = getProjectRoot()

	// Build environment with custom config vars
	env := os.Environ()
	for k, v := range r.configEnv {
		env = append(env, k+"="+v)
	}
	r.cmd.Env = env

	r.cmd.Stdout = os.Stdout
	r.cmd.Stderr = os.Stderr
	r.cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	if err := r.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start %s: %w", r.binary, err)
	}

	// Wait for server to be ready
	if err := r.waitForServer(ctx); err != nil {
		_ = r.Stop()
		return err
	}

	return nil
}

// Stop stops the server process
func (r *Runner) Stop() error {
	if r.cmd == nil || r.cmd.Process == nil {
		return nil
	}

	// Kill the process group
	pgid, err := syscall.Getpgid(r.cmd.Process.Pid)
	if err == nil {
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
	} else {
		_ = r.cmd.Process.Kill()
	}

	_, _ = r.cmd.Process.Wait()
	return nil
}

// Cleanup removes the built binary
func (r *Runner) Cleanup() error {
	if r.buildPath != "" {
		return os.Remove(r.buildPath)
	}
	return nil
}

// BaseURL returns the base URL of the server
func (r *Runner) BaseURL() string {
	return fmt.Sprintf("http://127.0.0.1:%s", r.port)
}

// waitForServer waits for the server to be ready
func (r *Runner) waitForServer(ctx context.Context) error {
	address := fmt.Sprintf("127.0.0.1:%s", r.port)
	for range 100 {
		conn, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return fmt.Errorf("server %s did not start in time", r.binary)
}

// getProjectRoot finds the project root directory
func getProjectRoot() string {
	// Start from current directory and go up until we find go.mod
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root
			return "."
		}
		dir = parent
	}
}
