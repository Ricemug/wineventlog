# Windows 事件日誌 Go API

[English](README.md) | [繁體中文](README.zh-TW.md) | [简体中文](README.zh-CN.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/Ricemug/wineventlog.svg)](https://pkg.go.dev/github.com/Ricemug/wineventlog)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Ko-fi](https://img.shields.io/badge/Support-Ko--fi-red?logo=ko-fi)](https://ko-fi.com/ivanh0906)

一個全面且可用於生產環境的 Go 函式庫，用於處理 Windows 事件日誌。本函式庫提供簡潔、符合 Go 語言慣例的介面來操作 Windows 事件日誌 API (wevtapi.dll)。

## 功能特色

- ✅ **訂閱即時事件** - 監控事件日誌中發生的事件
- ✅ **查詢歷史事件** - 使用 XPath 查詢搜尋和篩選過去的事件
- ✅ **通道管理** - 列出、清除和匯出事件日誌通道
- ✅ **書籤支援** - 從特定位置繼續讀取
- ✅ **查詢建構器** - 輕鬆建構複雜的 XPath 查詢
- ✅ **完整事件詳情** - 存取所有事件屬性 (XML、結構化資料)
- ✅ **Sysmon 支援** - 全面支援 Sysmon 事件並提供專門的解析功能
- ✅ **跨平台存根** - 可在非 Windows 平台上編譯 (會回傳錯誤)
- ✅ **可用於生產環境** - 適當的錯誤處理和資源清理

## 安裝

```bash
go get github.com/Ricemug/wineventlog
```

## 系統需求

- Windows 作業系統
- Go 1.21 或更新版本
- 某些操作可能需要管理員權限 (例如 Security 日誌)

## 快速開始

### 讀取最近的事件

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // 建立 System 通道的讀取器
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

    for _, event := range events {
        fmt.Printf("EventID: %d | Time: %s | Provider: %s\n",
            event.EventID,
            event.TimeCreated,
            event.ProviderName,
        )
        event.Close()
    }
}
```

### 訂閱即時事件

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
    // 建立訂閱器
    subscriber := wineventlog.NewSubscriber("System",
        func(event *wineventlog.Event) error {
            fmt.Printf("New event: %d from %s\n",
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

### 使用篩選器查詢

```go
// 建構查詢
query := wineventlog.NewQueryBuilder().
    EventID(1074).              // 特定事件 ID
    Level(2).                   // 錯誤層級
    Provider("Microsoft-Windows-System").
    Build()

// 使用查詢建立讀取器
reader, err := wineventlog.NewChannelReader("System",
    wineventlog.WithQueryString(query),
)
if err != nil {
    log.Fatal(err)
}
defer reader.Close()

// 讀取符合條件的事件
events, err := reader.ReadBatch(100)
// ... 處理事件
```

## API 文件

### 核心類型

#### Event (事件)

代表一個 Windows 事件日誌事件。

```go
type Event struct {
    ProviderName  string    // 事件提供者
    EventID       uint16    // 事件 ID
    Level         uint8     // 事件層級 (1-5)
    TimeCreated   time.Time // 事件時間戳記
    EventRecordID uint64    // 唯一記錄 ID
    Channel       string    // 通道名稱
    Computer      string    // 電腦名稱
    XML           string    // 完整事件 XML
    // ... 更多欄位
}
```

**方法：**
- `Close() error` - 關閉事件控制代碼
- `GetEventData() (map[string]string, error)` - 將事件資料提取為鍵值對
- `String() string` - 人類可讀的表示方式

#### Subscriber (訂閱器)

訂閱通道的即時事件。

```go
subscriber := wineventlog.NewSubscriber(channel, callback, opts...)
err := subscriber.Start()
// ... 事件會傳遞給回呼函數
subscriber.Stop()
```

**選項：**
- `WithQuery(query string)` - 使用 XPath 查詢篩選事件

#### Query (查詢)

從通道查詢歷史事件。

```go
query, err := wineventlog.NewQuery(channel, opts...)
event, err := query.Next(timeout)
events, err := query.GetEvents(maxEvents, timeout)
query.Close()
```

**方法：**
- `Next(timeout uint32) (*Event, error)` - 取得下一個事件
- `GetEvents(maxEvents int, timeout uint32) ([]*Event, error)` - 取得批次事件
- `Seek(position int64, flags uint32) error` - 移動到指定位置
- `SeekToFirst() error` - 移動到第一個事件
- `SeekToLast() error` - 移動到最後一個事件
- `Close() error` - 關閉查詢控制代碼

#### QueryBuilder (查詢建構器)

輕鬆建構 XPath 查詢。

```go
query := wineventlog.NewQueryBuilder().
    EventID(1000).                    // 單一事件 ID
    EventIDRange(1000, 2000).        // 事件 ID 範圍
    Level(2).                         // 錯誤層級
    Provider("ProviderName").         // 提供者篩選
    TimeRange(startTime, endTime).   // 時間範圍
    Build()
