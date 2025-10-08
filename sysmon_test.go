//go:build windows

package wineventlog

import (
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestIsSysmonInstalled(t *testing.T) {
	installed := IsSysmonInstalled()
	t.Logf("Sysmon installed: %v", installed)
	
	if !installed {
		t.Skip("Sysmon is not installed, skipping Sysmon tests")
	}
}

func TestSysmonEventType(t *testing.T) {
	tests := []struct {
		eventID  uint16
		expected string
	}{
		{SysmonEventProcessCreate, "Process Create"},
		{SysmonEventNetworkConnect, "Network Connection"},
		{SysmonEventImageLoad, "Image Loaded"},
		{SysmonEventDnsQuery, "DNS Query"},
		{SysmonEventFileCreate, "File Created"},
		{999, "Unknown Event ID 999"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := SysmonEventType(tt.eventID)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestReadSysmonEvents(t *testing.T) {
	if !IsSysmonInstalled() {
		t.Skip("Sysmon is not installed")
	}

	// Try to read some Sysmon events
	query := NewSysmonQuery().ProcessCreate().Build()
	
	reader, err := NewChannelReader(SysmonChannel, WithQueryString(query))
	if err != nil {
		t.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Try to read one event
	event, err := reader.Read()
	if err != nil {
		if err == windows.ERROR_NO_MORE_ITEMS {
			t.Log("No Sysmon events available")
			return
		}
		t.Fatalf("Failed to read event: %v", err)
	}
	defer event.Close()

	// Parse as Sysmon event
	sysmonEvent, err := ParseSysmonEvent(event)
	if err != nil {
		t.Fatalf("Failed to parse Sysmon event: %v", err)
	}

	// Verify basic fields
	if sysmonEvent.EventType == "" {
		t.Error("Expected non-empty event type")
	}

	if sysmonEvent.EventID == 0 {
		t.Error("Expected non-zero event ID")
	}

	t.Logf("Read Sysmon event: %s", sysmonEvent.String())
}

func TestParseSysmonEventProcessCreate(t *testing.T) {
	if !IsSysmonInstalled() {
		t.Skip("Sysmon is not installed")
	}

	query := NewSysmonQuery().ProcessCreate().Build()
	
	reader, err := NewChannelReader(SysmonChannel, WithQueryString(query))
	if err != nil {
		t.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Seek to end to get recent events
	if err := reader.Seek(0, EvtSeekRelativeToLast); err != nil {
		t.Logf("Warning: Seek failed: %v", err)
	}

	// Read a batch
	events, err := reader.ReadBatch(5)
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		t.Fatalf("Failed to read events: %v", err)
	}

	if len(events) == 0 {
		t.Log("No process create events available")
		return
	}

	t.Logf("Found %d process create events", len(events))

	for i, event := range events {
		sysmonEvent, err := ParseSysmonEvent(event)
		if err != nil {
			t.Errorf("Failed to parse event %d: %v", i, err)
			event.Close()
			continue
		}

		// Verify process create specific fields
		if sysmonEvent.Image == "" {
			t.Error("Expected non-empty Image")
		}

		if sysmonEvent.ProcessId == 0 {
			t.Error("Expected non-zero ProcessId")
		}

		t.Logf("Event %d: %s (PID: %d)", i+1, sysmonEvent.Image, sysmonEvent.ProcessId)
		
		if sysmonEvent.CommandLine != "" {
			t.Logf("  Command: %s", sysmonEvent.CommandLine)
		}

		event.Close()
	}
}

func TestParseSysmonEventNetworkConnect(t *testing.T) {
	if !IsSysmonInstalled() {
		t.Skip("Sysmon is not installed")
	}

	query := NewSysmonQuery().NetworkConnect().Build()
	
	reader, err := NewChannelReader(SysmonChannel, WithQueryString(query))
	if err != nil {
		t.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Try to read one network event
	event, err := reader.Read()
	if err != nil {
		if err == windows.ERROR_NO_MORE_ITEMS {
			t.Log("No network connection events available")
			return
		}
		t.Fatalf("Failed to read event: %v", err)
	}
	defer event.Close()

	sysmonEvent, err := ParseSysmonEvent(event)
	if err != nil {
		t.Fatalf("Failed to parse event: %v", err)
	}

	// Verify network specific fields
	if sysmonEvent.Protocol == "" {
		t.Error("Expected non-empty Protocol")
	}

	if sysmonEvent.SourceIp == "" {
		t.Error("Expected non-empty SourceIp")
	}

	if sysmonEvent.DestinationIp == "" {
		t.Error("Expected non-empty DestinationIp")
	}

	t.Logf("Network connection: %s:%d → %s:%d (%s)",
		sysmonEvent.SourceIp, sysmonEvent.SourcePort,
		sysmonEvent.DestinationIp, sysmonEvent.DestinationPort,
		sysmonEvent.Protocol,
	)
}

func TestSysmonQuery(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() string
		contains string
	}{
		{
			name: "process create",
			builder: func() string {
				return NewSysmonQuery().ProcessCreate().Build()
			},
			contains: "EventID=1",
		},
		{
			name: "network connect",
			builder: func() string {
				return NewSysmonQuery().NetworkConnect().Build()
			},
			contains: "EventID=3",
		},
		{
			name: "dns query",
			builder: func() string {
				return NewSysmonQuery().DnsQuery().Build()
			},
			contains: "EventID=22",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := tt.builder()
			if query == "" {
				t.Error("Expected non-empty query")
			}
			
			if !strings.Contains(query, tt.contains) {
				t.Errorf("Expected query to contain %q, got %q", tt.contains, query)
			}
			
			t.Logf("Query: %s", query)
		})
	}
}

func TestSysmonSubscriber(t *testing.T) {
	if !IsSysmonInstalled() {
		t.Skip("Sysmon is not installed")
	}

	// This test just verifies the subscriber can be created and started
	// We won't actually wait for events in the test
	
	eventReceived := false
	
	subscriber := NewSysmonSubscriber(
		func(event *SysmonEvent) error {
			eventReceived = true
			t.Logf("Received event: %s", event.String())
			return nil
		},
	)

	if err := subscriber.Start(); err != nil {
		t.Fatalf("Failed to start subscriber: %v", err)
	}

	// Immediately stop (we're not testing event delivery, just setup)
	if err := subscriber.Stop(); err != nil {
		t.Errorf("Failed to stop subscriber: %v", err)
	}

	_ = eventReceived // Mark as used to avoid vet warning
	t.Log("Subscriber created and stopped successfully")
}

// Benchmark tests

func BenchmarkParseSysmonEvent(b *testing.B) {
	if !IsSysmonInstalled() {
		b.Skip("Sysmon is not installed")
	}

	// Read one event to benchmark parsing
	reader, err := NewChannelReader(SysmonChannel)
	if err != nil {
		b.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	event, err := reader.Read()
	if err != nil {
		b.Skip("No events available")
	}
	defer event.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseSysmonEvent(event)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSysmonEventType(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = SysmonEventType(SysmonEventProcessCreate)
	}
}
