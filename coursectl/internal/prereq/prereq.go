// Package prereq checks that the tools required by the course are
// installed: Git, Go, and uv (spec section 5.4). uv provisions the harness's
// Python from the platform project's requires-python, so no Python is
// required on PATH.
package prereq

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Tool describes one required tool and how to query its version.
type Tool struct {
	// Name is the display name, e.g. "python".
	Name string
	// Candidates are executable names tried in order, e.g. python3 then python.
	Candidates []string
	// VersionArgs are the arguments that print the tool's version.
	VersionArgs []string
}

// DefaultTools returns the local toolchain required by the course.
func DefaultTools() []Tool {
	return []Tool{
		{Name: "git", Candidates: []string{"git"}, VersionArgs: []string{"--version"}},
		{Name: "go", Candidates: []string{"go"}, VersionArgs: []string{"version"}},
		{Name: "uv", Candidates: []string{"uv"}, VersionArgs: []string{"--version"}},
	}
}

// Result is the outcome of checking one tool.
type Result struct {
	Name    string
	Path    string
	Version string
	Err     error
}

// OK reports whether the tool was found and its version read.
func (r Result) OK() bool { return r.Err == nil }

// Checker locates tools on PATH and reads their versions. Both function
// fields are injectable so tests do not depend on tools installed on the
// host; nil fields fall back to the real implementations.
type Checker struct {
	// LookPath resolves an executable name to a path. Defaults to exec.LookPath.
	LookPath func(name string) (string, error)
	// RunVersion runs path with args and returns its combined output.
	// Defaults to executing the command.
	RunVersion func(ctx context.Context, path string, args ...string) (string, error)
}

// Check checks every tool and returns one result per tool, in order.
func (c *Checker) Check(ctx context.Context, tools []Tool) []Result {
	results := make([]Result, 0, len(tools))
	for _, t := range tools {
		results = append(results, c.checkOne(ctx, t))
	}
	return results
}

func (c *Checker) checkOne(ctx context.Context, t Tool) Result {
	res := Result{Name: t.Name}
	for _, cand := range t.Candidates {
		path, err := c.lookPath(cand)
		if err != nil {
			continue
		}
		res.Path = path
		out, err := c.runVersion(ctx, path, t.VersionArgs...)
		if err != nil {
			res.Err = fmt.Errorf("reading %s version: %w", t.Name, err)
			return res
		}
		res.Version = firstLine(out)
		return res
	}
	res.Err = fmt.Errorf("%s not found on PATH (tried: %s)", t.Name, strings.Join(t.Candidates, ", "))
	return res
}

// HarnessPython reports the interpreter uv would use for the project in dir,
// honoring its requires-python. An error here is informational for callers:
// when no matching interpreter is installed yet, 'uv sync' downloads one.
func (c *Checker) HarnessPython(ctx context.Context, dir string) Result {
	res := Result{Name: "python"}
	uv, err := c.lookPath("uv")
	if err != nil {
		res.Err = fmt.Errorf("uv not found on PATH: %w", err)
		return res
	}
	path, err := c.runVersion(ctx, uv, "python", "find", "--directory", dir)
	if err != nil {
		res.Err = fmt.Errorf("finding the harness Python with uv: %w", err)
		return res
	}
	version, err := c.runVersion(ctx, uv, "python", "find", "--directory", dir, "--show-version")
	if err != nil {
		res.Err = fmt.Errorf("reading the harness Python version with uv: %w", err)
		return res
	}
	res.Path = firstLine(path)
	res.Version = "Python " + firstLine(version)
	return res
}

func (c *Checker) lookPath(name string) (string, error) {
	if c.LookPath != nil {
		return c.LookPath(name)
	}
	return exec.LookPath(name)
}

func (c *Checker) runVersion(ctx context.Context, path string, args ...string) (string, error) {
	if c.RunVersion != nil {
		return c.RunVersion(ctx, path, args...)
	}
	// Stdout only, so warnings on stderr (uv prints deprecation notices there)
	// never displace the version line; stderr is kept for the error.
	out, err := exec.CommandContext(ctx, path, args...).Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok && len(exitErr.Stderr) > 0 {
			return "", fmt.Errorf("running %s %s: %w: %s", path, strings.Join(args, " "), err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", fmt.Errorf("running %s %s: %w", path, strings.Join(args, " "), err)
	}
	return string(out), nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
