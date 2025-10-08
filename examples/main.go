//go:build windows

package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ricemug/wineventlog"
	"golang.org/x/sys/windows"
)

func main() {
	fmt.Println("Windows Event Log Examples")
	fmt.Println("===========================\n")

	// Uncomment the example you want to run:
	
	// Example 1: List all available channels
	// listChannelsExample()

	// Example 2: Read events from a channel
	// readEventsExample()

	// Example 3: Subscribe to real-time events
	// subscribeExample()

	// Example 4: Query with filters
	// queryWithFiltersExample()

	// Example 5: Export events to file
	// exportExample()

	// Example 6: Use bookmarks
	// bookmarkExample()

	// Example 7: Count events
	// countEventsExample()
}

// Example 1: List all available channels
func listChannelsExample() {
	fmt.Println("Example 1: Listing all event log channels")
	fmt.Println("------------------------------------------")

	channels, err := wineventlog.ListChannels()
	if err != nil {
		log.Fatalf("Failed to list channels: %v", err)
	}

	fmt.Printf("Found %d channels:\n", len(channels))
	for i, channel := range channels {
		if i < 20 { // Show first 20
			fmt.Printf("  %d. %s\n", i+1, channel)
		}
	}
	if len(channels) > 20 {
		fmt.Printf("  ... and %d more\n", len(channels)-20)
	}
}

// Example 2: Read events from a channel
func readEventsExample() {
	fmt.Println("Example 2: Reading events from System channel")
	fmt.Println("----------------------------------------------")

	// Create a channel reader
	reader, err := wineventlog.NewChannelReader("System")
	if err != nil {
		log.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Seek to last events (most recent)
	if err := reader.Seek(0, wineventlog.EvtSeekRelativeToLast); err != nil {
		log.Printf("Warning: Seek failed: %v", err)
	}

	// Read last 10 events
	fmt.Println("\nLast 10 events:")
	events, err := reader.ReadBatch(10)
	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		log.Fatalf("Failed to read events: %v", err)
	}

	for i, event := range events {
		fmt.Printf("\n%d. %s\n", i+1, event.String())
		fmt.Printf("   Event Record ID: %d\n", event.EventRecordID)
		fmt.Printf("   Time: %s\n", event.TimeCreated.Format(time.RFC3339))
		
		// Close event after use
		event.Close()
	}
}

// Example 3: Subscribe to real-time events
func subscribeExample() {
	fmt.Println("Example 3: Subscribing to real-time System events")
	fmt.Println("--------------------------------------------------")
	fmt.Println("Press Ctrl+C to stop...\n")

	// Create subscriber with callback
	subscriber := wineventlog.NewSubscriber("System", func(event *wineventlog.Event) error {
		fmt.Printf("[%s] EventID: %d | Provider: %s | Computer: %s\n",
			event.TimeCreated.Format("15:04:05"),
			event.EventID,
			event.ProviderName,
			event.Computer,
		)
		return nil
	})

	// Start subscription
	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscription: %v", err)
	}
	defer subscriber.Stop()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nStopping subscription...")
}

// Example 4: Query with filters
func queryWithFiltersExample() {
	fmt.Println("Example 4: Query with filters")
	fmt.Println("------------------------------")

	// Build a query for specific event IDs
	queryBuilder := wineventlog.NewQueryBuilder()
	query := queryBuilder.
		EventIDRange(1000, 2000). // Events with ID between 1000-2000
		Level(2).                  // Error level only (2=Error)
		Build()

	fmt.Printf("Query: %s\n\n", query)

	// Create reader with query
	reader, err := wineventlog.NewChannelReader("System",
		wineventlog.WithQueryString(query))
	if err != nil {
		log.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Read matching events
	fmt.Println("Matching events:")
	count := 0
	for count < 10 {
		event, err := reader.Read()
		if err != nil {
			if err == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			log.Printf("Error reading event: %v", err)
			continue
		}

		count++
		fmt.Printf("%d. EventID: %d | Level: %d | Time: %s\n",
			count,
			event.EventID,
			event.Level,
			event.TimeCreated.Format(time.RFC3339),
		)

		event.Close()
	}

	if count == 0 {
		fmt.Println("No matching events found.")
	}
}

// Example 5: Export events to file
func exportExample() {
	fmt.Println("Example 5: Export events to file")
	fmt.Println("---------------------------------")

	outputFile := "exported_events.evtx"

	// Export last 24 hours of System events
	fmt.Printf("Exporting System events to %s...\n", outputFile)

	// Build query for last 24 hours
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)

	queryBuilder := wineventlog.NewQueryBuilder()
	query := queryBuilder.
		TimeRange(
			yesterday.Format(time.RFC3339),
			now.Format(time.RFC3339),
		).
		Build()

	err := wineventlog.ExportChannel("System", outputFile, query)
	if err != nil {
		log.Fatalf("Failed to export: %v", err)
	}

	fmt.Println("Export completed successfully!")

	// Check file size
	if info, err := os.Stat(outputFile); err == nil {
		fmt.Printf("Exported file size: %d bytes\n", info.Size())
	}
}

