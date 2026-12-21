package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// BuildRunner builds a run's generated source into a static site. Extracted
// as an interface so callers (internal/agents.PublishBundleActivity) can be
// tested against a fake instead of actually shelling out to Docker. The
// returned log is the build container's combined stdout/stderr (npm
// install + npm run build output) — returned on both success and failure
// so it can be surfaced as the "publish" agent_steps row's output, not
// just used for the error message on failure.
type BuildRunner interface {
	Build(ctx context.Context, runID uuid.UUID, files map[string]string) (built map[string]string, buildLog string, err error)
}

// Builder compiles a run's generated Next.js source into a static HTML/CSS/
// JS bundle by running `npm install && npm run build` inside a short-lived
// sibling container, launched against the host's Docker daemon via the
// mounted socket (docker-outside-of-docker — the worker itself never runs a
// Docker daemon). This is real isolation from the worker process for code
// whose package.json/build scripts are LLM output, not something to trust
// blindly.
//
// Files go in and come out via `docker cp` rather than a bind mount,
// because a path inside the worker container (e.g. from os.MkdirTemp) does
// not exist on the host, and volumes given to the host daemon are resolved
// against the HOST filesystem, not the worker's — cp works over the Docker
// API directly and sidesteps that entirely.
type Builder struct {
	cacheMu sync.Mutex
	cacheKey string
	cacheFiles map[string]string
	cacheLog string
	cacheExpires time.Time

	Image        string
	OutputDir    string // directory inside the build container holding the static export, e.g. "out" for Next.js `output: 'export'`
	Timeout      time.Duration
	MemoryLimit  string // e.g. "1g", passed to `docker create --memory`
	CPULimit     string // e.g. "1", passed to `docker create --cpus`
}

func NewBuilder() *Builder {
	return &Builder{
		Image:       "node:20-alpine",
		OutputDir:   "out",
		Timeout:     10 * time.Minute,
		MemoryLimit: "1g",
		CPULimit:    "1",
	}
}

