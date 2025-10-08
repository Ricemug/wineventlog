//go:build windows

package wineventlog

import (
	"encoding/xml"
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Event represents a Windows event log event
type Event struct {
	// System properties
	ProviderName  string
	ProviderGUID  string
	EventID       uint16
	Qualifiers    uint16
	Level         uint8
	Task          uint16
	Opcode        uint8
	Keywords      uint64
	TimeCreated   time.Time
	EventRecordID uint64
	ProcessID     uint32
	ThreadID      uint32
	Channel       string
	Computer      string
	UserSID       string
	Version       uint8

	// Raw XML for full event data
	XML string

	// Handle to the event (should be closed after use)
	handle EVT_HANDLE
}

// EventXML represents the XML structure of an event
type EventXML struct {
	XMLName xml.Name `xml:"Event"`
	System  struct {
		Provider struct {
			Name string `xml:"Name,attr"`
			GUID string `xml:"Guid,attr"`
		} `xml:"Provider"`
		EventID      uint16 `xml:"EventID"`
		Version      uint8  `xml:"Version"`
		Level        uint8  `xml:"Level"`
		Task         uint16 `xml:"Task"`
		Opcode       uint8  `xml:"Opcode"`
		Keywords     string `xml:"Keywords"`
		TimeCreated  struct {
			SystemTime string `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
		EventRecordID uint64 `xml:"EventRecordID"`
		Channel       string `xml:"Channel"`
		Computer      string `xml:"Computer"`
		Security      struct {
			UserID string `xml:"UserID,attr"`
		} `xml:"Security"`
	} `xml:"System"`
	EventData struct {
		Data []struct {
			Name  string `xml:"Name,attr"`
			Value string `xml:",chardata"`
		} `xml:"Data"`
	} `xml:"EventData"`
	UserData xml.Name `xml:"UserData"`
}

// Close closes the event handle
func (e *Event) Close() error {
	if e.handle != 0 {
		err := EvtClose(e.handle)
		e.handle = 0
		return err
	}
	return nil
}

// RenderEventAsXML renders an event handle as XML string
func RenderEventAsXML(event EVT_HANDLE) (string, error) {
	var bufferUsed uint32
	var propertyCount uint32

	// First call to get required buffer size
	err := EvtRender(0, event, EvtRenderEventXml, 0, nil, &bufferUsed, &propertyCount)
	if err != nil && err != syscall.ERROR_INSUFFICIENT_BUFFER {
		return "", fmt.Errorf("EvtRender first call failed: %w", err)
	}

	// Allocate buffer and call again
	buffer := make([]byte, bufferUsed)
	err = EvtRender(0, event, EvtRenderEventXml, bufferUsed, &buffer[0], &bufferUsed, &propertyCount)
	if err != nil {
		return "", fmt.Errorf("EvtRender second call failed: %w", err)
	}

	// Convert UTF-16 to string
	return windows.UTF16PtrToString((*uint16)(unsafe.Pointer(&buffer[0]))), nil
}

// RenderEventAsValues renders an event handle with system properties
func RenderEventAsValues(event EVT_HANDLE) (*Event, error) {
	// Create render context for system properties
	context, err := EvtCreateRenderContext(0, nil, EvtRenderContextSystem)
	if err != nil {
		return nil, fmt.Errorf("EvtCreateRenderContext failed: %w", err)
	}
	defer EvtClose(context)

	var bufferUsed uint32
	var propertyCount uint32

	// First call to get required buffer size
	err = EvtRender(context, event, EvtRenderEventValues, 0, nil, &bufferUsed, &propertyCount)
	if err != nil && err != syscall.ERROR_INSUFFICIENT_BUFFER {
		return nil, fmt.Errorf("EvtRender first call failed: %w", err)
	}

	// Allocate buffer and call again
	buffer := make([]byte, bufferUsed)
	err = EvtRender(context, event, EvtRenderEventValues, bufferUsed, &buffer[0], &bufferUsed, &propertyCount)
	if err != nil {
		return nil, fmt.Errorf("EvtRender second call failed: %w", err)
	}

	// Parse the variant array
	evt := &Event{handle: event}

	// Parse system properties from buffer
	// Note: This is a simplified version. Full implementation would parse EVT_VARIANT structures
	// For now, we'll use XML rendering to get complete data
	xmlStr, err := RenderEventAsXML(event)
	if err != nil {
		return nil, err
	}
	evt.XML = xmlStr

	// Parse XML to extract system properties
	var eventXML EventXML
	if err := xml.Unmarshal([]byte(evt.XML), &eventXML); err != nil {
		return nil, fmt.Errorf("failed to parse event XML: %w", err)
	}

	evt.ProviderName = eventXML.System.Provider.Name
	evt.ProviderGUID = eventXML.System.Provider.GUID
	evt.EventID = eventXML.System.EventID
	evt.Level = eventXML.System.Level
	evt.Task = eventXML.System.Task
	evt.Opcode = eventXML.System.Opcode
	evt.EventRecordID = eventXML.System.EventRecordID
	evt.Channel = eventXML.System.Channel
	evt.Computer = eventXML.System.Computer
	evt.UserSID = eventXML.System.Security.UserID
	evt.Version = eventXML.System.Version

	// Parse time
	if t, err := time.Parse(time.RFC3339Nano, eventXML.System.TimeCreated.SystemTime); err == nil {
		evt.TimeCreated = t
	}

	return evt, nil
}

// NewEventFromHandle creates an Event from an EVT_HANDLE
func NewEventFromHandle(handle EVT_HANDLE) (*Event, error) {
	return RenderEventAsValues(handle)
}

// GetEventData extracts event data as a map
func (e *Event) GetEventData() (map[string]string, error) {
	var eventXML EventXML
	if err := xml.Unmarshal([]byte(e.XML), &eventXML); err != nil {
		return nil, fmt.Errorf("failed to parse event XML: %w", err)
	}

	data := make(map[string]string)
	for _, d := range eventXML.EventData.Data {
		data[d.Name] = d.Value
	}

	return data, nil
}

// String returns a string representation of the event
func (e *Event) String() string {
	return fmt.Sprintf(
		"Event{ID=%d, Provider=%s, Channel=%s, Computer=%s, Time=%s}",
		e.EventID,
		e.ProviderName,
		e.Channel,
		e.Computer,
		e.TimeCreated.Format(time.RFC3339),
	)
}
