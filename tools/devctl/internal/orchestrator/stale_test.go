package orchestrator

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestStaleGoFiles covers the three states Up() cares about:
//   - no binary yet (first build) -> no warning, returns nil
//   - binary newer than every .go -> no warning, returns nil
//   - some .go newer than binary -> lists those, relative & sorted
func TestStaleGoFiles(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	bin := filepath.Join(tmp, "api.exe")
	if err := os.MkdirAll(filepath.Join(src, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}

	// 写两个 .go + 一个 .txt
	write := func(rel, body string) {
		path := filepath.Join(src, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "package main")
	write("pkg/util.go", "package pkg")
	write("README.md", "not go")

	now := time.Now()

	// 场景 1:二进制不存在 -> 返回 nil
	if got, err := staleGoFiles(src, bin); err != nil || got != nil {
		t.Fatalf("missing bin: got=%v err=%v, want nil/nil", got, err)
	}

	// 写一个"刚构建"的二进制,时间戳比 .go 早 1h
	if err := os.WriteFile(bin, []byte("binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(bin, now.Add(-time.Hour), now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 场景 2:把所有 .go 拨到二进制之前 -> 没有过期文件
	if err := os.Chtimes(filepath.Join(src, "main.go"), now.Add(-2*time.Hour), now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(src, "pkg/util.go"), now.Add(-2*time.Hour), now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, err := staleGoFiles(src, bin); err != nil || len(got) != 0 {
		t.Fatalf("fresh bin: got=%v err=%v, want empty slice", got, err)
	}

	// 场景 3:把 pkg/util.go 拨到二进制之后 -> 列表里只含它
	if err := os.Chtimes(filepath.Join(src, "pkg/util.go"), now.Add(time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := staleGoFiles(src, bin)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "pkg/util.go" {
		t.Fatalf("got=%v, want [pkg/util.go]", got)
	}
}
