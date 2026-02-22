# Go标准库示例与应用

> 版本：go version go1.23.1 windows/amd64 基于此版本的示例

> go标准版实现了go自带电池的特点

## 项目目录
```
├─data // 测试数据
│  └─archive
│      ├─tar
│      └─zip
    ...
├─lib // go标准库示例
│  └─archive
│      ├─tar
│      └─zip
    ...
└─temp // 输出结果文件
    └─archive
        ├─tar
        └─zip
    ...
```

## 目录

### archive 归档

[tar](lib/archive/tar/tar.go){target="_blank"} 只归档不压缩<br />
[zip](lib/archive/zip/zip.go){target="_blank"} 归档默认压缩也可以不压缩<br />
