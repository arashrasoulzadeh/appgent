package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"os"
	"fmt"
	"strings"
	"path/filepath"
	"testing"
)

func TestBuildRejectsInvalidSourcePaths(t *testing.T) {
	for _, path := range []string{"../escape", "/absolute", "a/../b", ".", "", "a\\b", "a//b"} {
		t.Run(path, func(t *testing.T) {
			if err := writeFiles(t.TempDir(), map[string]string{path: "bad"}); err == nil {
				t.Fatalf("accepted invalid path %q", path)
			}
		})
	}
}

func TestBuildSourceRoundTrip(t *testing.T) {
	root := t.TempDir()
	if err := writeFiles(root, map[string]string{"src/app/page.tsx": "hello"}); err != nil {
		t.Fatal(err)
	}
	files, err := readFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if files["src/app/page.tsx"] != "hello" {
		t.Fatalf("unexpected files: %v", files)
	}
}

func TestBuildRejectsSymlinkOutput(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := readFiles(root); err == nil {
		t.Fatal("accepted symlink output")
	}
}

func TestBuildCacheCopyIsolation(t *testing.T) {
	original := map[string]string{"index.html": "original"}
	copied := cloneBuildFiles(original)
	copied["index.html"] = "modified"
	if original["index.html"] != "original" {
		t.Fatal("cache copy shares mutable map")
	}
}

func TestBuildRejectsOversizedSource(t *testing.T) {
	if err := writeFiles(t.TempDir(), map[string]string{"large": strings.Repeat("x", 16*1024*1024+1)}); err == nil {
		t.Fatal("accepted oversized source")
	}
}

func TestBuildRejectsTooManySourceFiles(t *testing.T) {
	files := make(map[string]string)
	for i := 0; i < 2001; i++ {
		files[fmt.Sprintf("file-%d", i)] = ""
	}
	if err := writeFiles(t.TempDir(), files); err == nil {
		t.Fatal("accepted too many source files")
	}
}

func TestBuildRejectsOversizedOutput(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "large")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 64*1024*1024+1); err != nil {
		t.Fatal(err)
	}
	if _, err := readFiles(root); err == nil {
		t.Fatal("accepted oversized output")
	}
}

func TestBuildCacheHitWithoutDocker(t *testing.T) {
	b := NewBuilder()
	runID := uuid.New()
	files := map[string]string{"package.json": "{}"}
	data, err := json.Marshal([]interface{}{runID.String(), b.Image, b.OutputDir, b.MemoryLimit, b.CPULimit, files})
	if err != nil {
		t.Fatal(err)
	}
	b.cacheKey = fmt.Sprintf("%x", sha256.Sum256(data))
	b.cacheFiles = map[string]string{"index.html": "cached"}
	b.cacheExpires = time.Now().Add(time.Minute)
	t.Setenv("PATH", t.TempDir())
	got, _, err := b.Build(context.Background(), runID, files)
	if err != nil || got["index.html"] != "cached" {
		t.Fatalf("expected cache hit: %v, %v", got, err)
	}
	got["index.html"] = "modified"
	if b.cacheFiles["index.html"] != "cached" {
		t.Fatal("returned cache map is mutable")
	}
	if _, _, err := b.Build(context.Background(), uuid.New(), files); err == nil {
		t.Fatal("cache reused across runs")
	}
	if _, _, err := b.Build(context.Background(), runID, map[string]string{"package.json": "{ }"}); err == nil {
		t.Fatal("cache reused after source change")
	}
	b.cacheExpires = time.Now().Add(-time.Second)
	if _, _, err := b.Build(context.Background(), runID, files); err == nil {
		t.Fatal("expired cache reused")
	}
}

func TestBuildCancelledBeforeWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := NewBuilder().Build(ctx, uuid.New(), nil); err != context.Canceled {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestBoundedBuildLog(t *testing.T) {
	log := &boundedBuildLog{limit: 8}
	for _, chunk := range []string{"abc", "defghi", "0123456789", "xyz"} {
		n, err := log.Write([]byte(chunk))
		if err != nil || n != len(chunk) {
			t.Fatalf("unexpected write: %d, %v", n, err)
		}
		if len(log.String()) > 8 {
			t.Fatal("log exceeded limit")
		}
	}
	if got := log.String(); got != "56789xyz" {
		t.Fatalf("unexpected log tail: %q", got)
	}
}
