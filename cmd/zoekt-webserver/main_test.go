package main

import (
	"html/template"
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

func TestEnsureIndexDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "index")
	if err := ensureIndexDir(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode & ^os.FileMode(0o750) != 0 || mode&0o700 != 0o700 {
		t.Fatalf("unexpected new index permissions: %v", mode)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := ensureIndexDir(dir); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("existing directory permissions changed: %v, %v", info, err)
	}
}

func TestTemplateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "[templates]")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	name := "sample" + templateExtension
	if err := os.WriteFile(filepath.Join(dir, name), []byte("sample"), 0o600); err != nil {
		t.Fatal(err)
	}
	tpl := template.New("test")
	if err := loadTemplates(tpl, dir); err != nil || tpl.Lookup("sample") == nil {
		t.Fatalf("load local template: %v", err)
	}
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, name), []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(other, name), filepath.Join(dir, "external"+templateExtension)); err != nil {
		t.Fatal(err)
	}
	if err := loadTemplates(template.New("test"), dir); err == nil {
		t.Fatal("loaded a template outside the template directory")
	}
}

func TestLoadTemplatesWithoutOverrideDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("unused"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, "missing"), file} {
		tpl := template.Must(template.New("builtin").Parse("default"))
		if err := loadTemplates(tpl, path); err != nil {
			t.Errorf("optional directory %q: %v", path, err)
		}
		if len(tpl.Templates()) != 1 || tpl.Lookup("builtin") == nil {
			t.Errorf("changed built-in templates for %q", path)
		}
	}
}
