# Disk I/O Benchmark Tool

一个用Go语言编写的Linux磁盘I/O性能测试工具，用于测试磁盘的顺序读写和随机读写性能。

## 功能特性

- **顺序写入测试**: 测试磁盘顺序写入性能
- **顺序读取测试**: 测试磁盘顺序读取性能
- **随机读取测试**: 测试磁盘随机读取性能
- **随机写入测试**: 测试磁盘随机写入性能

## 测试参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| 测试文件大小 | 1 GB | 用于测试的临时文件大小 |
| 块大小 | 4 KB | 每次读写的数据块大小 |
| 随机IO次数 | 10000 次 | 随机读写测试的操作次数 |

## 使用方法

### 方式一：使用预编译的二进制文件

本项目提供了预编译的Linux二进制文件：

- `disk_io_benchmark_linux_amd64` - 适用于 x86_64/AMD64 架构
- `disk_io_benchmark_linux_arm64` - 适用于 ARM64 架构

```bash
# 赋予执行权限
chmod +x disk_io_benchmark_linux_amd64

# 在当前目录运行测试
./disk_io_benchmark_linux_amd64

# 指定测试目录（例如测试 /data 目录）
./disk_io_benchmark_linux_amd64 /data
```

### 方式二：从源码编译运行

**环境要求**: Go 1.25.0 或更高版本

```bash
# 克隆项目
git clone <repository-url>
cd disk-io-test

# 编译
go build -o disk_io_benchmark disk_io_benchmark.go

# 运行测试
./disk_io_benchmark

# 指定测试目录
./disk_io_benchmark /path/to/test/directory
```

### 方式三：交叉编译

```bash
# 编译为 Linux AMD64 版本
GOOS=linux GOARCH=amd64 go build -o disk_io_benchmark_linux_amd64 disk_io_benchmark.go

# 编译为 Linux ARM64 版本
GOOS=linux GOARCH=arm64 go build -o disk_io_benchmark_linux_arm64 disk_io_benchmark.go
```

## 输出示例

```
========================================
      Linux Disk I/O Benchmark Tool
========================================

Test Directory: .
Test File:      ./disk_test_file.tmp
Test File Size: 1024 MB

[1/4] Running Sequential Write Test...
  Test:       Seq Write
  Duration:   2.345678901s
  Total Data: 1024.00 MB
  Speed:      436.55 MB/s
  IOPS:       111756.80

[2/4] Running Sequential Read Test...
  Test:       Seq Read
  Duration:   1.23456789s
  Total Data: 1024.00 MB
  Speed:      829.44 MB/s
  IOPS:       212336.64

[3/4] Running Random Read Test...
  Test:       Random Read
  Duration:   234.56789ms
  Total Data: 39.06 MB
  Speed:      166.52 MB/s
  IOPS:       42628.57

[4/4] Running Random Write Test...
  Test:       Random Write
  Duration:   345.678901ms
  Total Data: 39.06 MB
  Speed:      113.00 MB/s
  IOPS:       28930.61

Cleaning up test file...
========================================
           Benchmark Summary
========================================
Test           Speed(MB/s)  IOPS         Duration
--------------------------------------------------------
Seq Write      436.55       111756.80    2.345678901s
Seq Read       829.44       212336.64    1.23456789s
Random Read    166.52       42628.57     234.56789ms
Random Write   113.00       28930.61     345.678901ms
========================================
```

## 指标说明

| 指标 | 说明 |
|------|------|
| **Speed (MB/s)** | 数据传输速度，单位为MB/秒 |
| **IOPS** | 每秒输入/输出操作次数 |
| **Duration** | 测试持续时间 |

## 注意事项

1. **磁盘空间**: 确保测试目录有足够的可用空间（至少1GB）
2. **权限**: 确保对测试目录有读写权限
3. **数据安全**: 测试会在指定目录创建临时文件 `disk_test_file.tmp`，测试完成后会自动删除
4. **缓存影响**: 为了获得更准确的测试结果，建议在测试前清理系统缓存：
   ```bash
   sudo sync && sudo echo 3 > /proc/sys/vm/drop_caches
   ```
5. **生产环境**: 建议不要在生产环境的重要数据目录运行此测试

## 项目结构

```
disk-io-test/
├── disk_io_benchmark.go           # 源代码
├── go.mod                         # Go模块定义
├── disk_io_benchmark_linux_amd64  # AMD64预编译二进制
├── disk_io_benchmark_linux_arm64  # ARM64预编译二进制
└── README.md                      # 本文档
```

## 许可证

MIT License
