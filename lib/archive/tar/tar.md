# Go `archive/tar` 包完整类型详解

> 通过元宝AI整理的

## 一、核心类型概览

`archive/tar` 包包含以下主要类型：

1. **`Header`** - 文件头结构体
2. **`Reader`** - 读取器
3. **`Writer`** - 写入器
4. **`format`** (内部) - 格式处理器
5. **`block`** (内部) - 512字节块处理

---

## 二、`Header` 结构体

### 1. 完整结构定义

```go
type Header struct {
    // 必填字段
    Name     string  // 文件/目录在归档中的名称
    Mode     int64   // 文件权限和模式
    Uid      int     // 用户ID
    Gid      int     // 组ID
    Size     int64   // 文件大小（仅常规文件有效）
    ModTime  time.Time // 最后修改时间
    Typeflag byte    // 文件类型标识
    
    // 可选字段
    Linkname string  // 链接目标（用于软/硬链接）
    Uname    string  // 用户名
    Gname    string  // 组名
    Devmajor int64   // 主设备号
    Devminor int64   // 次设备号
    
    // 扩展时间字段（POSIX.1-2001）
    AccessTime time.Time // 最后访问时间
    ChangeTime time.Time // 状态更改时间
    
    // 扩展属性（Linux特有）
    Xattrs map[string]string
    
    // 格式化字段（不应手动设置）
    PAXRecords map[string]string // PAX扩展记录
    Format     Format            // 归档格式
}
```

### 2. 字段详细说明

#### 基础字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `Name` | `string` | 归档内的路径名，支持 `/` 分隔符。目录应以 `/` 结尾 |
| `Mode` | `int64` | Unix 文件模式位。可使用 `os.FileMode` 转换：`int64(filemode)` |
| `Uid`/`Gid` | `int` | 用户和组 ID。Windows 上为 0 |
| `Size` | `int64` | 文件大小（字节）。目录为 0，稀疏文件可能小于实际占用 |
| `ModTime` | `time.Time` | 最后修改时间。零值表示未设置 |
| `Typeflag` | `byte` | 文件类型标识（见下文详解） |

#### 链接相关字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `Linkname` | `string` | 链接目标路径。用于 `TypeLink`、`TypeSymlink`、`TypeChar`、`TypeBlock`、`TypeFifo` |
| `Uname` | `string` | 用户名字符串（非 UID 数字） |
| `Gname` | `string` | 组名字符串（非 GID 数字） |

#### 设备文件字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `Devmajor` | `int64` | 主设备号（Major）。字符/块设备必需 |
| `Devminor` | `int64` | 次设备号（Minor）。字符/块设备必需 |

#### 扩展字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `AccessTime` | `time.Time` | 最后访问时间（PAX 扩展） |
| `ChangeTime` | `time.Time` | 状态更改时间（PAX 扩展） |
| `Xattrs` | `map[string]string` | 扩展属性（如 Linux xattr） |
| `PAXRecords` | `map[string]string` | 所有 PAX 记录（包括时间和 xattr） |
| `Format` | `Format` | 归档格式（由包内部设置） |

### 3. 预定义常量

```go
const (
    // 文件类型标志
    TypeReg           = '0'  // 普通文件
    TypeRegA          = '\x00' // 普通文件（旧格式）
    TypeLink          = '1'  // 硬链接
    TypeSymlink       = '2'  // 符号链接
    TypeChar          = '3'  // 字符设备
    TypeBlock         = '4'  // 块设备
    TypeDir           = '5'  // 目录
    TypeFifo          = '6'  // FIFO/Named pipe
    TypeCont          = '7'  // 连续文件（已废弃）
    TypeXHeader       = 'x'  // PAX 扩展头
    TypeXGlobalHeader = 'g'  // PAX 全局头
    TypeGNULongName   = 'L'  // GNU 长名称
    TypeGNULongLink   = 'K'  // GNU 长链接
    TypeSparse        = 'S'  // 稀疏文件描述符
)
```

### 4. 相关方法

#### `FileInfo()`

```go
func (h *Header) FileInfo() os.FileInfo
```

**作用**：将 `Header` 转换为 `os.FileInfo` 接口，便于与标准库函数兼容。

**返回值**：实现 `os.FileInfo` 接口的结构体，包含：
- `Name()` - 返回 `h.Name`
- `Size()` - 返回 `h.Size`
- `Mode()` - 返回 `os.FileMode(h.Mode)`
- `ModTime()` - 返回 `h.ModTime`
- `IsDir()` - 根据 `Typeflag` 判断是否为目录
- `Sys()` - 返回 `*Header` 本身

