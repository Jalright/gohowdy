package rubberstamp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Enabled      bool
	PrintAttempt bool
	Stamps       []string
	ScriptsDir   string
}

type Context struct {
	Username    string
	Certainty   float64
	FrameCount  int
	AttemptTime time.Time
}

type Result struct {
	Name   string
	Passed bool
	Output string
}

func RunAll(cfg *Config, ctx *Context) []Result {
	if !cfg.Enabled {
		return nil
	}

	var results []Result

	builtinStamps := cfg.Stamps
	if len(builtinStamps) == 0 {
		builtinStamps = []string{"counter", "timer"}
	}

	env := os.Environ()
	env = append(env, fmt.Sprintf("HOWDY_USERNAME=%s", ctx.Username))
	env = append(env, fmt.Sprintf("HOWDY_CERTAINTY=%.4f", ctx.Certainty))
	env = append(env, fmt.Sprintf("HOWDY_FRAME_COUNT=%d", ctx.FrameCount))
	env = append(env, fmt.Sprintf("HOWDY_TIME=%d", ctx.AttemptTime.Unix()))

	for _, name := range builtinStamps {
		result := runBuiltin(name, ctx)
		results = append(results, result)
		if !result.Passed {
			return results
		}
	}

	if cfg.ScriptsDir != "" {
		entries, err := os.ReadDir(cfg.ScriptsDir)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() || !isExecutable(entry) {
					continue
				}
				path := filepath.Join(cfg.ScriptsDir, entry.Name())
				result := runScript(path, env)
				results = append(results, result)
				if !result.Passed {
					return results
				}
			}
		}
	}

	return results
}

func runBuiltin(name string, ctx *Context) Result {
	switch name {
	case "counter":
		return runCounter(ctx)
	case "timer":
		return runTimer(ctx)
	default:
		return Result{Name: name, Passed: true}
	}
}

func runCounter(ctx *Context) Result {
	return Result{
		Name:   "counter",
		Passed: ctx.FrameCount > 5,
		Output: fmt.Sprintf("%d frames", ctx.FrameCount),
	}
}

func runTimer(ctx *Context) Result {
	elapsed := time.Since(ctx.AttemptTime)
	return Result{
		Name:   "timer",
		Passed: elapsed < 30*time.Second,
		Output: fmt.Sprintf("%.1fs", elapsed.Seconds()),
	}
}

func runScript(path string, env []string) Result {
	cmd := exec.Command(path)
	cmd.Env = env
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return Result{
				Name:   filepath.Base(path),
				Passed: exitErr.ExitCode() == 0,
				Output: string(exitErr.Stderr),
			}
		}
		return Result{
			Name:   filepath.Base(path),
			Passed: false,
			Output: err.Error(),
		}
	}
	return Result{
		Name:   filepath.Base(path),
		Passed: true,
		Output: strings.TrimSpace(string(output)),
	}
}

func isExecutable(entry os.DirEntry) bool {
	info, err := entry.Info()
	if err != nil {
		return false
	}
	return info.Mode()&0111 != 0
}