```

#### ChannelReader (通道讀取器)

簡化的事件讀取介面。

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
// 清除並備份
err := wineventlog.ClearChannel("System", "backup.evtx")

// 清除不備份
err := wineventlog.ClearChannel("System")
```

#### 匯出通道

```go
// 匯出所有事件
err := wineventlog.ExportChannel("System", "export.evtx")

// 使用查詢匯出
query := "*[System[Level=2]]" // 僅錯誤
err := wineventlog.ExportChannel("System", "errors.evtx", query)
```

#### 讀取所有事件

```go
// 從通道讀取所有事件
events, err := wineventlog.ReadAllEvents("Application")

// 使用查詢讀取
events, err := wineventlog.ReadAllEvents("System",
    "*[System[EventID=1074]]")
```

#### 計數事件

```go
// 計算所有事件
count, err := wineventlog.CountEvents("System")

// 使用查詢計算
count, err := wineventlog.CountEvents("System",
    "*[System[Level=2]]")
```

### 書籤

書籤允許您儲存在事件日誌中的位置並稍後繼續。

```go
// 建立書籤
bookmark, err := wineventlog.NewBookmark()
defer bookmark.Close()

// 使用事件更新書籤
err = bookmark.Update(event)

// 取得書籤 XML (儲存這個)
xml, err := bookmark.GetXML()

// 稍後，還原書籤
bookmark, err = wineventlog.NewBookmark(xml)
```

## 事件層級

- `1` - 嚴重
- `2` - 錯誤
- `3` - 警告
- `4` - 資訊
- `5` - 詳細資訊

## 常見通道

- `System` - 系統事件
- `Application` - 應用程式事件
- `Security` - 安全性稽核事件 (需要管理員權限)
- `Setup` - 安裝事件
- `Microsoft-Windows-PowerShell/Operational` - PowerShell 事件
- `Microsoft-Windows-Sysmon/Operational` - Sysmon 事件 (如已安裝)
- 還有更多... (使用 `ListChannels()` 探索)

## Sysmon 支援

本函式庫包含對 Microsoft Sysmon 事件的全面支援。詳細文件請參閱 [SYSMON.md](docs/SYSMON.md)。

### Sysmon 快速範例

監控行程建立：
```go
if !wineventlog.IsSysmonInstalled() {
    log.Fatal("Sysmon is not installed")
}

query := wineventlog.NewSysmonQuery().ProcessCreate().Build()
subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("New Process: %s (PID: %d)\n",
            event.Image, event.ProcessId)
        fmt.Printf("  Command: %s\n", event.CommandLine)
        fmt.Printf("  Parent: %s\n", event.ParentImage)
        return nil
    },
    wineventlog.WithQuery(query),
)
subscriber.Start()
defer subscriber.Stop()
```

監控網路連線：
```go
query := wineventlog.NewSysmonQuery().NetworkConnect().Build()
subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("Connection: %s:%d → %s:%d\n",
            event.SourceIp, event.SourcePort,
            event.DestinationIp, event.DestinationPort)
        return nil
    },
    wineventlog.WithQuery(query),
)
subscriber.Start()
defer subscriber.Stop()
```

完整的 Sysmon 文件和範例請參閱 [SYSMON.md](docs/SYSMON.md)。

## XPath 查詢範例

