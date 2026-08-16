package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.txt")
	content := []byte("go-gzipx 往返测试，中文也没问题\n")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := compressFile(src, true); err != nil {
		t.Fatalf("压缩失败: %v", err)
	}
	gz := src + ".gz"
	if _, err := os.Stat(gz); err != nil {
		t.Fatal("压缩后该有 .gz")
	}

	// 解压到新的文件名避免冲突（用 -k 保留）
	if err := decompressFile(gz, true); err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	// 解压出来默认叫 hello.txt，已被原文件占着，所以会覆盖；检查内容
	got, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(content) {
		t.Fatalf("内容不对: %q", string(got))
	}
}

func TestDecompressNonGz(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	os.WriteFile(f, []byte("x"), 0o644)
	if err := decompressFile(f, true); err == nil {
		t.Fatal("非 .gz 应该报错")
	}
}
