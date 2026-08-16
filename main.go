package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	decompress := flag.Bool("d", false, "解压模式")
	keep := flag.Bool("k", false, "保留原文件")
	flag.Parse()

	files := flag.Args()
	if len(files) == 0 {
		fmt.Println("用法:")
		fmt.Println("  压缩: go-gzipx file1 file2")
		fmt.Println("  解压: go-gzipx -d file.gz")
		os.Exit(2)
	}

	for _, f := range files {
		var err error
		if *decompress {
			err = decompressFile(f, *keep)
		} else {
			err = compressFile(f, *keep)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			os.Exit(1)
		}
	}
}

func compressFile(src string, keep bool) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out := src + ".gz"
	f, err := os.Create(out)
	if err != nil {
		return err
	}

	zw := gzip.NewWriter(f)
	zw.Name = filepath.Base(src)
	if _, err := io.Copy(zw, in); err != nil {
		zw.Close()
		f.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if !keep {
		if err := os.Remove(src); err != nil {
			return fmt.Errorf("压缩成功但删原文件失败: %w", err)
		}
	}
	fmt.Printf("已压缩 -> %s\n", out)
	return nil
}

func decompressFile(src string, keep bool) error {
	if !strings.HasSuffix(src, ".gz") {
		return fmt.Errorf("不是 .gz 文件")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	zr, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	defer zr.Close()

	outName := strings.TrimSuffix(src, ".gz")
	if zr.Name != "" {
		outName = zr.Name
	}
	out, err := os.Create(outName)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, zr); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if !keep {
		if err := os.Remove(src); err != nil {
			return fmt.Errorf("解压成功但删原文件失败: %w", err)
		}
	}
	fmt.Printf("已解压 -> %s\n", outName)
	return nil
}
