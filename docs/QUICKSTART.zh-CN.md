# 快速入门指南

[English](QUICKSTART.md) | [繁體中文](QUICKSTART.zh-TW.md) | [简体中文](QUICKSTART.zh-CN.md)

本指南将帮助您在 5 分钟内开始使用 wineventlog 库。

## 安装

```bash
# 安装库
go get github.com/Ricemug/wineventlog

# 或在您的 go.mod 中添加
require github.com/Ricemug/wineventlog v1.0.0
```

## 基本使用方法

### 1. 读取最近的事件（最简单）

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 打开系统事件日志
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

    // 打印事件
    for i, event := range events {
        fmt.Printf("%d. EventID: %d from %s at %s\n",
            i+1,
            event.EventID,
            event.ProviderName,
            event.TimeCreated,
        )
        event.Close() // 重要：关闭每个事件
    }
}
```

### 2. 监控实时事件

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
    // 创建订阅者
    sub := wineventlog.NewSubscriber("System",
        func(event *wineventlog.Event) error {
            fmt.Printf("新事件: ID=%d, Provider=%s\n",
                event.EventID,
                event.ProviderName,
            )
            return nil
        },
    )

    // 开始监控
    if err := sub.Start(); err != nil {
        log.Fatal(err)
    }
    defer sub.Stop()

    fmt.Println("监控事件中... 按 Ctrl+C 停止")

    // 等待中断信号
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt)
    <-c
}
```

### 3. 筛选事件

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 构建查询以只查找错误事件（Level=2）
    query := wineventlog.NewQueryBuilder().
        Level(2).  // 仅错误
        Build()

    // 使用查询打开
    reader, err := wineventlog.NewChannelReader("System",
        wineventlog.WithQueryString(query),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()

    // 读取错误事件
    events, err := reader.ReadBatch(20)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("找到 %d 个错误事件:\n", len(events))
    for _, event := range events {
        fmt.Printf("  - EventID %d: %s\n",
            event.EventID,
            event.TimeCreated,
        )
        event.Close()
    }
}
```

### 4. 导出事件到文件

```go
package main

import (
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 将所有系统事件导出到文件
    err := wineventlog.ExportChannel("System", "system_backup.evtx")
    if err != nil {
        log.Fatal(err)
    }

    println("事件已成功导出！")
}
```

### 5. 列出所有频道

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    channels, err := wineventlog.ListChannels()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("找到 %d 个频道:\n", len(channels))
    for _, ch := range channels[:20] { // 显示前 20 个
        fmt.Printf("  - %s\n", ch)
    }
}
```

## 常见频道

- **System** - 系统事件（服务、驱动程序等）
- **Application** - 应用程序事件
- **Security** - 安全审核事件（需要管理员权限）
- **Setup** - 安装和设置事件
- **Microsoft-Windows-PowerShell/Operational** - PowerShell 活动

## 事件级别

筛选级别时：

- `1` = 严重
- `2` = 错误
- `3` = 警告
- `4` = 信息
- `5` = 详细信息

## 常见事件 ID

### 系统频道
- `1074` - 系统关机/重新启动
- `6005` - 事件日志服务已启动
- `6006` - 事件日志服务已停止
- `6008` - 意外关机
- `7036` - 服务启动/停止

### 安全频道（需要管理员权限）
- `4624` - 成功登录
- `4625` - 登录失败
- `4634` - 注销
- `4648` - 使用显式凭据登录
- `4672` - 已分配特殊权限

## 查询示例

```go
// 特定事件 ID
query := wineventlog.NewQueryBuilder().
    EventID(1074).
    Build()

// 事件 ID 范围
query := wineventlog.NewQueryBuilder().
    EventIDRange(1000, 2000).
    Build()

// 多重条件
query := wineventlog.NewQueryBuilder().
    EventID(1074).
    Level(4).
    Provider("Microsoft-Windows-Kernel-Power").
    Build()

// 时间范围（过去 24 小时）
now := time.Now()
yesterday := now.Add(-24 * time.Hour)
query := wineventlog.NewQueryBuilder().
    TimeRange(
        yesterday.Format(time.RFC3339),
        now.Format(time.RFC3339),
    ).
    Build()
```

## 资源管理

请务必记得关闭资源：

```go
// 使用后关闭事件
event, _ := reader.Read()
defer event.Close()

// 关闭读取器/查询
reader, _ := wineventlog.NewChannelReader("System")
defer reader.Close()

// 停止订阅者
sub := wineventlog.NewSubscriber(...)
defer sub.Stop()
```

## 错误处理

```go
reader, err := wineventlog.NewChannelReader("NonExistent")
if err != nil {
    // 常见错误：
    // - ERROR_ACCESS_DENIED: 需要管理员权限
    // - ERROR_EVT_CHANNEL_NOT_FOUND: 频道不存在
    log.Printf("错误: %v", err)
    return
}
```

## 下一步

1. 查看 [examples](examples/) 目录以获取完整示例
2. 阅读[完整 API 文档](../README.md)
3. 尝试监控不同的频道
4. 为您的用例构建自定义查询

## 常见陷阱

1. **管理员权限**：某些频道（例如 Security）需要管理员权限
2. **关闭事件**：务必关闭事件以防止内存泄漏
3. **大型日志**：不要一次读取整个大型日志，请使用批处理
4. **查询语法**：XPath 查询使用 XML 转义（`&gt;` 代表 `>`，`&lt;` 代表 `<`）

## 获取帮助

- 查看 [README](../README.md) 以获取完整文档
- 查看 [examples](examples/) 以获取可运行的代码
- 在 GitHub 上提交问题以报告错误或提问

祝您日志记录愉快！🎉

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
