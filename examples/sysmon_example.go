//go:build windows

package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Ricemug/wineventlog"
	"golang.org/x/sys/windows"
)

func main() {
	fmt.Println("Sysmon Event Monitor Examples")
	fmt.Println("==============================\n")

	// Check if Sysmon is installed
	if !wineventlog.IsSysmonInstalled() {
		fmt.Println("⚠️  Sysmon is not installed on this system.")
		fmt.Println("Please install Sysmon from: https://docs.microsoft.com/en-us/sysinternals/downloads/sysmon")
		return
	}

	fmt.Println("✅ Sysmon is installed\n")

	// Uncomment the example you want to run:
	
	// Example 1: Subscribe to all Sysmon events
	// subscribeAllSysmonEvents()

	// Example 2: Monitor process creation
	// monitorProcessCreation()

	// Example 3: Monitor network connections
	// monitorNetworkConnections()

	// Example 4: Monitor DNS queries
	// monitorDnsQueries()

	// Example 5: Monitor file creation
	// monitorFileCreation()

	// Example 6: Monitor registry changes
	// monitorRegistryChanges()

	// Example 7: Read historical Sysmon events
	// readHistoricalSysmonEvents()

	// Example 8: Advanced filtering
	// advancedFiltering()
}

// Example 1: Subscribe to all Sysmon events
func subscribeAllSysmonEvents() {
	fmt.Println("Example 1: Subscribing to all Sysmon events")
	fmt.Println("--------------------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			fmt.Printf("[%s] %s | Process: %s (PID: %d)\n",
				event.UtcTime.Format("15:04:05"),
				event.EventType,
				event.Image,
				event.ProcessId,
			)
			return nil
		},
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Example 2: Monitor process creation
func monitorProcessCreation() {
	fmt.Println("Example 2: Monitoring process creation")
	fmt.Println("---------------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	// Build query for process creation events only
	query := wineventlog.NewSysmonQuery().ProcessCreate().Build()

	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			fmt.Printf("\n🔷 New Process Created:\n")
			fmt.Printf("   Image: %s\n", event.Image)
			fmt.Printf("   PID: %d\n", event.ProcessId)
			fmt.Printf("   Command Line: %s\n", event.CommandLine)
			fmt.Printf("   User: %s\n", event.User)
			fmt.Printf("   Parent: %s (PID: %d)\n", event.ParentImage, event.ParentProcessId)
			
			// Show hashes if available
			if len(event.Hashes) > 0 {
				fmt.Printf("   Hashes:\n")
				for algo, hash := range event.Hashes {
					fmt.Printf("     %s: %s\n", algo, hash)
				}
			}
			
			return nil
		},
		wineventlog.WithQuery(query),
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Example 3: Monitor network connections
func monitorNetworkConnections() {
	fmt.Println("Example 3: Monitoring network connections")
	fmt.Println("------------------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	query := wineventlog.NewSysmonQuery().NetworkConnect().Build()

	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			direction := "→"
			if !event.Initiated {
				direction = "←"
			}

			fmt.Printf("\n🌐 Network Connection:\n")
			fmt.Printf("   Process: %s (PID: %d)\n", event.Image, event.ProcessId)
			fmt.Printf("   Protocol: %s\n", event.Protocol)
			fmt.Printf("   %s:%d %s %s:%d\n",
				event.SourceIp, event.SourcePort,
				direction,
				event.DestinationIp, event.DestinationPort,
			)
			
			if event.DestinationHostname != "" {
				fmt.Printf("   Destination: %s\n", event.DestinationHostname)
			}
			
			return nil
		},
		wineventlog.WithQuery(query),
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Example 4: Monitor DNS queries
func monitorDnsQueries() {
	fmt.Println("Example 4: Monitoring DNS queries")
	fmt.Println("----------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	query := wineventlog.NewSysmonQuery().DnsQuery().Build()

	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			fmt.Printf("[DNS] %s → %s",
				event.Image,
				event.QueryName,
			)
			
			if event.QueryResults != "" {
				fmt.Printf(" = %s", event.QueryResults)
			}
			
			fmt.Println()
			return nil
		},
		wineventlog.WithQuery(query),
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Example 5: Monitor file creation
func monitorFileCreation() {
	fmt.Println("Example 5: Monitoring file creation")
	fmt.Println("------------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	query := wineventlog.NewSysmonQuery().FileCreate().Build()

	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			fmt.Printf("\n📄 File Created:\n")
			fmt.Printf("   File: %s\n", event.TargetFilename)
			fmt.Printf("   Process: %s (PID: %d)\n", event.Image, event.ProcessId)
			fmt.Printf("   Time: %s\n", event.CreationUtcTime.Format("2006-01-02 15:04:05"))
			
			return nil
		},
		wineventlog.WithQuery(query),
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Example 6: Monitor registry changes
func monitorRegistryChanges() {
	fmt.Println("Example 6: Monitoring registry changes")
	fmt.Println("---------------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	// Registry events are IDs 12, 13, 14
	query := "*[System[(EventID=12 or EventID=13 or EventID=14)]]"

	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			fmt.Printf("\n📝 Registry %s:\n", event.EventTypeRegistry)
			fmt.Printf("   Path: %s\n", event.TargetObject)
			
			if event.Details != "" {
				fmt.Printf("   Value: %s\n", event.Details)
			}
			
			if event.NewName != "" {
				fmt.Printf("   New Name: %s\n", event.NewName)
			}
			
			fmt.Printf("   Process: %s (PID: %d)\n", event.Image, event.ProcessId)
			
			return nil
		},
		wineventlog.WithQuery(query),
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Example 7: Read historical Sysmon events
func readHistoricalSysmonEvents() {
	fmt.Println("Example 7: Reading historical Sysmon events")
	fmt.Println("--------------------------------------------\n")

	// Read last 50 process creation events
	query := wineventlog.NewSysmonQuery().ProcessCreate().Build()
	
	reader, err := wineventlog.NewChannelReader(wineventlog.SysmonChannel,
		wineventlog.WithQueryString(query),
	)
	if err != nil {
		log.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Seek to end
	if err := reader.Seek(0, wineventlog.EvtSeekRelativeToLast); err != nil {
		log.Printf("Warning: Seek failed: %v", err)
	}

	// Read batch
	events, err := reader.ReadBatch(50)
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		log.Fatalf("Failed to read events: %v", err)
	}

	fmt.Printf("Found %d recent process creation events:\n\n", len(events))

	for i, event := range events {
		sysmonEvent, err := wineventlog.ParseSysmonEvent(event)
		if err != nil {
			event.Close()
			continue
		}

		fmt.Printf("%d. %s\n", i+1, sysmonEvent.Image)
		fmt.Printf("   PID: %d | User: %s\n", sysmonEvent.ProcessId, sysmonEvent.User)
		fmt.Printf("   Command: %s\n", sysmonEvent.CommandLine)
		fmt.Printf("   Time: %s\n\n", sysmonEvent.UtcTime.Format("2006-01-02 15:04:05"))

		event.Close()
	}
}

// Example 8: Advanced filtering - Suspicious activity detection
func advancedFiltering() {
	fmt.Println("Example 8: Advanced filtering - Suspicious activity detection")
	fmt.Println("--------------------------------------------------------------")
	fmt.Println("Monitoring for potentially suspicious activities...")
	fmt.Println("Press Ctrl+C to stop...\n")

	// Monitor for suspicious process creation patterns
	subscriber := wineventlog.NewSysmonSubscriber(
		func(event *wineventlog.SysmonEvent) error {
			if event.EventID != wineventlog.SysmonEventProcessCreate {
				return nil
			}

			suspicious := false
			reason := ""

			// Check for common suspicious patterns
			cmdLower := strings.ToLower(event.CommandLine)
			
			// PowerShell with encoded command
			if strings.Contains(cmdLower, "powershell") && 
			   (strings.Contains(cmdLower, "-enc") || strings.Contains(cmdLower, "-e ")) {
				suspicious = true
				reason = "PowerShell with encoded command"
			}

			// CMD with download or script execution
			if strings.Contains(cmdLower, "cmd") && 
			   (strings.Contains(cmdLower, "wget") || 
			    strings.Contains(cmdLower, "curl") ||
			    strings.Contains(cmdLower, "invoke-webrequest")) {
				suspicious = true
				reason = "CMD with download command"
			}

			// Suspicious parent-child relationships
			parentLower := strings.ToLower(event.ParentImage)
			if strings.Contains(parentLower, "winword.exe") || 
			   strings.Contains(parentLower, "excel.exe") {
				if strings.Contains(cmdLower, "powershell") || 
				   strings.Contains(cmdLower, "cmd") {
					suspicious = true
					reason = "Office application spawning shell"
				}
			}

			if suspicious {
				fmt.Printf("\n⚠️  SUSPICIOUS ACTIVITY DETECTED: %s\n", reason)
				fmt.Printf("   Process: %s\n", event.Image)
				fmt.Printf("   Command: %s\n", event.CommandLine)
				fmt.Printf("   Parent: %s\n", event.ParentImage)
				fmt.Printf("   User: %s\n", event.User)
				fmt.Printf("   Time: %s\n", event.UtcTime.Format("2006-01-02 15:04:05"))
			}

			return nil
		},
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscriber: %v", err)
	}
	defer subscriber.Stop()

	waitForInterrupt()
}

// Helper function to wait for interrupt signal
func waitForInterrupt() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\nStopping...")
}
