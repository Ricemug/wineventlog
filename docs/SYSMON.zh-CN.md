# Sysmon 支持

[English](SYSMON.md) | [繁體中文](SYSMON.zh-TW.md) | [简体中文](SYSMON.zh-CN.md)

本模块包含对 Microsoft Sysmon（系统监视器）事件的完整支持。

## 什么是 Sysmon？

Sysmon（系统监视器）是一个 Windows 系统服务和设备驱动程序，可将系统活动记录到 Windows 事件日志。它提供以下详细信息：

- 进程创建和终止
- 网络连接
- 文件创建时间更改
- 注册表修改
- 映像（DLL/驱动程序）加载
- 以及更多...

下载 Sysmon：https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon

## 安装检查

```go
if !wineventlog.IsSysmonInstalled() {
    fmt.Println("Sysmon is not installed")
    return
}
```

## 支持的事件类型

| Event ID | Event Type | Description |
|----------|------------|-------------|
| 1 | Process Create | 进程创建 |
| 2 | File Creation Time | 文件创建时间已更改 |
| 3 | Network Connect | 检测到网络连接 |
| 4 | Sysmon Service State | Sysmon 服务状态已更改 |
| 5 | Process Terminate | 进程已终止 |
| 6 | Driver Load | 驱动程序已加载 |
| 7 | Image Load | 映像（DLL）已加载 |
| 8 | Create Remote Thread | 创建远程线程 |
| 9 | Raw Access Read | 原始磁盘访问 |
| 10 | Process Access | 进程已访问 |
| 11 | File Create | 文件已创建 |
| 12 | Registry Event | 注册表对象已添加/删除 |
| 13 | Registry Set Value | 注册表值已设置 |
| 14 | Registry Rename | 注册表对象已重命名 |
| 15 | File Stream Create | 创建备用数据流 |
| 16 | Service Config Change | Sysmon 配置已更改 |
| 17 | Pipe Event | 创建命名管道 |
| 18 | Pipe Connected | 命名管道已连接 |
| 19 | WMI Event | WMI 事件 |
| 20 | WMI Event Filter | WMI 事件筛选器 |
| 21 | WMI Event Consumer | WMI 事件使用者 |
| 22 | DNS Query | DNS 查询 |
| 23 | File Delete | 文件删除 |
| 24 | Clipboard Change | 剪贴板内容已更改 |
| 25 | Process Tampering | 进程映像篡改 |
| 26 | File Delete Detected | 检测到文件删除 |
| 27 | File Block Executable | 文件阻止可执行文件 |
| 28 | File Block Shredding | 文件阻止粉碎 |
| 29 | File Executable Detected | 检测到可执行文件 |

## 基本用法

### 订阅所有 Sysmon 事件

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

### 监视进程创建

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

### 监视网络连接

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

### 监视 DNS 查询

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

### 监视文件创建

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

### 监视注册表更改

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

## 读取历史事件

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

## SysmonEvent 结构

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

## 查询构建器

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

## 高级示例：威胁检测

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

## 性能提示

1. **使用特定查询** - 在 API 层级进行筛选
2. **关闭事件** - 务必关闭事件以释放内存
3. **批处理** - 批处理事件以获得更好的性能
4. **使用索引** - 访问 RawData map 以获取自定义字段

## 常见使用案例

### 安全监控
- 监视进程创建以检测可疑的可执行文件
- 跟踪到已知恶意 IP 的网络连接
- 检测注册表持久性机制
- 监视敏感目录中的文件创建

### 取证分析
- 跟踪进程执行时间线
- 重建网络活动
- 分析文件系统更改
- 识别横向移动

### 性能分析
- 监视进程资源使用情况
- 跟踪 DLL 加载模式
- 分析网络流量模式
- 识别 I/O 密集型操作

### 合规性
- 审计进程执行
- 跟踪特权操作
- 监视配置更改
- 记录安全相关事件

## 故障排除

### Sysmon 未安装
```go
if !wineventlog.IsSysmonInstalled() {
    fmt.Println("Please install Sysmon")
    fmt.Println("Download: https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon")
}
```

### 未收到事件
- 检查 Sysmon 配置（sysmonconfig.xml）
- 确认 Sysmon 服务正在运行
- 检查事件日志通道权限
- 确保查询筛选器正确

### 字段缺失
- 某些字段可能为空，取决于 Sysmon 版本
- 使用 RawData map 访问所有可用字段
- 检查 Sysmon 配置以包含字段

## Sysmon 配置

基本 Sysmon 配置示例：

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

安装命令：
```cmd
sysmon64.exe -accepteula -i sysmonconfig.xml
```

## 参考资料

- [Sysmon Documentation](https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon)
- [Sysmon Configuration Examples](https://github.com/SwiftOnSecurity/sysmon-config)
- [Event ID Reference](https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon#events)

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