```go
// 所有事件
"*"

// 特定事件 ID
"*[System[EventID=1074]]"

// 事件 ID 範圍
"*[System[EventID>=1000 and EventID<=2000]]"

// 僅錯誤層級
"*[System[Level=2]]"

// 多個條件
"*[System[EventID=1074 and Level=4]]"

// 提供者篩選
"*[System[Provider[@Name='Microsoft-Windows-Kernel-Power']]]"

// 時間範圍
"*[System[TimeCreated[@SystemTime>='2024-01-01T00:00:00' and @SystemTime<='2024-12-31T23:59:59']]]"

// 複雜查詢
"*[System[(EventID=1074 or EventID=6006) and Level<=3]]"
```

## 錯誤處理

所有函數遵循 Go 的慣例回傳錯誤：

```go
reader, err := wineventlog.NewChannelReader("NonExistent")
if err != nil {
    // 處理錯誤 (通道不存在、權限被拒等)
    log.Printf("Failed to create reader: %v", err)
    return
}
defer reader.Close()
```

常見錯誤：
- `ERROR_ACCESS_DENIED` - 權限不足 (嘗試以管理員身分執行)
- `ERROR_EVT_CHANNEL_NOT_FOUND` - 通道不存在
- `ERROR_NO_MORE_ITEMS` - 沒有更多事件可讀取
- `ERROR_INSUFFICIENT_BUFFER` - 內部緩衝區問題 (通常會自動處理)

## 資源管理

使用完畢後務必關閉資源：

```go
// 事件
event, err := reader.Read()
// ... 使用事件
event.Close() // 重要！

// 查詢和讀取器
query, err := wineventlog.NewQuery(...)
defer query.Close()

// 訂閱器
subscriber := wineventlog.NewSubscriber(...)
defer subscriber.Stop()

// 書籤
bookmark, err := wineventlog.NewBookmark()
defer bookmark.Close()
```

## 效能提示

1. **批次讀取** - 使用 `ReadBatch()` 而不是多次呼叫 `Read()`
2. **關閉事件** - 務必關閉事件以釋放記憶體
3. **使用查詢** - 在 API 層級篩選而不是在 Go 中篩選
4. **有效率地移動** - 使用 `SeekToLast()` 取得最近的事件
5. **限制結果** - 對於大型日誌，不要一次讀取整個日誌

## 範例

完整的工作範例請參閱 [examples](examples/) 目錄：

1. 列出所有通道
2. 從通道讀取事件
3. 訂閱即時事件
4. 使用篩選器查詢
5. 匯出事件到檔案
6. 使用書籤
7. 計數事件
8. 使用自訂查詢訂閱

## 跨平台支援

本函式庫可在非 Windows 平台上編譯，但會回傳 `errNotSupported` 錯誤。這讓您可以撰寫跨平台程式碼：

```go
events, err := wineventlog.ReadAllEvents("System")
if err != nil {
    if err.Error() == "wineventlog: not supported on this platform" {
        // 處理非 Windows 平台
        return
    }
    // 處理實際錯誤
}
```

## 測試

```bash
# 在 Windows 上執行測試
go test ./...

# 以詳細輸出執行
go test -v ./...
```

注意：某些測試需要管理員權限。

## 授權條款

MIT License - 詳情請見 LICENSE 檔案

## 貢獻

歡迎貢獻！請：

1. Fork 此儲存庫
2. 建立功能分支
3. 進行您的變更
4. 如適用請新增測試
5. 提交 pull request

## 支援

如有問題、疑問或貢獻：
- GitHub Issues: https://github.com/Ricemug/wineventlog/issues
- 文件：https://pkg.go.dev/github.com/Ricemug/wineventlog

## 贊助

如果您覺得本專案有幫助，請考慮支持其開發：

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)

## 參考資料

- [Windows Event Log API 文件](https://docs.microsoft.com/en-us/windows/win32/wes/windows-event-log)
- [XPath 查詢參考](https://docs.microsoft.com/en-us/windows/win32/wes/consuming-events)
- [Go syscall 套件](https://pkg.go.dev/syscall)

## 更新日誌

### v1.0.0 (首次發布)
- 完整的 Windows 事件日誌 API 支援
- 訂閱即時事件
- 查詢歷史事件
- 通道管理
- 書籤支援
- 查詢建構器
- 跨平台存根
- 完整的範例和文件
