//go:build windows

package wineventlog

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Channel represents an event log channel
type Channel struct {
	Name string
}

// ListChannels returns a list of all available event log channels
func ListChannels() ([]string, error) {
	// Open channel enumerator
	enumHandle, err := EvtOpenChannelEnum(0, 0)
	if err != nil {
		return nil, fmt.Errorf("EvtOpenChannelEnum failed: %w", err)
	}
	defer EvtClose(enumHandle)

	channels := make([]string, 0)
	bufferSize := uint32(256)
	buffer := make([]uint16, bufferSize)

	for {
		var bufferUsed uint32

		err := EvtNextChannelPath(
			enumHandle,
			bufferSize,
			&buffer[0],
			&bufferUsed,
		)

		if err != nil {
			if err == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			if err == syscall.ERROR_INSUFFICIENT_BUFFER {
				// Resize buffer and try again
				bufferSize = bufferUsed
				buffer = make([]uint16, bufferSize)
				continue
			}
			return channels, fmt.Errorf("EvtNextChannelPath failed: %w", err)
		}

		// Convert UTF-16 to string
		channelName := windows.UTF16ToString(buffer[:bufferUsed])
		channels = append(channels, channelName)
	}

	return channels, nil
}

// ClearChannel clears all events from a channel
func ClearChannel(channelName string, backupPath ...string) error {
	channelPtr, err := syscall.UTF16PtrFromString(channelName)
	if err != nil {
		return fmt.Errorf("failed to convert channel name: %w", err)
	}

	var backupPtr *uint16
	if len(backupPath) > 0 && backupPath[0] != "" {
		backupPtr, err = syscall.UTF16PtrFromString(backupPath[0])
		if err != nil {
			return fmt.Errorf("failed to convert backup path: %w", err)
		}
	}

	return EvtClearLog(0, channelPtr, backupPtr, 0)
}

// ExportChannel exports events from a channel to a file
func ExportChannel(channelName, outputPath string, query ...string) error {
	channelPtr, err := syscall.UTF16PtrFromString(channelName)
	if err != nil {
		return fmt.Errorf("failed to convert channel name: %w", err)
	}

	outputPtr, err := syscall.UTF16PtrFromString(outputPath)
	if err != nil {
		return fmt.Errorf("failed to convert output path: %w", err)
	}

	queryStr := "*"
	if len(query) > 0 {
		queryStr = query[0]
	}

	queryPtr, err := syscall.UTF16PtrFromString(queryStr)
	if err != nil {
		return fmt.Errorf("failed to convert query: %w", err)
	}

	return EvtExportLog(0, channelPtr, queryPtr, outputPtr, EvtQueryChannelPath|EvtQueryForwardDirection)
}

// ChannelInfo represents information about a channel
type ChannelInfo struct {
	Name        string
	Enabled     bool
	LogFilePath string
	MaxSize     uint64
	EventCount  uint64
}

// GetChannelInfo retrieves information about a channel
func GetChannelInfo(channelName string) (*ChannelInfo, error) {
	channelPtr, err := syscall.UTF16PtrFromString(channelName)
	if err != nil {
		return nil, fmt.Errorf("failed to convert channel name: %w", err)
	}

	// Open the log
	logHandle, err := EvtOpenLog(0, channelPtr, EvtQueryChannelPath)
	if err != nil {
		return nil, fmt.Errorf("EvtOpenLog failed: %w", err)
	}
	defer EvtClose(logHandle)

	info := &ChannelInfo{
		Name: channelName,
	}

	// Note: Getting detailed channel info requires EvtGetLogInfo and EvtGetChannelConfigProperty
	// which we haven't implemented yet. For now, return basic info.

	return info, nil
}

// Bookmark represents a position in an event log
type Bookmark struct {
	handle EVT_HANDLE
}