**示例**：
```go
header := &tar.Header{Name: "test.txt", Size: 100, Mode: 0644, ModTime: time.Now(), Typeflag: tar.TypeReg}
fileInfo := header.FileInfo()
fmt.Println(fileInfo.Name())  // 输出: test.txt
fmt.Println(fileInfo.Size())  // 输出: 100
```

#### `FileInfoHeader()`

```go
func FileInfoHeader(fi os.FileInfo, link string) (*Header, error)
```

**作用**：从 `os.FileInfo` 自动生成 `Header`，自动填充大部分字段。

**参数**：
- `fi` - 文件信息接口
- `link` - 链接目标（用于符号链接）

**自动填充的字段**：
- `Name` - 需手动设置
- `Size` - 从 `fi.Size()`
- `Mode` - 从 `fi.Mode()`
- `ModTime` - 从 `fi.ModTime()`
- `Typeflag` - 根据 `fi.Mode()` 判断
- `Uid`/`Gid` - 从文件 stat 获取
- `Uname`/`Gname` - 从系统获取用户名/组名

**示例**：
```go
file, _ := os.Open("example.txt")
defer file.Close()
info, _ := file.Stat()

header, err := tar.FileInfoHeader(info, "")
if err != nil {
    log.Fatal(err)
}
header.Name = "archived/example.txt" // 自定义归档内名称
```

---

## 三、`Reader` 结构体

### 1. 结构定义

```go
type Reader struct {
    // 内部字段（不可直接访问）
    r       io.Reader     // 底层读取器
    pad     int64         // 填充字节数
    curr    numBytes      // 当前读取位置
    next    numBytes      // 下一个块位置
    raw     bool          // 是否读取原始块
    format  format        // 当前归档格式
    paxHdr  paxHeaders    // PAX 头缓存
    global  paxHeaders    // 全局 PAX 头
    blk     block         // 512字节块缓存
}
```

### 2. 构造函数

#### `NewReader()`

```go
func NewReader(r io.Reader) *Reader
```

**作用**：创建一个新的 tar 读取器。

**参数**：
- `r` - 底层的 `io.Reader`（可以是文件、缓冲区、网络流等）

**示例**：
```go
file, _ := os.Open("archive.tar")
defer file.Close()
tr := tar.NewReader(file)

// 或从 gzip 读取
gzFile, _ := os.Open("archive.tar.gz")
gr, _ := gzip.NewReader(gzFile)
tr := tar.NewReader(gr)
```

### 3. 核心方法

#### `Next()`

```go
func (tr *Reader) Next() (*Header, error)
```

**作用**：前进到归档中的下一个条目，返回其头部信息。

**返回值**：
- `*Header` - 成功时返回头部指针
- `error` - 可能的错误：
  - `nil` - 成功
  - `io.EOF` - 到达归档末尾
  - `ErrHeader` - 头部格式错误
  - `ErrFieldTooLong` - 字段过长
  - `ErrWriteTooLong` - 写入超出声明大小

**工作流程**：
```
读取512字节块 → 验证魔数和校验和 → 解析头部字段 → 返回Header
```

**示例**：
```go
for {
    header, err := tr.Next()
    if err == io.EOF {
        break // 读取完毕
    }
    if err != nil {
        log.Fatalf("读取错误: %v", err)
    }
    
    fmt.Printf("发现文件: %s (大小: %d)\n", header.Name, header.Size)
    
    // 处理不同类型的条目...
}
```

#### `Read()`

```go
func (tr *Reader) Read(b []byte) (n int, err error)
```

**作用**：读取当前条目的内容数据。

**特性**：
- 读取大小为 `header.Size` 的数据
- 读取完毕后自动跳过填充字节（使下一个块对齐到512字节边界）
- 读取完成后再次调用返回 `io.EOF`

**示例**：
```go
header, _ := tr.Next()

buf := make([]byte, header.Size)
_, err := io.ReadFull(tr, buf)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("文件内容: %s\n", string(buf))
```

#### `ReadHeader()`

```go
func (tr *Reader) ReadHeader(h *Header) error
```

**作用**：将下一个条目的头部读取到已有的 `Header` 结构中（复用内存）。

**用途**：高性能场景，避免频繁分配新内存。

**示例**：
```go
var header tar.Header
for {
    err := tr.ReadHeader(&header)
    if err == io.EOF {
        break
    }
    // 使用 header...
}
```

### 4. 高级方法

#### `RawBytes()`

```go
func (tr *Reader) RawBytes() ([]byte, error)
```

**作用**：返回当前条目的原始头部字节（512字节）。

