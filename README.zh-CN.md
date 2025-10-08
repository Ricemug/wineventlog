# Windows 事件日志 Go API

[English](README.md) | [繁體中文](README.zh-TW.md) | [简体中文](README.zh-CN.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/Ricemug/wineventlog.svg)](https://pkg.go.dev/github.com/Ricemug/wineventlog)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Ko-fi](https://img.shields.io/badge/Support-Ko--fi-red?logo=ko-fi)](https://ko-fi.com/ivanh0906)

一个全面的、生产就绪的 Go 库，用于处理 Windows 事件日志。该库提供了一个简洁、符合 Go 语言习惯的接口来访问 Windows 事件日志 API (wevtapi.dll)。

## 特性

- ✅ **订阅实时事件** - 在事件发生时监控事件日志
- ✅ **查询历史事件** - 使用 XPath 查询搜索和过滤过去的事件
- ✅ **通道管理** - 列出、清除和导出事件日志通道
- ✅ **书签支持** - 从特定位置恢复读取
- ✅ **查询构建器** - 轻松构建复杂的 XPath 查询
- ✅ **完整的事件详情** - 访问所有事件属性（XML、结构化数据）
- ✅ **Sysmon 支持** - 全面支持 Sysmon 事件，具有专门的解析功能
- ✅ **跨平台存根** - 在非 Windows 平台上编译（返回错误）
- ✅ **生产就绪** - 适当的错误处理和资源清理

## 安装

```bash
go get github.com/Ricemug/wineventlog
```

## 要求

- Windows 操作系统
- Go 1.21 或更高版本
- 某些操作可能需要管理员权限（例如，安全日志）

## 快速开始

### 读取最近的事件

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 为 System 通道创建读取器
    reader, err := wineventlog.NewChannelReader("System")
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()

    // 读取最后 10 个事件
    events, err := reader.ReadBatch(10)
    if err != nil {
        log.Fatal(err)
    }

    for _, event := range events {
        fmt.Printf("事件ID: %d | 时间: %s | 提供者: %s\n",
            event.EventID,
            event.TimeCreated,
            event.ProviderName,
        )
        event.Close()
    }
}
```

### 订阅实时事件

```go
package main

import (
    "fmt"
    "log"
    "os"
    "os/signal"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 创建订阅器
    subscriber := wineventlog.NewSubscriber("System",
        func(event *wineventlog.Event) error {
            fmt.Printf("新事件: %d 来自 %s\n",
                event.EventID,
                event.ProviderName,
            )
            return nil
        },
    )

    if err := subscriber.Start(); err != nil {
        log.Fatal(err)
    }
    defer subscriber.Stop()

    // 等待 Ctrl+C
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt)
    <-sigChan
}
```

### 使用过滤器查询

```go
// 构建查询
query := wineventlog.NewQueryBuilder().
    EventID(1074).              // 特定事件 ID
    Level(2).                   // 错误级别
    Provider("Microsoft-Windows-System").
    Build()

// 使用查询创建读取器
reader, err := wineventlog.NewChannelReader("System",
    wineventlog.WithQueryString(query),
)
if err != nil {
    log.Fatal(err)
}
defer reader.Close()

// 读取匹配的事件
events, err := reader.ReadBatch(100)
// ... 处理事件
```

## API 文档

### 核心类型

#### Event

表示一个 Windows 事件日志事件。

```go
type Event struct {
    ProviderName  string    // 事件提供者
    EventID       uint16    // 事件 ID
    Level         uint8     // 事件级别 (1-5)
    TimeCreated   time.Time // 事件时间戳
    EventRecordID uint64    // 唯一记录 ID
    Channel       string    // 通道名称
    Computer      string    // 计算机名称
    XML           string    // 完整事件 XML
    // ... 更多字段
}
```

**方法：**
- `Close() error` - 关闭事件句柄
- `GetEventData() (map[string]string, error)` - 将事件数据提取为键值对
- `String() string` - 人类可读的表示形式

#### Subscriber

订阅通道的实时事件。

```go
subscriber := wineventlog.NewSubscriber(channel, callback, opts...)
err := subscriber.Start()
// ... 事件将传递到回调
subscriber.Stop()
```

**选项：**
- `WithQuery(query string)` - 使用 XPath 查询过滤事件

#### Query

从通道查询历史事件。

```go
query, err := wineventlog.NewQuery(channel, opts...)
event, err := query.Next(timeout)
events, err := query.GetEvents(maxEvents, timeout)
query.Close()
```

**方法：**
- `Next(timeout uint32) (*Event, error)` - 获取下一个事件
- `GetEvents(maxEvents int, timeout uint32) ([]*Event, error)` - 获取一批事件
- `Seek(position int64, flags uint32) error` - 定位到位置
- `SeekToFirst() error` - 定位到第一个事件
- `SeekToLast() error` - 定位到最后一个事件
- `Close() error` - 关闭查询句柄

#### QueryBuilder

轻松构建 XPath 查询。

```go
query := wineventlog.NewQueryBuilder().
    EventID(1000).                    // 单个事件 ID
    EventIDRange(1000, 2000).        // 事件 ID 范围
    Level(2).                         // 错误级别
    Provider("ProviderName").         // 提供者过滤器
    TimeRange(startTime, endTime).   // 时间范围
    Build()
