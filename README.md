# go-gzipx

`gzip`/`gunzip` 不是哪都有，尤其 Windows。go-gzipx 用标准库 `compress/gzip` 做一个能批量用的：

```bash
# 压缩（生成 .gz，默认删原文件）
go-gzipx a.txt b.log
# 解压
go-gzipx -d a.txt.gz
# 保留原文件
go-gzipx -k a.txt
go-gzipx -d -k a.txt.gz
```

压缩时把原文件名写进 gzip 头，解压默认还原成那个名字。不是 `.gz` 结尾的解压会报错。

## License

MIT