**用途**：调试或处理非标准 tar 格式。

#### `Remaining()`

```go
func (tr *Reader) Remaining() int64
```

**作用**：返回当前条目剩余可读字节数。

**示例**：
```go
header, _ := tr.Next()
fmt.Printf("总大小: %d\n", header.Size)

buf := make([]byte, 1024)
n, _ := tr.Read(buf)
fmt.Printf("已读: %d, 剩余: %d\n", n, tr.Remaining())
```

---

## 四、`Writer` 结构体

### 1. 结构定义

```go
type Writer struct {
    w          io.Writer     // 底层写入器
    pad        int64         // 待写入的填充字节数
    curr       numBytes      // 当前写入位置
    closed     bool          // 是否已关闭
    usedBinary bool          // 是否使用了二进制数字
    format     format        // 当前归档格式
    pax        paxHeaders    // PAX 头缓存
    hdrBuff    [blockSize]byte // 头部缓冲区
}
```

### 2. 构造函数

#### `NewWriter()`

```go
func NewWriter(w io.Writer) *Writer
```

**作用**：创建一个新的 tar 写入器。

**参数**：
- `w` - 底层的 `io.Writer`

**示例**：
```go
file, _ := os.Create("archive.tar")
defer file.Close()
tw := tar.NewWriter(file)

// 写入 gzip 压缩的 tar
gzFile, _ := os.Create("archive.tar.gz")
gw := gzip.NewWriter(gzFile)
tw := tar.NewWriter(gw)
```

### 3. 核心方法

#### `WriteHeader()`

```go
func (tw *Writer) WriteHeader(h *Header) error
```

**作用**：写入文件头部到归档。

**重要规则**：
- 必须在写入内容之前调用
- 一旦调用 `WriteHeader`，就不能再修改 `Header`
- 必须正确设置 `Size`（目录应为 0）

**错误处理**：
- `ErrWriteAfterClose` - 写入器已关闭
- `ErrFieldTooLong` - 字段超过限制
- `ErrWriteTooLong` - 尝试写入超出声明大小的内容

**示例**：
```go
header := &tar.Header{
    Name:     "docs/readme.txt",
    Mode:     0644,
    Size:     int64(len(content)),
    ModTime:  time.Now(),
    Typeflag: tar.TypeReg,
}
err := tw.WriteHeader(header)
if err != nil {
    log.Fatal(err)
}
```

#### `Write()`

```go
func (tw *Writer) Write(b []byte) (n int, err error)
```

**作用**：写入当前条目的内容数据。

**特性**：
- 写入字节数不能超过 `Header.Size`
- 写入完毕后自动写入填充字节（512字节对齐）
- 写入完成后会自动切换到下一个条目准备状态

**示例**：
```go
tw.WriteHeader(header)
n, err := tw.Write([]byte("Hello World!"))
fmt.Printf("写入 %d 字节\n", n)
```

#### `Close()`

```go
func (tw *Writer) Close() error
```

**作用**：关闭写入器，确保完成所有操作。

**必须执行的操作**：
1. 写入两个空的 512 字节块作为归档结束标记（EOF marker）
2. 刷新缓冲区
3. 标记写入器为已关闭

**示例**：
```go
tw.WriteHeader(header)
tw.Write(content)
tw.Close() // 必须调用！
```

### 4. 便捷方法

#### `Flush()`

```go
func (tw *Writer) Flush() error
```

**作用**：刷新缓冲区（如果有）。

**用途**：确保数据写入底层存储。

---

## 五、`Format` 类型（枚举）

### 1. 定义

```go
type Format int
```

### 2. 常量值

```go
const (
    FormatUnknown Format = iota // 未知格式
    FormatUSTAR                 // POSIX.1-1988 ustar 格式
    FormatPAX                   // POSIX.1-2001 PAX 格式
    FormatGNU                  // GNU tar 格式
)
```

### 3. 格式特性对比

| 格式 | 特点 | 兼容性 |
|------|------|--------|
| **USTAR** | 基本格式，字段长度有限制 | 最广泛兼容 |
| **PAX** | 支持长文件名、扩展属性、精确时间 | 现代系统 |
| **GNU** | 支持长文件名、稀疏文件、增量备份 | GNU/Linux 系统 |

### 4. 方法

#### `String()`

```go
func (f Format) String() string
```

**作用**：返回格式的字符串表示。

**示例**：
```go
fmt.Println(tar.FormatPAX.String()) // 输出: PAX
```

#### `isHeaderOnlyType()`

```go
func isHeaderOnlyType(f Format, typeflag byte) bool
```

