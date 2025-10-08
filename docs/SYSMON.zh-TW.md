# Sysmon 支援

[English](SYSMON.md) | [繁體中文](SYSMON.zh-TW.md) | [简体中文](SYSMON.zh-CN.md)

本模組包含對 Microsoft Sysmon（系統監視器）事件的完整支援。

## 什麼是 Sysmon？

Sysmon（系統監視器）是一個 Windows 系統服務和裝置驅動程式，可將系統活動記錄到 Windows 事件日誌。它提供以下詳細資訊：

- 處理程序建立和終止
- 網路連線
- 檔案建立時間變更
- 登錄修改
- 映像（DLL/驅動程式）載入
- 以及更多...

下載 Sysmon：https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon

## 安裝檢查

```go
if !wineventlog.IsSysmonInstalled() {
    fmt.Println("Sysmon is not installed")
    return
}
```

## 支援的事件類型

| Event ID | Event Type | Description |
|----------|------------|-------------|
| 1 | Process Create | 處理程序建立 |
| 2 | File Creation Time | 檔案建立時間已變更 |
| 3 | Network Connect | 偵測到網路連線 |
| 4 | Sysmon Service State | Sysmon 服務狀態已變更 |
| 5 | Process Terminate | 處理程序已終止 |
| 6 | Driver Load | 驅動程式已載入 |
| 7 | Image Load | 映像（DLL）已載入 |
| 8 | Create Remote Thread | 建立遠端執行緒 |
| 9 | Raw Access Read | 原始磁碟存取 |
| 10 | Process Access | 處理程序已存取 |
| 11 | File Create | 檔案已建立 |
| 12 | Registry Event | 登錄物件已新增/刪除 |
| 13 | Registry Set Value | 登錄值已設定 |
| 14 | Registry Rename | 登錄物件已重新命名 |
| 15 | File Stream Create | 建立替代資料流 |
| 16 | Service Config Change | Sysmon 設定已變更 |
| 17 | Pipe Event | 建立具名管道 |
| 18 | Pipe Connected | 具名管道已連線 |
| 19 | WMI Event | WMI 事件 |
| 20 | WMI Event Filter | WMI 事件篩選器 |
| 21 | WMI Event Consumer | WMI 事件取用者 |
| 22 | DNS Query | DNS 查詢 |
| 23 | File Delete | 檔案刪除 |
| 24 | Clipboard Change | 剪貼簿內容已變更 |
| 25 | Process Tampering | 處理程序映像竄改 |
| 26 | File Delete Detected | 偵測到檔案刪除 |
| 27 | File Block Executable | 檔案封鎖可執行檔 |
| 28 | File Block Shredding | 檔案封鎖粉碎 |
| 29 | File Executable Detected | 偵測到可執行檔 |

## 基本用法

### 訂閱所有 Sysmon 事件

```go
subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("%s: %s\n", event.EventType, event.Image)
        return nil
    },
)

subscriber.Start()
defer subscriber.Stop()
```

### 監視處理程序建立

```go
query := wineventlog.NewSysmonQuery().ProcessCreate().Build()

subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("New Process: %s\n", event.Image)
        fmt.Printf("  PID: %d\n", event.ProcessId)
        fmt.Printf("  Command: %s\n", event.CommandLine)
        fmt.Printf("  User: %s\n", event.User)
        fmt.Printf("  Parent: %s (PID: %d)\n",
            event.ParentImage, event.ParentProcessId)

        // File hashes
        for algo, hash := range event.Hashes {
            fmt.Printf("  %s: %s\n", algo, hash)
        }

        return nil
    },
    wineventlog.WithQuery(query),
)

subscriber.Start()
defer subscriber.Stop()
```

### 監視網路連線

