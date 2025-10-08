//go:build windows

package wineventlog

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/windows"
)

// Query represents an event log query
type Query struct {
	handle  EVT_HANDLE
	channel string
	query   string
}

// QueryOption is a function that configures a Query
type QueryOption func(*Query)

// WithQueryString sets a custom XPath query
func WithQueryString(query string) QueryOption {
	return func(q *Query) {
		q.query = query
	}
}

// NewQuery creates a new query for an event log channel
func NewQuery(channel string, opts ...QueryOption) (*Query, error) {
	q := &Query{
		channel: channel,
		query:   "*", // Default: query all events
	}

	for _, opt := range opts {
		opt(q)
	}

	// Convert strings to UTF-16
	channelPtr, err := syscall.UTF16PtrFromString(q.channel)
	if err != nil {
		return nil, fmt.Errorf("failed to convert channel: %w", err)
	}

	queryPtr, err := syscall.UTF16PtrFromString(q.query)
	if err != nil {
		return nil, fmt.Errorf("failed to convert query: %w", err)
	}

	// Create query
	handle, err := EvtQuery(
		0, // session (NULL for local)
		channelPtr,
		queryPtr,
		EvtQueryChannelPath|EvtQueryForwardDirection,
	)
	if err != nil {
		return nil, fmt.Errorf("EvtQuery failed: %w", err)
	}

	q.handle = handle
	return q, nil
}

// Next retrieves the next event from the query result
func (q *Query) Next(timeout uint32) (*Event, error) {
	var event EVT_HANDLE
	var returned uint32

	err := EvtNext(
		q.handle,
		1, // retrieve one event
		&event,
		timeout,
		0, // flags
		&returned,
	)

	if err != nil {
		return nil, err
	}

	if returned == 0 {
		return nil, windows.ERROR_NO_MORE_ITEMS
	}

	return NewEventFromHandle(event)
}

// GetEvents retrieves multiple events from the query result
func (q *Query) GetEvents(maxEvents int, timeout uint32) ([]*Event, error) {
	if maxEvents <= 0 {
		maxEvents = 100
	}

	eventHandles := make([]EVT_HANDLE, maxEvents)
	var returned uint32

	err := EvtNext(
		q.handle,
		uint32(maxEvents),
		&eventHandles[0],
		timeout,
		0, // flags
		&returned,
	)

	if err != nil && err != windows.ERROR_NO_MORE_ITEMS {
		return nil, err
	}

	events := make([]*Event, 0, returned)
	for i := uint32(0); i < returned; i++ {
		event, err := NewEventFromHandle(eventHandles[i])
		if err != nil {
			// Close remaining handles
			for j := i; j < returned; j++ {
				EvtClose(eventHandles[j])
			}
			return events, err
		}
		events = append(events, event)
	}

	return events, nil
}

// Seek moves the query position
func (q *Query) Seek(position int64, flags uint32) error {
	return EvtSeek(q.handle, position, 0, 0, flags)
}

// SeekToFirst moves to the first event
func (q *Query) SeekToFirst() error {
	return q.Seek(0, EvtSeekRelativeToFirst)
}

// SeekToLast moves to the last event
func (q *Query) SeekToLast() error {
	return q.Seek(0, EvtSeekRelativeToLast)
}

// Close closes the query handle
func (q *Query) Close() error {
	if q.handle != 0 {
		err := EvtClose(q.handle)
		q.handle = 0
		return err
	}
	return nil
}

// QueryBuilder helps build XPath queries
type QueryBuilder struct {
	conditions []string
}

// NewQueryBuilder creates a new query builder
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		conditions: make([]string, 0),
	}
}

// EventID adds an event ID filter
func (qb *QueryBuilder) EventID(id uint16) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("EventID=%d", id))
	return qb
}

// EventIDRange adds an event ID range filter
func (qb *QueryBuilder) EventIDRange(min, max uint16) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("EventID&gt;=%d and EventID&lt;=%d", min, max))
	return qb
}

// Level adds a level filter (1=Critical, 2=Error, 3=Warning, 4=Info, 5=Verbose)
func (qb *QueryBuilder) Level(level uint8) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("Level=%d", level))
	return qb
}

// Provider adds a provider name filter
func (qb *QueryBuilder) Provider(name string) *QueryBuilder {
	qb.conditions = append(qb.conditions, fmt.Sprintf("Provider[@Name='%s']", name))
	return qb
}

// TimeRange adds a time range filter
func (qb *QueryBuilder) TimeRange(start, end string) *QueryBuilder {
	qb.conditions = append(qb.conditions,
		fmt.Sprintf("TimeCreated[@SystemTime&gt;='%s' and @SystemTime&lt;='%s']", start, end))
	return qb
}

// Build builds the XPath query string
func (qb *QueryBuilder) Build() string {
	if len(qb.conditions) == 0 {
		return "*"
	}

	query := "*[System["
	for i, cond := range qb.conditions {
		if i > 0 {
			query += " and "
		}
		query += cond
	}
	query += "]]"

	return query
}