**作用**：判断给定类型和格式是否为仅头部条目（无内容）。

---

## 六、内部类型（了解即可）

### 1. `block` 类型

```go
type block [blockSize]byte // blockSize = 512
```

**作用**：tar 归档的基本读写单位。所有数据都以 512 字节块组织。

**方法**：
- `putString(s string, width int)` - 将字符串右对齐写入块
- `getString(width int) string` - 从块中读取固定宽度字符串
- `sum(avoid ...byte) uint64` - 计算校验和

### 2. `format` 接口

```go
type format interface {
    name() string
    checkHeader(h *Header) bool
    getHeader(h *Header) (header, paxHdrs, rawHdr []byte, err error)
    putHeader(h *Header, paxHdrs paxHeaders) (blk block, err error)
}
```

**作用**：定义不同 tar 格式的读写行为。

---

## 七、完整使用示例

### 打包和解包的完整示例

```go
package main

import (
    "archive/tar"
    "compress/gzip"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

func main() {
    // ========== 打包示例 ==========
    fmt.Println("=== 创建 tar.gz 归档 ===")
    err := createTarGz("./source_dir", "./output.tar.gz")
    if err != nil {
        fmt.Printf("打包失败: %v\n", err)
        return
    }
    fmt.Println("打包成功!")

    // ========== 解包示例 ==========
    fmt.Println("\n=== 解压 tar.gz 归档 ===")
    err = extractTarGz("./output.tar.gz", "./extracted_dir")
    if err != nil {
        fmt.Printf("解压失败: %v\n", err)
        return
    }
    fmt.Println("解压成功!")
}

// createTarGz 创建 gzip 压缩的 tar 归档
func createTarGz(sourceDir, outputFile string) error {
    // 创建输出文件
    outFile, err := os.Create(outputFile)
    if err != nil {
        return fmt.Errorf("创建输出文件失败: %w", err)
    }
    defer outFile.Close()

    // 创建 gzip 写入器
    gzWriter := gzip.NewWriter(outFile)
    defer gzWriter.Close()

    // 创建 tar 写入器
    tw := tar.NewWriter(gzWriter)
    defer tw.Close()

    // 遍历源目录
    return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }

        // 创建 header
        header, err := tar.FileInfoHeader(info, "")
        if err != nil {
            return fmt.Errorf("创建 header 失败: %w", err)
        }

        // 计算相对路径
        relPath, err := filepath.Rel(sourceDir, path)
        if err != nil {
            return err
        }
        
        // 统一使用正斜杠
        header.Name = strings.ReplaceAll(relPath, string(os.PathSeparator), "/")
        
        // 确保目录以 / 结尾
        if info.IsDir() && !strings.HasSuffix(header.Name, "/") {
            header.Name += "/"
        }

        // 写入 header
        if err := tw.WriteHeader(header); err != nil {
            return fmt.Errorf("写入 header 失败: %w", err)
        }

        // 如果是文件，写入内容
        if !info.IsDir() {
            file, err := os.Open(path)
            if err != nil {
                return fmt.Errorf("打开文件失败: %w", err)
            }
            defer file.Close()

            written, err := io.Copy(tw, file)
            if err != nil {
                return fmt.Errorf("写入内容失败: %w", err)
            }
            
            // 验证写入大小
            if written != info.Size() {
                return fmt.Errorf("写入不完整: 期望 %d, 实际 %d", info.Size(), written)
            }
            
            fmt.Printf("  添加: %s (%d bytes)\n", header.Name, written)
        } else {
            fmt.Printf("  添加目录: %s\n", header.Name)
        }

        return nil
    })
}

// extractTarGz 解压 gzip 压缩的 tar 归档
func extractTarGz(archivePath, destDir string) error {
    // 打开归档文件
    archiveFile, err := os.Open(archivePath)
    if err != nil {
        return fmt.Errorf("打开归档失败: %w", err)
    }
    defer archiveFile.Close()

    // 创建 gzip 读取器
    gzReader, err := gzip.NewReader(archiveFile)
    if err != nil {
        return fmt.Errorf("创建 gzip 读取器失败: %w", err)
    }
    defer gzReader.Close()

    // 创建 tar 读取器
    tr := tar.NewReader(gzReader)

    // 统计信息
    var totalFiles, totalDirs, totalBytes int64

    // 遍历归档
    for {
        header, err := tr.Next()
        if err == io.EOF {
            break // 读取完毕
        }
        if err != nil {
            return fmt.Errorf("读取 header 失败: %w", err)
        }

        // 构建目标路径
        targetPath := filepath.Join(destDir, header.Name)

        // 安全检查：防止路径遍历攻击
        if !strings.HasPrefix(targetPath, filepath.Clean(destDir)+string(os.PathSeparator)) {
            return fmt.Errorf("检测到非法路径: %s", header.Name)
        }

        // 根据类型处理
        switch header.Typeflag {
        case tar.TypeDir:
            // 创建目录
            if err := os.MkdirAll(targetPath, os.FileMode(header.Mode)); err != nil {
                return fmt.Errorf("创建目录失败: %w", err)
            }
            totalDirs++
            fmt.Printf("  解压目录: %s\n", header.Name)

        case tar.TypeReg, tar.TypeRegA:
            // 创建父目录
            parentDir := filepath.Dir(targetPath)
            if err := os.MkdirAll(parentDir, 0755); err != nil {
                return fmt.Errorf("创建父目录失败: %w", err)
            }

            // 创建文件
            file, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode))
            if err != nil {
                return fmt.Errorf("创建文件失败: %w", err)
            }

            // 复制内容
            written, err := io.Copy(file, tr)
            file.Close()
            if err != nil {
                return fmt.Errorf("写入文件失败: %w", err)
            }

            // 验证大小
            if written != header.Size {
                return fmt.Errorf("文件大小不匹配: %s (期望 %d, 实际 %d)", 
                    header.Name, header.Size, written)
            }

            totalFiles++
            totalBytes += written
            fmt.Printf("  解压文件: %s (%d bytes)\n", header.Name, written)

        case tar.TypeSymlink:
            // 创建符号链接
            parentDir := filepath.Dir(targetPath)
            if err := os.MkdirAll(parentDir, 0755); err != nil {
                return fmt.Errorf("创建父目录失败: %w", err)
            }
            
            if err := os.Symlink(header.Linkname, targetPath); err != nil {
                return fmt.Errorf("创建符号链接失败: %w", err)
            }
            fmt.Printf("  解压链接: %s -> %s\n", header.Name, header.Linkname)

        default:
            fmt.Printf("  跳过不支持的类型 [%c]: %s\n", header.Typeflag, header.Name)
        }

        // 恢复时间戳
        if !header.AccessTime.IsZero() || !header.ModTime.IsZero() {
            os.Chtimes(targetPath, header.AccessTime, header.ModTime)
        }
    }

    fmt.Printf("\n总计: %d 个文件, %d 个目录, %d bytes\n", 
        totalFiles, totalDirs, totalBytes)
    return nil
}
```