```go
query := wineventlog.NewSysmonQuery().NetworkConnect().Build()

subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("Network: %s:%d → %s:%d (%s)\n",
            event.SourceIp, event.SourcePort,
            event.DestinationIp, event.DestinationPort,
            event.Protocol,
        )
        fmt.Printf("  Process: %s (PID: %d)\n",
            event.Image, event.ProcessId)
        return nil
    },
    wineventlog.WithQuery(query),
)

subscriber.Start()
defer subscriber.Stop()
```

### 監視 DNS 查詢

```go
query := wineventlog.NewSysmonQuery().DnsQuery().Build()

subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("DNS Query: %s → %s\n",
            event.QueryName,
            event.QueryResults,
        )
        return nil
    },
    wineventlog.WithQuery(query),
)

subscriber.Start()
defer subscriber.Stop()
```

### 監視檔案建立

```go
query := wineventlog.NewSysmonQuery().FileCreate().Build()

subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("File Created: %s\n", event.TargetFilename)
        fmt.Printf("  By: %s (PID: %d)\n",
            event.Image, event.ProcessId)
        return nil
    },
    wineventlog.WithQuery(query),
)

subscriber.Start()
defer subscriber.Stop()
```

### 監視登錄變更

```go
// Registry events are IDs 12, 13, 14
query := "*[System[(EventID=12 or EventID=13 or EventID=14)]]"

subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        fmt.Printf("Registry %s: %s\n",
            event.EventTypeRegistry,
            event.TargetObject,
        )
        if event.Details != "" {
            fmt.Printf("  Value: %s\n", event.Details)
        }
        return nil
    },
    wineventlog.WithQuery(query),
)

subscriber.Start()
defer subscriber.Stop()
```

## 讀取歷史事件

```go
// Read last 100 process creation events
query := wineventlog.NewSysmonQuery().ProcessCreate().Build()

events, err := wineventlog.ReadSysmonEvents(query)
if err != nil {
    log.Fatal(err)
}

for _, event := range events {
    fmt.Printf("%s: %s\n", event.UtcTime, event.Image)
    event.Close()
}
```

## SysmonEvent 結構

```go
type SysmonEvent struct {
    *Event // Base event

    // Common fields
    EventType     string
    UtcTime       time.Time
    ProcessGuid   string
    ProcessId     uint32
    Image         string

    // Process Create (Event ID 1)
    CommandLine       string
    CurrentDirectory  string
    User              string
    LogonGuid         string
    LogonId           string
    IntegrityLevel    string
    Hashes            map[string]string // MD5, SHA256, etc.
    ParentProcessGuid string
    ParentProcessId   uint32
    ParentImage       string
    ParentCommandLine string

    // Network Connect (Event ID 3)
    Protocol            string
    Initiated           bool
    SourceIp            string
    SourcePort          uint16
    DestinationIp       string
    DestinationPort     uint16
    DestinationHostname string

    // Image Load (Event ID 7)
    ImageLoaded     string
    Signed          bool
    Signature       string
    SignatureStatus string

    // Registry (Event IDs 12, 13, 14)
    TargetObject string
    Details      string

    // File Create (Event ID 11)
    TargetFilename  string
    CreationUtcTime time.Time

    // DNS Query (Event ID 22)
    QueryName    string
    QueryStatus  string
    QueryResults string

    // Raw event data (all fields)
    RawData map[string]string
}
```

## 查詢建構器

```go
query := wineventlog.NewSysmonQuery().
    ProcessCreate().
    Build()

// Or for network connections
query := wineventlog.NewSysmonQuery().
    NetworkConnect().
    Build()

// Or for DNS queries
query := wineventlog.NewSysmonQuery().
    DnsQuery().
    Build()
```

## 進階範例：威脅偵測

