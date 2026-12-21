package sandbox

import (
	"os"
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