// Build writes files into a fresh container, runs the install+build there,
// and returns the built static site's files (paths relative to OutputDir).
// Returns an error including the container's combined stdout/stderr on
// build failure, since that's the only useful diagnostic for whatever the
// LLM's generated code did wrong.
func (b *Builder) Build(ctx context.Context, runID uuid.UUID, files map[string]string) (map[string]string, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if err := validateBuildSource(files); err != nil {
		return nil, "", err
	}
	// Reuse only the immediately preceding successful build for the same
	// run and exact source/configuration. Bound retained output to 16 MiB.
	keyData, err := json.Marshal([]interface{}{runID.String(), b.Image, b.OutputDir, b.MemoryLimit, b.CPULimit, files})
	if err != nil {
		return nil, "", fmt.Errorf("encode build key: %w", err)
	}
	key := fmt.Sprintf("%x", sha256.Sum256(keyData))
	b.cacheMu.Lock()
	if !time.Now().Before(b.cacheExpires) {
		b.cacheKey = ""
		b.cacheFiles = nil
		b.cacheLog = ""
	}
	if b.cacheKey == key && b.cacheFiles != nil && time.Now().Before(b.cacheExpires) && ctx.Err() == nil {
		built := cloneBuildFiles(b.cacheFiles)
		log := b.cacheLog
		b.cacheMu.Unlock()
		return built, log, nil
	}
	b.cacheMu.Unlock()

	if _, err := exec.LookPath("docker"); err != nil {
		return nil, "", fmt.Errorf("docker CLI not available in worker image: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, b.Timeout)
	defer cancel()

	stagingDir, err := os.MkdirTemp("", "appgent-build-in-"+runID.String())
	if err != nil {
		return nil, "", fmt.Errorf("create staging dir: %w", err)
	}
	defer os.RemoveAll(stagingDir)
	if err := writeFiles(stagingDir, files); err != nil {
		return nil, "", fmt.Errorf("write staging files: %w", err)
	}

	containerName := "appgent-build-" + runID.String() + "-" + uuid.NewString()
	createArgs := []string{
		"create", "--name", containerName,
		"--memory", b.MemoryLimit,
		"--pids-limit", "256",
		"--security-opt", "no-new-privileges",
		"--cap-drop", "ALL",
		"--cpus", b.CPULimit,
		"-w", "/app",
		b.Image,
		"sh", "-c", "npm install --no-audit --no-fund --loglevel=error && npm run build",
	}
	if out, err := exec.CommandContext(ctx, "docker", createArgs...).CombinedOutput(); err != nil {
		return nil, "", fmt.Errorf("docker create: %w: %s", err, out)
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = exec.CommandContext(cleanupCtx, "docker", "rm", "-f", containerName).Run()
	}()

	// Copy the staged source tree into the container's /app before it
	// starts. The trailing "/." copies stagingDir's CONTENTS into /app,
	// not stagingDir itself as a subdirectory of /app.
	if out, err := exec.CommandContext(ctx, "docker", "cp", stagingDir+"/.", containerName+":/app").CombinedOutput(); err != nil {
		return nil, "", fmt.Errorf("docker cp in: %w: %s", err, out)
	}

	logs := &boundedBuildLog{limit: 256 * 1024}
	cmd := exec.CommandContext(ctx, "docker", "start", "-a", containerName)
	cmd.Stdout = logs
	cmd.Stderr = logs
	err = cmd.Run()
	buildLog := logs.String()
	if err != nil {
		return nil, buildLog, fmt.Errorf("build failed: %w\n%s", err, truncate(buildLog, 4000))
	}

	outputDir, err := os.MkdirTemp("", "appgent-build-out-"+runID.String())
	if err != nil {
		return nil, buildLog, fmt.Errorf("create output dir: %w", err)
	}
	defer os.RemoveAll(outputDir)

	if cpOut, err := exec.CommandContext(ctx, "docker", "cp", containerName+":/app/"+b.OutputDir+"/.", outputDir).CombinedOutput(); err != nil {
		return nil, buildLog, fmt.Errorf("docker cp out (build produced no %s/ directory — check next.config.js has output:'export'): %w: %s", b.OutputDir, err, cpOut)
	}

	built, err := readFiles(outputDir)
	if err != nil {
		return nil, buildLog, fmt.Errorf("read built files: %w", err)
	}
	if len(built) == 0 {
		return nil, buildLog, fmt.Errorf("build produced zero files in %s/", b.OutputDir)
	}
	size := len(buildLog)
	for path, content := range built {
		size += len(path) + len(content)
	}
	if size <= 16*1024*1024 && ctx.Err() == nil {
		b.cacheMu.Lock()
		b.cacheKey = key
		b.cacheFiles = cloneBuildFiles(built)
		b.cacheLog = buildLog
		b.cacheExpires = time.Now().Add(5 * time.Minute)
		b.cacheMu.Unlock()
	}
	return built, buildLog, nil
}

func cloneBuildFiles(files map[string]string) map[string]string {
	cloned := make(map[string]string, len(files))
	for path, content := range files {
		cloned[path] = content
	}
	return cloned
}

func validateBuildSource(files map[string]string) error {
	if len(files) > 2000 {
		return fmt.Errorf("too many source files")
	}
	var total int64
	for path, content := range files {
		if !fs.ValidPath(path) || path == "." || strings.Contains(path, "\\") {
			return fmt.Errorf("invalid source path: %q", path)
		}
		total += int64(len(content))
		if total > 16*1024*1024 {
			return fmt.Errorf("source exceeds size limit")
		}
	}
	return nil
}

func writeFiles(root string, files map[string]string) error {
	if err := validateBuildSource(files); err != nil {
		return err
	}
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func readFiles(root string) (map[string]string, error) {
	files := make(map[string]string)
	var total int64
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("non-regular build output: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if len(files) >= 10000 || info.Size() > 64*1024*1024-total {
			return fmt.Errorf("build output exceeds file count or size limit")
		}
		total += info.Size()
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(content)
		return nil
	})
	return files, err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + strings.TrimSpace(fmt.Sprintf("\n... (%d more bytes)", len(s)-n))
}

 // boundedBuildLog retains the tail of build diagnostics while limiting memory.
type boundedBuildLog struct {
	mu sync.Mutex
	data []byte
	limit int
}

func (l *boundedBuildLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := len(p)
	if n >= l.limit {
		l.data = append(l.data[:0], p[n-l.limit:]...)
	} else {
		if excess := len(l.data)+n-l.limit; excess > 0 {
			copy(l.data, l.data[excess:])
			l.data = l.data[:len(l.data)-excess]
		}
		l.data = append(l.data, p...)
	}
	return n, nil
}

func (l *boundedBuildLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return string(l.data)
}