// Example 6: Use bookmarks to resume reading
func bookmarkExample() {
	fmt.Println("Example 6: Using bookmarks")
	fmt.Println("--------------------------")

	// Create a query
	reader, err := wineventlog.NewChannelReader("System")
	if err != nil {
		log.Fatalf("Failed to create reader: %v", err)
	}
	defer reader.Close()

	// Create a bookmark
	bookmark, err := wineventlog.NewBookmark()
	if err != nil {
		log.Fatalf("Failed to create bookmark: %v", err)
	}
	defer bookmark.Close()

	// Read some events and update bookmark
	fmt.Println("Reading first 5 events...")
	for i := 0; i < 5; i++ {
		event, err := reader.Read()
		if err != nil {
			break
		}

		fmt.Printf("%d. EventID: %d\n", i+1, event.EventID)

		// Update bookmark to this event
		if err := bookmark.Update(event); err != nil {
			log.Printf("Failed to update bookmark: %v", err)
		}

		event.Close()
	}

	// Get bookmark XML (can be saved and restored later)
	bookmarkXML, err := bookmark.GetXML()
	if err != nil {
		log.Printf("Failed to get bookmark XML: %v", err)
	} else {
		fmt.Printf("\nBookmark XML:\n%s\n", bookmarkXML)
	}

	fmt.Println("\nBookmark saved! Can be used to resume reading later.")
}

// Example 7: Count events matching criteria
func countEventsExample() {
	fmt.Println("Example 7: Counting events")
	fmt.Println("--------------------------")

	channels := []string{"System", "Application", "Security"}

	for _, channel := range channels {
		fmt.Printf("\nCounting events in %s channel...\n", channel)

		// Count all events
		totalCount, err := wineventlog.CountEvents(channel)
		if err != nil {
			log.Printf("Failed to count events: %v", err)
			continue
		}
		fmt.Printf("  Total events: %d\n", totalCount)

		// Count only errors (Level=2)
		queryBuilder := wineventlog.NewQueryBuilder()
		errorQuery := queryBuilder.Level(2).Build()
		
		errorCount, err := wineventlog.CountEvents(channel, errorQuery)
		if err != nil {
			log.Printf("Failed to count error events: %v", err)
			continue
		}
		fmt.Printf("  Error events: %d\n", errorCount)
	}
}

// Example 8: Subscribe with custom query
func subscribeWithQueryExample() {
	fmt.Println("Example 8: Subscribe with custom query")
	fmt.Println("---------------------------------------")
	fmt.Println("Subscribing to Error events only...")
	fmt.Println("Press Ctrl+C to stop...\n")

	// Build query for errors only
	queryBuilder := wineventlog.NewQueryBuilder()
	query := queryBuilder.Level(2).Build() // 2 = Error

	// Create subscriber with query
	subscriber := wineventlog.NewSubscriber("System",
		func(event *wineventlog.Event) error {
			fmt.Printf("[ERROR] EventID: %d | Provider: %s\n",
				event.EventID,
				event.ProviderName,
			)

			// Get event data
			if data, err := event.GetEventData(); err == nil {
				for k, v := range data {
					fmt.Printf("  %s: %s\n", k, v)
				}
			}

			return nil
		},
		wineventlog.WithQuery(query),
	)

	if err := subscriber.Start(); err != nil {
		log.Fatalf("Failed to start subscription: %v", err)
	}
	defer subscriber.Stop()

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nStopping subscription...")
}
