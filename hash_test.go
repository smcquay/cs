package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRecursiveHash(t *testing.T) {
	dir := t.TempDir()
	tree := filepath.Join(dir, "tree")
	nested := filepath.Join(tree, "nested")
	empty := filepath.Join(dir, "empty")
	for _, d := range []string{nested, empty} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	plain := filepath.Join(dir, "plain file")
	a := filepath.Join(tree, "a.go")
	b := filepath.Join(nested, "b.go")
	c := filepath.Join(nested, "c.txt")
	for _, path := range []string{plain, a, b, c} {
		if err := os.WriteFile(path, []byte(filepath.Base(path)), 0600); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"mixed inputs", []string{tree, empty, plain}, []string{plain, a, b, c}},
		{"recursive pattern", []string{filepath.Join(tree, "**", "*.go")}, []string{a, b}},
		{"overlapping inputs", []string{a, tree}, []string{a, a, b, c}},
		{"empty directory", []string{empty}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []result
			for r := range hsh(tc.args, false, true) {
				if r.err != nil {
					t.Error(r.err)
					continue
				}
				got = append(got, r)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d results, want %d", len(got), len(tc.want))
			}
			for i, path := range tc.want {
				want := fmt.Sprintf("%x", sha256.Sum256([]byte(filepath.Base(path))))
				if got[i].f != path || got[i].cs != want {
					t.Errorf("result %d = %+v, want %s for %q", i, got[i], want, path)
				}
			}
		})
	}
}

func TestRecursiveHashSkipsSymlinks(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	file := filepath.Join(outside, "file")
	if err := os.WriteFile(file, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked-dir")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("cannot create symlinks: %v", err)
	}
	if err := os.Symlink(file, filepath.Join(dir, "linked-file")); err != nil {
		t.Fatal(err)
	}
	withSlash := link + string(os.PathSeparator)
	for r := range hsh([]string{dir, link, withSlash, withSlash + "."}, false, true) {
		t.Errorf("unexpected result for symlink: %+v", r)
	}
}

func TestRecursiveHashContinuesAfterError(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good")
	if err := os.WriteFile(good, []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}
	var files, failures int
	for r := range hsh([]string{filepath.Join(dir, "missing"), dir}, false, true) {
		switch {
		case os.IsNotExist(r.err):
			failures++
		case r.err == nil && r.f == good:
			files++
		default:
			t.Errorf("unexpected result: %+v", r)
		}
	}
	if files != 1 || failures != 1 {
		t.Errorf("got %d files and %d failures, want one of each", files, failures)
	}
}
