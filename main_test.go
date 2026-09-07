package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAttachCopiesWorkspaceFile(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	if err := os.MkdirAll(workspace, 0o700); err != nil {
		t.Fatal(err)
	}
	artifacts := t.TempDir()
	path := filepath.Join(workspace, "report.txt")
	if err := os.WriteFile(path, []byte("report"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOT_ROOT", root)
	t.Setenv("AX_ARTIFACT_DIR", artifacts)
	item, err := attach(path)
	if err != nil {
		t.Fatal(err)
	}
	if item.Name != "report.txt" || item.Size != 6 {
		t.Fatalf("artifact = %#v", item)
	}
	matches, _ := filepath.Glob(filepath.Join(artifacts, item.ID+"-*"))
	if len(matches) != 1 {
		t.Fatalf("files = %#v", matches)
	}
}

func TestAttachRejectsOutsideWorkspace(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	if err := os.MkdirAll(workspace, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOT_ROOT", root)
	t.Setenv("AX_ARTIFACT_DIR", t.TempDir())
	if _, err := attach(outside); err == nil {
		t.Fatal("attached outside file")
	}
}
