# Sysmon Support

[English](SYSMON.md) | [繁體中文](SYSMON.zh-TW.md) | [简体中文](SYSMON.zh-CN.md)

This module includes comprehensive support for Microsoft Sysmon (System Monitor) events.

## What is Sysmon?

Sysmon (System Monitor) is a Windows system service and device driver that logs system activity to the Windows event log. It provides detailed information about:

- Process creation and termination
- Network connections
- File creation time changes
- Registry modifications
- Image (DLL/driver) loading
- And much more...

Download Sysmon: https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon

## Installation Check

```go
if !wineventlog.IsSysmonInstalled() {
    fmt.Println("Sysmon is not installed")
    return
}
```

## Supported Event Types

| Event ID | Event Type | Description |
|----------|------------|-------------|
| 1 | Process Create | Process creation |
| 2 | File Creation Time | File creation time changed |
| 3 | Network Connect | Network connection detected |
| 4 | Sysmon Service State | Sysmon service state changed |
| 5 | Process Terminate | Process terminated |
| 6 | Driver Load | Driver loaded |
| 7 | Image Load | Image (DLL) loaded |
| 8 | Create Remote Thread | Remote thread created |
| 9 | Raw Access Read | Raw disk access |
| 10 | Process Access | Process accessed |
| 11 | File Create | File created |
| 12 | Registry Event | Registry object added/deleted |
| 13 | Registry Set Value | Registry value set |
| 14 | Registry Rename | Registry object renamed |
| 15 | File Stream Create | Alternate data stream created |
| 16 | Service Config Change | Sysmon configuration changed |
| 17 | Pipe Event | Named pipe created |
| 18 | Pipe Connected | Named pipe connected |
| 19 | WMI Event | WMI event |
| 20 | WMI Event Filter | WMI event filter |
| 21 | WMI Event Consumer | WMI event consumer |
| 22 | DNS Query | DNS query |
| 23 | File Delete | File delete |
| 24 | Clipboard Change | Clipboard content changed |
| 25 | Process Tampering | Process image tampering |
| 26 | File Delete Detected | File delete detected |
| 27 | File Block Executable | File block executable |
| 28 | File Block Shredding | File block shredding |
| 29 | File Executable Detected | File executable detected |

## Basic Usage

### Subscribe to All Sysmon Events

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

### Monitor Process Creation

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

### Monitor Network Connections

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

### Monitor DNS Queries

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

### Monitor File Creation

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

### Monitor Registry Changes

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

## Read Historical Events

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

## SysmonEvent Structure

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

## Query Builder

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

## Advanced Example: Threat Detection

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

## Performance Tips

1. **Use specific queries** - Filter at the API level
2. **Close events** - Always close events to free memory
3. **Batch processing** - Process events in batches for better performance
4. **Use indexes** - Access RawData map for custom fields

## Common Use Cases

### Security Monitoring
- Monitor process creation for suspicious executables
- Track network connections to known malicious IPs
- Detect registry persistence mechanisms
- Monitor file creation in sensitive directories

### Forensics
- Track process execution timeline
- Reconstruct network activity
- Analyze file system changes
- Identify lateral movement

### Performance Analysis
- Monitor process resource usage
- Track DLL loading patterns
- Analyze network traffic patterns
- Identify I/O intensive operations

### Compliance
- Audit process execution
- Track privileged operations
- Monitor configuration changes
- Log security-relevant events

## Troubleshooting

### Sysmon Not Installed
```go
if !wineventlog.IsSysmonInstalled() {
    fmt.Println("Please install Sysmon")
    fmt.Println("Download: https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon")
}
```

### No Events Received
- Check Sysmon configuration (sysmonconfig.xml)
- Verify Sysmon service is running
- Check event log channel permissions
- Ensure query filter is correct

### Missing Fields
- Some fields may be empty depending on Sysmon version
- Use RawData map to access all available fields
- Check Sysmon configuration for field inclusion

## Sysmon Configuration

Example basic Sysmon configuration:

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

Install with:
```cmd
sysmon64.exe -accepteula -i sysmonconfig.xml
```

## References

- [Sysmon Documentation](https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon)
- [Sysmon Configuration Examples](https://github.com/SwiftOnSecurity/sysmon-config)
- [Event ID Reference](https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon#events)

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
