//go:build windows

package wineventlog

import (
	"fmt"
	"syscall"
	"sync"

	"golang.org/x/sys/windows"
)

// EventCallback is the callback function signature for event notifications
type EventCallback func(event *Event) error

// Subscriber represents an event log subscription
type Subscriber struct {
	subscription EVT_HANDLE
	channel      string
	query        string
	callback     EventCallback
	signalEvent  windows.Handle
	stopChan     chan struct{}
	wg           sync.WaitGroup
	mu           sync.Mutex
	running      bool
}

// SubscriberOption is a function that configures a Subscriber
type SubscriberOption func(*Subscriber)

// WithQuery sets a custom XPath query for filtering events
func WithQuery(query string) SubscriberOption {
	return func(s *Subscriber) {
		s.query = query
	}
}

// NewSubscriber creates a new event log subscriber
func NewSubscriber(channel string, callback EventCallback, opts ...SubscriberOption) *Subscriber {
	s := &Subscriber{
		channel:  channel,
		query:    "*", // Default: subscribe to all events
		callback: callback,
		stopChan: make(chan struct{}),
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// Start begins subscribing to events
func (s *Subscriber) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("subscriber already running")
	}

	// Create event for signaling
	var err error
	s.signalEvent, err = windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return fmt.Errorf("CreateEvent failed: %w", err)
	}

	// Convert strings to UTF-16
	channelPtr, err := syscall.UTF16PtrFromString(s.channel)
	if err != nil {
		windows.CloseHandle(s.signalEvent)
		return fmt.Errorf("failed to convert channel: %w", err)
	}

	queryPtr, err := syscall.UTF16PtrFromString(s.query)
	if err != nil {
		windows.CloseHandle(s.signalEvent)
		return fmt.Errorf("failed to convert query: %w", err)
	}

	// Subscribe to events
	s.subscription, err = EvtSubscribe(
		0,                             // session (NULL for local)
		s.signalEvent,                 // signal event
		channelPtr,                    // channel path
		queryPtr,                      // query
		0,                             // bookmark (NULL)
		0,                             // context (not used in pull mode)
		0,                             // callback (not used in pull mode)
		EvtSubscribeToFutureEvents,    // flags
	)
	if err != nil {
		windows.CloseHandle(s.signalEvent)
		return fmt.Errorf("EvtSubscribe failed: %w", err)
	}

	s.running = true
	s.wg.Add(1)
	go s.eventLoop()

	return nil
}

// eventLoop processes events in a separate goroutine
func (s *Subscriber) eventLoop() {
	defer s.wg.Done()

	timeout := uint32(1000) // 1 second timeout

	for {
		select {
		case <-s.stopChan:
			return
		default:
			// Wait for event or timeout
			ret, err := windows.WaitForSingleObject(s.signalEvent, timeout)
			if err != nil {
				continue
			}

			if ret == uint32(windows.WAIT_TIMEOUT) {
				continue
			}

			// Retrieve events
			if err := s.retrieveEvents(); err != nil {
				// Log error but continue
				fmt.Printf("Error retrieving events: %v\n", err)
			}
		}
	}
}

// retrieveEvents retrieves and processes available events
func (s *Subscriber) retrieveEvents() error {
	const maxEvents = 10
	events := make([]EVT_HANDLE, maxEvents)
	var returned uint32

	for {
		err := EvtNext(
			s.subscription,
			uint32(len(events)),
			&events[0],
			0,    // no timeout (return immediately)
			0,    // flags
			&returned,
		)

		if err != nil {
			// ERROR_NO_MORE_ITEMS means we've retrieved all available events
			if err == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			return err
		}

		// Process retrieved events
		for i := uint32(0); i < returned; i++ {
			event, err := NewEventFromHandle(events[i])
			if err != nil {
				// Close the handle even if parsing fails
				EvtClose(events[i])
				fmt.Printf("Error parsing event: %v\n", err)
				continue
			}

			// Call user callback
			if err := s.callback(event); err != nil {
				fmt.Printf("Error in event callback: %v\n", err)
			}

			// Close the event handle
			event.Close()
		}

		// If we didn't get max events, we've retrieved all available
		if returned < uint32(len(events)) {
			break
		}
	}

	return nil
}

// Stop stops the subscription
func (s *Subscriber) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	// Signal stop
	close(s.stopChan)

	// Wait for event loop to finish
	s.wg.Wait()

	// Close handles
	if s.subscription != 0 {
		if err := EvtClose(s.subscription); err != nil {
			return err
		}
		s.subscription = 0
	}

	if s.signalEvent != 0 {
		windows.CloseHandle(s.signalEvent)
		s.signalEvent = 0
	}

	s.running = false
	return nil
}

// IsRunning returns whether the subscriber is currently running
func (s *Subscriber) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}
