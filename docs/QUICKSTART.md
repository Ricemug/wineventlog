# Quick Start Guide

[English](QUICKSTART.md) | [繁體中文](QUICKSTART.zh-TW.md) | [简体中文](QUICKSTART.zh-CN.md)

This guide will help you get started with the wineventlog library in 5 minutes.

## Installation

```bash
# Install the library
go get github.com/Ricemug/wineventlog

# Or add to your go.mod
require github.com/Ricemug/wineventlog v1.0.0
```

## Basic Usage

### 1. Read Recent Events (Simplest)

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // Open the System event log
    reader, err := wineventlog.NewChannelReader("System")
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()
    
    // Read the last 10 events
    events, err := reader.ReadBatch(10)
    if err != nil {
        log.Fatal(err)
    }
    
    // Print events
    for i, event := range events {
        fmt.Printf("%d. EventID: %d from %s at %s\n", 
            i+1,
            event.EventID,
            event.ProviderName,
            event.TimeCreated,
        )
        event.Close() // Important: close each event
    }
}
```

### 2. Monitor Real-Time Events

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
    // Create a subscriber
    sub := wineventlog.NewSubscriber("System", 
        func(event *wineventlog.Event) error {
            fmt.Printf("New event: ID=%d, Provider=%s\n",
                event.EventID,
                event.ProviderName,
            )
            return nil
        },
    )
    
    // Start monitoring
    if err := sub.Start(); err != nil {
        log.Fatal(err)
    }
    defer sub.Stop()
    
    fmt.Println("Monitoring events... Press Ctrl+C to stop")
    
    // Wait for interrupt signal
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt)
    <-c
}
```

### 3. Filter Events

```go
package main

import (
    "fmt"
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // Build a query to find only Error events (Level=2)
    query := wineventlog.NewQueryBuilder().
        Level(2).  // Only errors
        Build()
    
    // Open with query
    reader, err := wineventlog.NewChannelReader("System",
        wineventlog.WithQueryString(query),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer reader.Close()
    
    // Read error events
    events, err := reader.ReadBatch(20)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d error events:\n", len(events))
    for _, event := range events {
        fmt.Printf("  - EventID %d: %s\n",
            event.EventID,
            event.TimeCreated,
        )
        event.Close()
    }
}
```

### 4. Export Events to File

```go
package main

import (
    "log"

    "github.com/Ricemug/wineventlog"
)

func main() {
    // Export all System events to a file
    err := wineventlog.ExportChannel("System", "system_backup.evtx")
    if err != nil {
        log.Fatal(err)
    }
    
    println("Events exported successfully!")
}
```

### 5. List All Channels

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
    
    fmt.Printf("Found %d channels:\n", len(channels))
    for _, ch := range channels[:20] { // Show first 20
        fmt.Printf("  - %s\n", ch)
    }
}
```

## Common Channels

- **System** - System events (services, drivers, etc.)
- **Application** - Application events
- **Security** - Security audit events (requires admin privileges)
- **Setup** - Setup and installation events
- **Microsoft-Windows-PowerShell/Operational** - PowerShell activity

## Event Levels

When filtering by level:

- `1` = Critical
- `2` = Error
- `3` = Warning
- `4` = Information
- `5` = Verbose

## Common Event IDs

### System Channel
- `1074` - System shutdown/restart
- `6005` - Event Log service started
- `6006` - Event Log service stopped
- `6008` - Unexpected shutdown
- `7036` - Service start/stop

### Security Channel (requires admin)
- `4624` - Successful logon
- `4625` - Failed logon
- `4634` - Logoff
- `4648` - Logon using explicit credentials
- `4672` - Special privileges assigned

## Query Examples

```go
// Specific Event ID
query := wineventlog.NewQueryBuilder().
    EventID(1074).
    Build()

// Event ID Range
query := wineventlog.NewQueryBuilder().
    EventIDRange(1000, 2000).
    Build()

// Multiple Conditions
query := wineventlog.NewQueryBuilder().
    EventID(1074).
    Level(4).
    Provider("Microsoft-Windows-Kernel-Power").
    Build()

// Time Range (last 24 hours)
now := time.Now()
yesterday := now.Add(-24 * time.Hour)
query := wineventlog.NewQueryBuilder().
    TimeRange(
        yesterday.Format(time.RFC3339),
        now.Format(time.RFC3339),
    ).
    Build()
```

## Resource Management

Always remember to close resources:

```go
// Close events after use
event, _ := reader.Read()
defer event.Close()

// Close readers/queries
reader, _ := wineventlog.NewChannelReader("System")
defer reader.Close()

// Stop subscribers
sub := wineventlog.NewSubscriber(...)
defer sub.Stop()
```

## Error Handling

```go
reader, err := wineventlog.NewChannelReader("NonExistent")
if err != nil {
    // Common errors:
    // - ERROR_ACCESS_DENIED: Need administrator privileges
    // - ERROR_EVT_CHANNEL_NOT_FOUND: Channel doesn't exist
    log.Printf("Error: %v", err)
    return
}
```

## Next Steps

1. Check out the [examples](examples/) directory for complete examples
2. Read the [full API documentation](../README.md)
3. Try monitoring different channels
4. Build custom queries for your use case

## Common Gotchas

1. **Admin Privileges**: Some channels (like Security) require administrator privileges
2. **Close Events**: Always close events to prevent memory leaks
3. **Large Logs**: Don't read entire large logs at once, use batching
4. **Query Syntax**: XPath queries use XML escaping (`&gt;` for `>`, `&lt;` for `<`)

## Getting Help

- Check the [README](../README.md) for full documentation
- Look at [examples](examples/) for working code
- File issues on GitHub for bugs or questions

Happy logging! 🎉

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