```go
subscriber := wineventlog.NewSysmonSubscriber(
    func(event *wineventlog.SysmonEvent) error {
        // Detect PowerShell with encoded commands
        if event.EventID == wineventlog.SysmonEventProcessCreate {
            cmd := strings.ToLower(event.CommandLine)

            if strings.Contains(cmd, "powershell") &&
               strings.Contains(cmd, "-encodedcommand") {
                fmt.Printf("⚠️  Suspicious: Encoded PowerShell\n")
                fmt.Printf("   Command: %s\n", event.CommandLine)
                fmt.Printf("   User: %s\n", event.User)
            }

            // Detect Office spawning shells
            parent := strings.ToLower(event.ParentImage)
            if strings.Contains(parent, "winword.exe") ||
               strings.Contains(parent, "excel.exe") {
                if strings.Contains(cmd, "powershell") ||
                   strings.Contains(cmd, "cmd.exe") {
                    fmt.Printf("⚠️  Suspicious: Office spawning shell\n")
                    fmt.Printf("   Parent: %s\n", event.ParentImage)
                    fmt.Printf("   Child: %s\n", event.Image)
                }
            }
        }

        // Detect connections to suspicious IPs/domains
        if event.EventID == wineventlog.SysmonEventNetworkConnect {
            if isSuspiciousIP(event.DestinationIp) {
                fmt.Printf("⚠️  Suspicious: Connection to known bad IP\n")
                fmt.Printf("   Destination: %s:%d\n",
                    event.DestinationIp, event.DestinationPort)
                fmt.Printf("   Process: %s\n", event.Image)
            }
        }

        return nil
    },
)

subscriber.Start()
defer subscriber.Stop()
```

## 效能提示

1. **使用特定查詢** - 在 API 層級進行篩選
2. **關閉事件** - 務必關閉事件以釋放記憶體
3. **批次處理** - 批次處理事件以獲得更好的效能
4. **使用索引** - 存取 RawData map 以取得自訂欄位

## 常見使用案例

### 安全監控
- 監視處理程序建立以偵測可疑的可執行檔
- 追蹤到已知惡意 IP 的網路連線
- 偵測登錄持久性機制
- 監視敏感目錄中的檔案建立

### 鑑識分析
- 追蹤處理程序執行時間軸
- 重建網路活動
- 分析檔案系統變更
- 識別橫向移動

### 效能分析
- 監視處理程序資源使用情況
- 追蹤 DLL 載入模式
- 分析網路流量模式
- 識別 I/O 密集型操作

### 合規性
- 稽核處理程序執行
- 追蹤特權操作
- 監視設定變更
- 記錄安全相關事件

## 疑難排解

### Sysmon 未安裝
```go
if !wineventlog.IsSysmonInstalled() {
    fmt.Println("Please install Sysmon")
    fmt.Println("Download: https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon")
}
```

### 未收到事件
- 檢查 Sysmon 設定（sysmonconfig.xml）
- 確認 Sysmon 服務正在執行
- 檢查事件日誌通道權限
- 確保查詢篩選器正確

### 欄位遺失
- 某些欄位可能為空，取決於 Sysmon 版本
- 使用 RawData map 存取所有可用欄位
- 檢查 Sysmon 設定以包含欄位

## Sysmon 設定

基本 Sysmon 設定範例：

```xml
<Sysmon schemaversion="4.90">
  <EventFiltering>
    <!-- Log all process creation -->
    <ProcessCreate onmatch="include"/>

    <!-- Log all network connections -->
    <NetworkConnect onmatch="include"/>

    <!-- Log DNS queries -->
    <DnsQuery onmatch="include"/>

    <!-- Log file creation in specific directories -->
    <FileCreate onmatch="include">
      <TargetFilename condition="contains">C:\Users</TargetFilename>
    </FileCreate>
  </EventFiltering>
</Sysmon>
```

安裝指令：
```cmd
sysmon64.exe -accepteula -i sysmonconfig.xml
```

## 參考資料

- [Sysmon Documentation](https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon)
- [Sysmon Configuration Examples](https://github.com/SwiftOnSecurity/sysmon-config)
- [Event ID Reference](https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon#events)

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
