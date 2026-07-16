package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolversKeepIndependentRoots(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	for _, root := range []string{first, second} {
		if err := os.WriteFile(filepath.Join(root, "STADTFLD.COD"), []byte(root), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	r1, err := New(first)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := New(second)
	if err != nil {
		t.Fatal(err)
	}
	p1, err := r1.FindPathForFile("stadtfld.cod")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := r2.FindPathForFile("stadtfld.cod")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(p1) != first || filepath.Dir(p2) != second {
		t.Fatalf("resolver roots crossed: %q, %q", p1, p2)
	}
}