```

#### ChannelReader

用于读取事件的简化接口。

```go
reader, err := wineventlog.NewChannelReader(channel, opts...)
event, err := reader.Read()
events, err := reader.ReadBatch(maxEvents)
reader.Close()
```

### 通道操作

#### 列出通道

```go
channels, err := wineventlog.ListChannels()
for _, channel := range channels {
    fmt.Println(channel)
}
```

#### 清除通道

```go
// 带备份清除
err := wineventlog.ClearChannel("System", "backup.evtx")

// 不带备份清除
err := wineventlog.ClearChannel("System")
```

#### 导出通道

```go
// 导出所有事件
err := wineventlog.ExportChannel("System", "export.evtx")

// 使用查询导出
query := "*[System[Level=2]]" // 仅错误
err := wineventlog.ExportChannel("System", "errors.evtx", query)
```

#### 读取所有事件

```go
// 从通道读取所有事件
events, err := wineventlog.ReadAllEvents("Application")

// 使用查询读取
events, err := wineventlog.ReadAllEvents("System",
    "*[System[EventID=1074]]")
```

#### 计数事件

```go
// 计数所有事件
count, err := wineventlog.CountEvents("System")

// 使用查询计数
count, err := wineventlog.CountEvents("System",
    "*[System[Level=2]]")
```

### 书签

书签允许您保存在事件日志中的位置，以便以后恢复。

```go
// 创建书签
bookmark, err := wineventlog.NewBookmark()
defer bookmark.Close()

// 使用事件更新书签
err = bookmark.Update(event)

// 获取书签 XML（保存这个）
xml, err := bookmark.GetXML()

// 稍后，恢复书签
bookmark, err = wineventlog.NewBookmark(xml)
```

## 事件级别

- `1` - 严重
- `2` - 错误
- `3` - 警告
- `4` - 信息
- `5` - 详细

## 常见通道

- `System` - 系统事件
- `Application` - 应用程序事件
- `Security` - 安全审计事件（需要管理员权限）
- `Setup` - 安装事件
- `Microsoft-Windows-PowerShell/Operational` - PowerShell 事件
- `Microsoft-Windows-Sysmon/Operational` - Sysmon 事件（如果已安装）
- 更多...（使用 `ListChannels()` 发现）

## Sysmon 支持

此库包含对 Microsoft Sysmon 事件的全面支持。详细文档请参见 [SYSMON.md](docs/SYSMON.md)。

### 快速 Sysmon 示例

监控进程创建：
```go
if !wineventlog.IsSysmonInstalled() {
    log.Fatal("Sysmon 未安装")
}

query := wineventlog.NewSysmonQuery().ProcessCreate().Build()
subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("新进程: %s (PID: %d)\n",
            event.Image, event.ProcessId)
        fmt.Printf("  命令: %s\n", event.CommandLine)
        fmt.Printf("  父进程: %s\n", event.ParentImage)
        return nil
    },
    wineventlog.WithQuery(query),
)
subscriber.Start()
defer subscriber.Stop()
```

监控网络连接：
```go
query := wineventlog.NewSysmonQuery().NetworkConnect().Build()
subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("连接: %s:%d → %s:%d\n",
            event.SourceIp, event.SourcePort,
            event.DestinationIp, event.DestinationPort)
        return nil
    },
    wineventlog.WithQuery(query),
)
subscriber.Start()
defer subscriber.Stop()
```

有关全面的 Sysmon 文档和示例，请参见 [SYSMON.md](docs/SYSMON.md)。

## XPath 查询示例

```go
// 所有事件
"*"