---

## 八、类型关系总结图

```
┌─────────────────────────────────────────────────────────────────┐
│                        archive/tar 包                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌──────────────┐                                               │
│  │   Header     │ ◄─────────────────────────────────────────┐   │
│  │  (结构体)    │                                             │   │
│  ├──────────────┤                                             │   │
│  │ Name         │                                             │   │
│  │ Mode         │                                             │   │
│  │ Size         │                                             │   │
│  │ Typeflag     │─────────────────────────────────────────────┘   │
│  │ ...          │                                                   │
│  ├──────────────┤                                                   │
│  │ FileInfo()   │ ──► os.FileInfo                                  │
│  │ FileInfoHeader() │ ◄── os.FileInfo                               │
│  └──────────────┘                                                   │
│                                                                 │
│  ┌──────────────┐         ┌──────────────┐                       │
│  │   Reader     │ ◄────── │   Writer     │                       │
│  │  (读取器)    │         │  (写入器)    │                       │
│  ├──────────────┤         ├──────────────┤                       │
│  │ NewReader()  │         │ NewWriter()  │                       │
│  │ Next()       │         │ WriteHeader()│                       │
│  │ Read()       │         │ Write()      │                       │
│  │ ReadHeader() │         │ Close()      │                       │
│  │ RawBytes()   │         │ Flush()      │                       │
│  │ Remaining()  │         └──────────────┘                       │
│  └──────────────┘                                                 │
│                                                                 │
│  ┌──────────────┐                                                 │
│  │   Format     │                                                 │
│  │  (枚举)      │                                                 │
│  ├──────────────┤                                                 │
│  │ Unknown      │                                                 │
│  │ USTAR        │                                                 │
│  │ PAX          │                                                 │
│  │ GNU          │                                                 │
│  └──────────────┘                                                 │
│                                                                 │
│  ┌──────────────┐                                                 │
│  │   block      │ (内部, 512字节)                                │
│  │   format     │ (内部接口)                                     │
│  └──────────────┘                                                 │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

这个完整的指南涵盖了 `archive/tar` 包中所有公开类型的详细信息和用法。需要我针对某个特定方法进行更深入的解释吗？