// NewBookmark creates a new bookmark
func NewBookmark(xml ...string) (*Bookmark, error) {
	var xmlPtr *uint16
	var err error

	if len(xml) > 0 && xml[0] != "" {
		xmlPtr, err = syscall.UTF16PtrFromString(xml[0])
		if err != nil {
			return nil, fmt.Errorf("failed to convert XML: %w", err)
		}
	}

	handle, err := EvtCreateBookmark(xmlPtr)
	if err != nil {
		return nil, fmt.Errorf("EvtCreateBookmark failed: %w", err)
	}

	return &Bookmark{handle: handle}, nil
}

// Update updates the bookmark with an event
func (b *Bookmark) Update(event *Event) error {
	return EvtUpdateBookmark(b.handle, event.handle)
}

// GetXML returns the bookmark as XML
func (b *Bookmark) GetXML() (string, error) {
	var bufferUsed uint32
	var propertyCount uint32

	// First call to get required buffer size
	err := EvtRender(0, b.handle, EvtRenderBookmark, 0, nil, &bufferUsed, &propertyCount)
	if err != nil && err != syscall.ERROR_INSUFFICIENT_BUFFER {
		return "", fmt.Errorf("EvtRender first call failed: %w", err)
	}

	// Allocate buffer and call again
	buffer := make([]byte, bufferUsed)
	err = EvtRender(0, b.handle, EvtRenderBookmark, bufferUsed, &buffer[0], &bufferUsed, &propertyCount)
	if err != nil {
		return "", fmt.Errorf("EvtRender second call failed: %w", err)
	}

	// Convert UTF-16 to string
	return windows.UTF16PtrToString((*uint16)(unsafe.Pointer(&buffer[0]))), nil
}

// Close closes the bookmark handle
func (b *Bookmark) Close() error {
	if b.handle != 0 {
		err := EvtClose(b.handle)
		b.handle = 0
		return err
	}
	return nil
}

// Handle returns the underlying EVT_HANDLE
func (b *Bookmark) Handle() EVT_HANDLE {
	return b.handle
}

// ChannelReader provides a simple interface for reading events from a channel
type ChannelReader struct {
	query *Query
}

// NewChannelReader creates a new channel reader
func NewChannelReader(channel string, opts ...QueryOption) (*ChannelReader, error) {
	query, err := NewQuery(channel, opts...)
	if err != nil {
		return nil, err
	}

	return &ChannelReader{query: query}, nil
}

// Read reads the next event
func (cr *ChannelReader) Read() (*Event, error) {
	return cr.query.Next(0)
}

// ReadBatch reads a batch of events
func (cr *ChannelReader) ReadBatch(maxEvents int) ([]*Event, error) {
	return cr.query.GetEvents(maxEvents, 0)
}

// Seek seeks to a position
func (cr *ChannelReader) Seek(position int64, flags uint32) error {
	return cr.query.Seek(position, flags)
}

// Close closes the reader
func (cr *ChannelReader) Close() error {
	return cr.query.Close()
}

// ReadAllEvents reads all events from a channel
func ReadAllEvents(channel string, query ...string) ([]*Event, error) {
	queryStr := "*"
	if len(query) > 0 {
		queryStr = query[0]
	}

	reader, err := NewChannelReader(channel, WithQueryString(queryStr))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	var events []*Event
	for {
		batch, err := reader.ReadBatch(100)
		if err != nil {
			if err == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			return events, err
		}

		if len(batch) == 0 {
			break
		}

		events = append(events, batch...)
	}

	return events, nil
}

// CountEvents counts the number of events matching a query
func CountEvents(channel string, query ...string) (int, error) {
	queryStr := "*"
	if len(query) > 0 {
		queryStr = query[0]
	}

	reader, err := NewChannelReader(channel, WithQueryString(queryStr))
	if err != nil {
		return 0, err
	}
	defer reader.Close()

	count := 0
	for {
		batch, err := reader.ReadBatch(1000)
		if err != nil {
			if err == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			return count, err
		}

		if len(batch) == 0 {
			break
		}

		count += len(batch)

		// Close events to free memory
		for _, event := range batch {
			event.Close()
		}
	}

	return count, nil
}