// 特定事件 ID
"*[System[EventID=1074]]"

// 事件 ID 范围
"*[System[EventID>=1000 and EventID<=2000]]"

// 仅错误级别
"*[System[Level=2]]"

// 多个条件
"*[System[EventID=1074 and Level=4]]"

// 提供者过滤器
"*[System[Provider[@Name='Microsoft-Windows-Kernel-Power']]]"

// 时间范围
"*[System[TimeCreated[@SystemTime>='2024-01-01T00:00:00' and @SystemTime<='2024-12-31T23:59:59']]]"

// 复杂查询
"*[System[(EventID=1074 or EventID=6006) and Level<=3]]"
```

## 错误处理

所有函数遵循 Go 约定返回错误：

```go
reader, err := wineventlog.NewChannelReader("NonExistent")
if err != nil {
    // 处理错误（通道不存在、权限被拒绝等）
    log.Printf("创建读取器失败: %v", err)
    return
}
defer reader.Close()
```

常见错误：
- `ERROR_ACCESS_DENIED` - 权限不足（尝试以管理员身份运行）
- `ERROR_EVT_CHANNEL_NOT_FOUND` - 通道不存在
- `ERROR_NO_MORE_ITEMS` - 没有更多事件可读取
- `ERROR_INSUFFICIENT_BUFFER` - 内部缓冲区问题（通常自动处理）

## 资源管理

完成后始终关闭资源：

```go
// 事件
event, err := reader.Read()
// ... 使用事件
event.Close() // 重要！

// 查询和读取器
query, err := wineventlog.NewQuery(...)
defer query.Close()

// 订阅器
subscriber := wineventlog.NewSubscriber(...)
defer subscriber.Stop()

// 书签
bookmark, err := wineventlog.NewBookmark()
defer bookmark.Close()
```

## 性能提示

1. **批量读取** - 使用 `ReadBatch()` 而不是多次调用 `Read()`
2. **关闭事件** - 始终关闭事件以释放内存
3. **使用查询** - 在 API 级别过滤，而不是在 Go 中过滤
4. **高效定位** - 使用 `SeekToLast()` 获取最近的事件
5. **限制结果** - 对于大型日志，不要一次读取整个日志

## 示例

完整的工作示例请参见 [examples](examples/) 目录：

1. 列出所有通道
2. 从通道读取事件
3. 订阅实时事件
4. 使用过滤器查询
5. 导出事件到文件
6. 使用书签
7. 计数事件
8. 使用自定义查询订阅

## 跨平台支持

该库在非 Windows 平台上可以编译，但会返回 `errNotSupported` 错误。这允许您编写跨平台代码：

```go
events, err := wineventlog.ReadAllEvents("System")
if err != nil {
    if err.Error() == "wineventlog: not supported on this platform" {
        // 处理非 Windows 平台
        return
    }
    // 处理实际错误
}
```

## 测试

```bash
# 在 Windows 上运行测试
go test ./...

# 运行详细输出
go test -v ./...
```

注意：某些测试需要管理员权限。

## 许可证

MIT 许可证 - 详见 LICENSE 文件

## 贡献

欢迎贡献！请：

1. Fork 仓库
2. 创建功能分支
3. 进行更改
4. 如果适用，添加测试
5. 提交 pull request

## 支持

对于问题、疑问或贡献：
- GitHub Issues: https://github.com/Ricemug/wineventlog/issues
- 文档: https://pkg.go.dev/github.com/Ricemug/wineventlog

## 捐赠

如果您觉得这个项目有帮助，请考虑支持其开发：

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)

## 参考

- [Windows Event Log API 文档](https://docs.microsoft.com/en-us/windows/win32/wes/windows-event-log)
- [XPath 查询参考](https://docs.microsoft.com/en-us/windows/win32/wes/consuming-events)
- [Go syscall 包](https://pkg.go.dev/syscall)

## 更新日志

### v1.0.0 (初始版本)
- 完整的 Windows 事件日志 API 支持
- 订阅实时事件
- 查询历史事件
- 通道管理
- 书签支持
- 查询构建器
- 跨平台存根
- 全面的示例和文档
