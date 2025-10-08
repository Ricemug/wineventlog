# 快速入門指南

[English](QUICKSTART.md) | [繁體中文](QUICKSTART.zh-TW.md) | [简体中文](QUICKSTART.zh-CN.md)

本指南將幫助您在 5 分鐘內開始使用 wineventlog 函式庫。

## 安裝

```bash
# 安裝函式庫
go get github.com/Ricemug/wineventlog

# 或在您的 go.mod 中新增
require github.com/Ricemug/wineventlog v1.0.0
```

## 基本使用方法

### 1. 讀取最近的事件（最簡單）

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 開啟系統事件記錄
    reader, err := wineventlog.NewChannelReader("System")
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()

    // 讀取最後 10 個事件
    events, err := reader.ReadBatch(10)
    if err != nil {
        log.Fatal(err)
    }

    // 列印事件
    for i, event := range events {
        fmt.Printf("%d. EventID: %d from %s at %s\n",
            i+1,
            event.EventID,
            event.ProviderName,
            event.TimeCreated,
        )
        event.Close() // 重要：關閉每個事件
    }
}
```

### 2. 監控即時事件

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
    // 建立訂閱者
    sub := wineventlog.NewSubscriber("System",
        func(event *wineventlog.Event) error {
            fmt.Printf("新事件: ID=%d, Provider=%s\n",
                event.EventID,
                event.ProviderName,
            )
            return nil
        },
    )

    // 開始監控
    if err := sub.Start(); err != nil {
        log.Fatal(err)
    }
    defer sub.Stop()

    fmt.Println("監控事件中... 按 Ctrl+C 停止")

    // 等待中斷訊號
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt)
    <-c
}
```

### 3. 篩選事件

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 建立查詢以只尋找錯誤事件（Level=2）
    query := wineventlog.NewQueryBuilder().
        Level(2).  // 僅錯誤
        Build()

    // 使用查詢開啟
    reader, err := wineventlog.NewChannelReader("System",
        wineventlog.WithQueryString(query),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()

    // 讀取錯誤事件
    events, err := reader.ReadBatch(20)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("找到 %d 個錯誤事件:\n", len(events))
    for _, event := range events {
        fmt.Printf("  - EventID %d: %s\n",
            event.EventID,
            event.TimeCreated,
        )
        event.Close()
    }
}
```

### 4. 匯出事件到檔案

```go
package main

import (
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 將所有系統事件匯出到檔案
    err := wineventlog.ExportChannel("System", "system_backup.evtx")
    if err != nil {
        log.Fatal(err)
    }

    println("事件已成功匯出！")
}
```

### 5. 列出所有頻道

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

    fmt.Printf("找到 %d 個頻道:\n", len(channels))
    for _, ch := range channels[:20] { // 顯示前 20 個
        fmt.Printf("  - %s\n", ch)
    }
}
```

## 常見頻道

- **System** - 系統事件（服務、驅動程式等）
- **Application** - 應用程式事件
- **Security** - 安全稽核事件（需要管理員權限）
- **Setup** - 安裝和設定事件
- **Microsoft-Windows-PowerShell/Operational** - PowerShell 活動

## 事件層級

篩選層級時：

- `1` = 嚴重
- `2` = 錯誤
- `3` = 警告
- `4` = 資訊
- `5` = 詳細資訊

## 常見事件 ID

### 系統頻道
- `1074` - 系統關機/重新啟動
- `6005` - 事件記錄服務已啟動
- `6006` - 事件記錄服務已停止
- `6008` - 意外關機
- `7036` - 服務啟動/停止

### 安全頻道（需要管理員權限）
- `4624` - 成功登入
- `4625` - 登入失敗
- `4634` - 登出
- `4648` - 使用明確認證登入
- `4672` - 已指派特殊權限

## 查詢範例

```go
// 特定事件 ID
query := wineventlog.NewQueryBuilder().
    EventID(1074).
    Build()

// 事件 ID 範圍
query := wineventlog.NewQueryBuilder().
    EventIDRange(1000, 2000).
    Build()

// 多重條件
query := wineventlog.NewQueryBuilder().
    EventID(1074).
    Level(4).
    Provider("Microsoft-Windows-Kernel-Power").
    Build()

// 時間範圍（過去 24 小時）
now := time.Now()
yesterday := now.Add(-24 * time.Hour)
query := wineventlog.NewQueryBuilder().
    TimeRange(
        yesterday.Format(time.RFC3339),
        now.Format(time.RFC3339),
    ).
    Build()
```

## 資源管理

請務必記得關閉資源：

```go
// 使用後關閉事件
event, _ := reader.Read()
defer event.Close()

// 關閉讀取器/查詢
reader, _ := wineventlog.NewChannelReader("System")
defer reader.Close()

// 停止訂閱者
sub := wineventlog.NewSubscriber(...)
defer sub.Stop()
```

## 錯誤處理

```go
reader, err := wineventlog.NewChannelReader("NonExistent")
if err != nil {
    // 常見錯誤：
    // - ERROR_ACCESS_DENIED: 需要管理員權限
    // - ERROR_EVT_CHANNEL_NOT_FOUND: 頻道不存在
    log.Printf("錯誤: %v", err)
    return
}
```

## 下一步

1. 查看 [examples](examples/) 目錄以獲取完整範例
2. 閱讀[完整 API 文件](../README.md)
3. 嘗試監控不同的頻道
4. 為您的使用案例建立自訂查詢

## 常見陷阱

1. **管理員權限**：某些頻道（例如 Security）需要管理員權限
2. **關閉事件**：務必關閉事件以防止記憶體洩漏
3. **大型記錄**：不要一次讀取整個大型記錄，請使用批次處理
4. **查詢語法**：XPath 查詢使用 XML 跳脫（`&gt;` 代表 `>`，`&lt;` 代表 `<`）

## 取得協助

- 查看 [README](../README.md) 以獲取完整文件
- 查看 [examples](examples/) 以獲取可運作的程式碼
- 在 GitHub 上提出問題以報告錯誤或提問

祝您記錄愉快！🎉

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
