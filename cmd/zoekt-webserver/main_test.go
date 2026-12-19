package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sourcegraph/zoekt/web"
)

func TestWriteTemplatesPrivate(t *testing.T) {
	dir := t.TempDir()
	if err := writeTemplates(dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range web.TemplateText {
		path := filepath.Join(dir, name+templateExtension)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is accessible outside the owner: %v", name, info.Mode())
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("unexpected template content for %s", name)
		}
	}
}
