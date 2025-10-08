//go:build windows

package wineventlog

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestListChannels(t *testing.T) {
	channels, err := ListChannels()
	if err != nil {
		t.Fatalf("ListChannels failed: %v", err)
	}

	if len(channels) == 0 {
		t.Error("Expected at least one channel")
	}

	// Check for common channels
	found := false
	for _, ch := range channels {
		if ch == "System" || ch == "Application" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find System or Application channel")
	}

	t.Logf("Found %d channels", len(channels))
}

func TestQueryBuilder(t *testing.T) {
	tests := []struct {
		name     string
		builder  func() string
		expected string
	}{
		{
			name: "empty query",
			builder: func() string {
				return NewQueryBuilder().Build()
			},
			expected: "*",
		},
		{
			name: "single event ID",
			builder: func() string {
				return NewQueryBuilder().EventID(1000).Build()
			},
			expected: "*[System[EventID=1000]]",
		},
		{
			name: "event ID range",
			builder: func() string {
				return NewQueryBuilder().EventIDRange(1000, 2000).Build()
			},
			expected: "*[System[EventID&gt;=1000 and EventID&lt;=2000]]",
		},
		{
			name: "level filter",
			builder: func() string {
				return NewQueryBuilder().Level(2).Build()
			},
			expected: "*[System[Level=2]]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.builder()
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestNewChannelReader(t *testing.T) {
	reader, err := NewChannelReader("System")
	if err != nil {
		t.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	if reader == nil {
		t.Error("Expected non-nil reader")
	}
}

func TestReadEvents(t *testing.T) {
	reader, err := NewChannelReader("System")
	if err != nil {
		t.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	// Try to read one event
	event, err := reader.Read()
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		t.Fatalf("Read failed: %v", err)
	}

	if event != nil {
		defer event.Close()

		// Check event fields
		if event.EventID == 0 {
			t.Error("Expected non-zero event ID")
		}

		if event.Channel == "" {
			t.Error("Expected non-empty channel")
		}

		if event.XML == "" {
			t.Error("Expected non-empty XML")
		}

		t.Logf("Read event: %s", event.String())
	} else {
		t.Log("No events available in System log")
	}
}

func TestReadBatch(t *testing.T) {
	reader, err := NewChannelReader("System")
	if err != nil {
		t.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	events, err := reader.ReadBatch(5)
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		t.Fatalf("ReadBatch failed: %v", err)
	}

	t.Logf("Read %d events", len(events))

	for _, event := range events {
		event.Close()
	}
}

func TestCountEvents(t *testing.T) {
	// This test might be slow for large logs
	t.Skip("Skipping slow test - uncomment to run")

	count, err := CountEvents("Application")
	if err != nil {
		t.Fatalf("CountEvents failed: %v", err)
	}

	t.Logf("Application log has %d events", count)

	if count < 0 {
		t.Error("Expected non-negative count")
	}
}

func TestQueryWithFilter(t *testing.T) {
	// Build a query for error level events
	query := NewQueryBuilder().Level(2).Build()

	reader, err := NewChannelReader("System", WithQueryString(query))
	if err != nil {
		t.Fatalf("NewChannelReader with query failed: %v", err)
	}
	defer reader.Close()

	// Try to read some events
	events, err := reader.ReadBatch(10)
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		t.Fatalf("ReadBatch failed: %v", err)
	}

	t.Logf("Found %d error events", len(events))

	// Verify all events are error level
	for _, event := range events {
		if event.Level != 2 {
			t.Errorf("Expected level 2, got %d", event.Level)
		}
		event.Close()
	}
}

func TestBookmark(t *testing.T) {
	bookmark, err := NewBookmark()
	if err != nil {
		t.Fatalf("NewBookmark failed: %v", err)
	}
	defer bookmark.Close()

	// Read an event
	reader, err := NewChannelReader("System")
	if err != nil {
		t.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	event, err := reader.Read()
	if err != nil {
		if err == windows.ERROR_NO_MORE_ITEMS {
			t.Skip("No events available to test bookmark")
		}
		t.Fatalf("Read failed: %v", err)
	}
	defer event.Close()

	// Update bookmark
	if err := bookmark.Update(event); err != nil {
		t.Fatalf("Update bookmark failed: %v", err)
	}

	// Get bookmark XML
	xml, err := bookmark.GetXML()
	if err != nil {
		t.Fatalf("GetXML failed: %v", err)
	}

	if xml == "" {
		t.Error("Expected non-empty bookmark XML")
	}

	t.Logf("Bookmark XML length: %d", len(xml))
}

func TestSeek(t *testing.T) {
	reader, err := NewChannelReader("System")
	if err != nil {
		t.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	// Seek to last
	if err := reader.Seek(0, EvtSeekRelativeToLast); err != nil {
		t.Fatalf("SeekToLast failed: %v", err)
	}

	// Try to read
	event, err := reader.Read()
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		t.Fatalf("Read after seek failed: %v", err)
	}

	if event != nil {
		defer event.Close()
		t.Logf("Read event after seek: %s", event.String())
	}
}

// Benchmark tests

func BenchmarkReadSingleEvent(b *testing.B) {
	reader, err := NewChannelReader("System")
	if err != nil {
		b.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event, err := reader.Read()
		if err != nil {
			if err == windows.ERROR_NO_MORE_ITEMS {
				reader.Seek(0, EvtSeekRelativeToFirst)
				continue
			}
			b.Fatal(err)
		}
		event.Close()
	}
}

func BenchmarkReadBatch10(b *testing.B) {
	reader, err := NewChannelReader("System")
	if err != nil {
		b.Fatalf("NewChannelReader failed: %v", err)
	}
	defer reader.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		events, err := reader.ReadBatch(10)
		if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
			b.Fatal(err)
		}
		for _, event := range events {
			event.Close()
		}
		if len(events) == 0 {
			reader.Seek(0, EvtSeekRelativeToFirst)
		}
	}
}

func BenchmarkQueryBuilder(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewQueryBuilder().
			EventID(1000).
			Level(2).
			Provider("TestProvider").
			Build()
	}
}
