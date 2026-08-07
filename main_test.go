package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyPrefix(t *testing.T) {
	got := applyPrefix([]string{"a", "b"}, "x", "y", false, 0)
	want := []string{"xay", "xby"}
	if len(got) != len(want) {
		t.Fatalf("长度不符: %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("结果不符: %#v", got)
		}
	}
}

func TestApplyPrefixEmpty(t *testing.T) {
	got := applyPrefix([]string{"a"}, "", "", false, 0)
	if got[0] != "a" {
		t.Fatalf("空前后缀应原样: %#v", got)
	}
}

func TestApplyPrefixNum(t *testing.T) {
	got := applyPrefix([]string{"a", "b"}, "x", "", true, 0)
	if got[0] != "1\txa" || got[1] != "2\txb" {
		t.Fatalf("行号前缀不符: %#v", got)
	}
}

func TestApplyPrefixNumPad(t *testing.T) {
	// pad=3 时行号补零到 3 位
	got := applyPrefix([]string{"a", "b"}, "x", "", true, 3)
	if got[0] != "001\txa" || got[1] != "002\txb" {
		t.Fatalf("行号补零不符: %#v", got)
	}
}

func TestRenameFiles(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte("x"), 0644)
	renameFiles([]string{p}, "pre_", "", false)
	newPath := filepath.Join(dir, "pre_a.txt")
	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf("改名后应存在 %s: %v", newPath, err)
	}
}

func TestRenameFilesDry(t *testing.T) {
	// dry 模式只预览，不真正改名，原文件应还在
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte("x"), 0644)
	renameFiles([]string{p}, "pre_", "", true)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("dry 模式下原文件应还在: %v", err)
	}
	newPath := filepath.Join(dir, "pre_a.txt")
	if _, err := os.Stat(newPath); err == nil {
		t.Fatalf("dry 模式不应生成新文件 %s", newPath)
	}
}
