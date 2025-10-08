//go:build windows

package wineventlog

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Sysmon Event IDs
const (
	// Process events
	SysmonEventProcessCreate       = 1
	SysmonEventFileCreateTime      = 2
	SysmonEventNetworkConnect      = 3
	SysmonEventSysmonServiceState  = 4
	SysmonEventProcessTerminate    = 5
	SysmonEventDriverLoad          = 6
	SysmonEventImageLoad           = 7
	SysmonEventCreateRemoteThread  = 8
	SysmonEventRawAccessRead       = 9
	SysmonEventProcessAccess       = 10
	SysmonEventFileCreate          = 11
	SysmonEventRegistryEvent       = 12
	SysmonEventRegistrySetValue    = 13
	SysmonEventRegistryRename      = 14
	SysmonEventFileCreateStreamHash = 15
	SysmonEventServiceConfigChange = 16
	SysmonEventPipeEvent           = 17
	SysmonEventPipeConnected       = 18
	SysmonEventWmiEvent            = 19
	SysmonEventWmiEventFilter      = 20
	SysmonEventWmiEventConsumer    = 21
	SysmonEventDnsQuery            = 22
	SysmonEventFileDelete          = 23
	SysmonEventClipboardChange     = 24
	SysmonEventProcessTampering    = 25
	SysmonEventFileDeleteDetected  = 26
	SysmonEventFileBlockExecutable = 27
	SysmonEventFileBlockShredding  = 28
	SysmonEventFileExecutableDetected = 29
)

// Sysmon channel name
const SysmonChannel = "Microsoft-Windows-Sysmon/Operational"

// SysmonEvent represents a parsed Sysmon event
type SysmonEvent struct {
	*Event // Embed base Event
	
	// Common fields
	EventType        string
	UtcTime          time.Time
	ProcessGuid      string
	ProcessId        uint32
	Image            string
	
	// Process Create (Event ID 1)
	CommandLine      string
	CurrentDirectory string
	User             string
	LogonGuid        string
	LogonId          string
	TerminalSessionId string
	IntegrityLevel   string
	Hashes           map[string]string
	ParentProcessGuid string
	ParentProcessId  uint32
	ParentImage      string
	ParentCommandLine string
	ParentUser       string
	
	// Network Connect (Event ID 3)
	Protocol         string
	Initiated        bool
	SourceIsIpv6     bool
	SourceIp         string
	SourceHostname   string
	SourcePort       uint16
	SourcePortName   string
	DestinationIsIpv6 bool
	DestinationIp    string
	DestinationHostname string
	DestinationPort  uint16
	DestinationPortName string
	
	// Image Load (Event ID 7)
	ImageLoaded      string
	Signed           bool
	Signature        string
	SignatureStatus  string
	
	// Registry (Event IDs 12, 13, 14)
	EventTypeRegistry string
	TargetObject     string
	Details          string
	NewName          string
	
	// File Create (Event ID 11)
	TargetFilename   string
	CreationUtcTime  time.Time
	
	// DNS Query (Event ID 22)
	QueryName        string
	QueryStatus      string
	QueryResults     string
	
	// Raw event data
	RawData          map[string]string
}

// SysmonEventType returns a human-readable event type name
func SysmonEventType(eventID uint16) string {
	switch eventID {
	case SysmonEventProcessCreate:
		return "Process Create"
	case SysmonEventFileCreateTime:
		return "File Creation Time Changed"
	case SysmonEventNetworkConnect:
		return "Network Connection"
	case SysmonEventSysmonServiceState:
		return "Sysmon Service State Changed"
	case SysmonEventProcessTerminate:
		return "Process Terminated"
	case SysmonEventDriverLoad:
		return "Driver Loaded"
	case SysmonEventImageLoad:
		return "Image Loaded"
	case SysmonEventCreateRemoteThread:
		return "Create Remote Thread"
	case SysmonEventRawAccessRead:
		return "Raw Access Read"
	case SysmonEventProcessAccess:
		return "Process Access"
	case SysmonEventFileCreate:
		return "File Created"
	case SysmonEventRegistryEvent:
		return "Registry Object Added or Deleted"
	case SysmonEventRegistrySetValue:
		return "Registry Value Set"
	case SysmonEventRegistryRename:
		return "Registry Object Renamed"
	case SysmonEventFileCreateStreamHash:
		return "File Stream Created"
	case SysmonEventServiceConfigChange:
		return "Service Configuration Change"
	case SysmonEventPipeEvent:
		return "Named Pipe Created"
	case SysmonEventPipeConnected:
		return "Named Pipe Connected"
	case SysmonEventWmiEvent:
		return "WMI Event"
	case SysmonEventWmiEventFilter:
		return "WMI Event Filter"
	case SysmonEventWmiEventConsumer:
		return "WMI Event Consumer"
	case SysmonEventDnsQuery:
		return "DNS Query"
	case SysmonEventFileDelete:
		return "File Delete"
	case SysmonEventClipboardChange:
		return "Clipboard Changed"
	case SysmonEventProcessTampering:
		return "Process Tampering"
	case SysmonEventFileDeleteDetected:
		return "File Delete Detected"
	case SysmonEventFileBlockExecutable:
		return "File Block Executable"
	case SysmonEventFileBlockShredding:
		return "File Block Shredding"
	case SysmonEventFileExecutableDetected:
		return "File Executable Detected"
	default:
		return fmt.Sprintf("Unknown Event ID %d", eventID)
	}
}

// ParseSysmonEvent parses a Sysmon event from a regular Event
func ParseSysmonEvent(event *Event) (*SysmonEvent, error) {
	if !strings.Contains(event.Channel, "Sysmon") {
		return nil, fmt.Errorf("not a Sysmon event")
	}
	
	sysmonEvent := &SysmonEvent{
		Event:    event,
		EventType: SysmonEventType(event.EventID),
		RawData:  make(map[string]string),
		Hashes:   make(map[string]string),
	}
	
	// Parse XML event data
	var eventXML struct {
		XMLName xml.Name `xml:"Event"`
		EventData struct {
			Data []struct {
				Name  string `xml:"Name,attr"`
				Value string `xml:",chardata"`
			} `xml:"Data"`
		} `xml:"EventData"`
	}
	
	if err := xml.Unmarshal([]byte(event.XML), &eventXML); err != nil {
		return nil, fmt.Errorf("failed to parse event XML: %w", err)
	}
	
	// Extract all data fields
	for _, data := range eventXML.EventData.Data {
		sysmonEvent.RawData[data.Name] = data.Value
	}
	
	// Parse common fields
	sysmonEvent.parseCommonFields()
	
	// Parse event-specific fields based on event ID
	switch event.EventID {
	case SysmonEventProcessCreate:
		sysmonEvent.parseProcessCreate()
	case SysmonEventNetworkConnect:
		sysmonEvent.parseNetworkConnect()
	case SysmonEventImageLoad:
		sysmonEvent.parseImageLoad()
	case SysmonEventRegistryEvent, SysmonEventRegistrySetValue, SysmonEventRegistryRename:
		sysmonEvent.parseRegistryEvent()
	case SysmonEventFileCreate:
		sysmonEvent.parseFileCreate()
	case SysmonEventDnsQuery:
		sysmonEvent.parseDnsQuery()
	case SysmonEventProcessTerminate:
		sysmonEvent.parseProcessTerminate()
	}
	
	return sysmonEvent, nil
}

// parseCommonFields extracts fields common to most Sysmon events
func (se *SysmonEvent) parseCommonFields() {
	// UTC Time
	if utcTimeStr := se.RawData["UtcTime"]; utcTimeStr != "" {
		if t, err := time.Parse("2006-01-02 15:04:05.999", utcTimeStr); err == nil {
			se.UtcTime = t
		}
	}
	
	// Process GUID
	se.ProcessGuid = se.RawData["ProcessGuid"]
	
	// Process ID
	if pidStr := se.RawData["ProcessId"]; pidStr != "" {
		if pid, err := strconv.ParseUint(pidStr, 10, 32); err == nil {
			se.ProcessId = uint32(pid)
		}
	}
	
	// Image
	se.Image = se.RawData["Image"]
}

// parseProcessCreate parses Event ID 1 - Process Create
func (se *SysmonEvent) parseProcessCreate() {
	se.CommandLine = se.RawData["CommandLine"]
	se.CurrentDirectory = se.RawData["CurrentDirectory"]
	se.User = se.RawData["User"]
	se.LogonGuid = se.RawData["LogonGuid"]
	se.LogonId = se.RawData["LogonId"]
	se.TerminalSessionId = se.RawData["TerminalSessionId"]
	se.IntegrityLevel = se.RawData["IntegrityLevel"]
	
	// Parse hashes (format: "MD5=xxx,SHA256=yyy")
	if hashStr := se.RawData["Hashes"]; hashStr != "" {
		parts := strings.Split(hashStr, ",")
		for _, part := range parts {
			kv := strings.SplitN(part, "=", 2)
			if len(kv) == 2 {
				se.Hashes[kv[0]] = kv[1]
			}
		}
	}
	
	// Parent process info
	se.ParentProcessGuid = se.RawData["ParentProcessGuid"]
	if ppidStr := se.RawData["ParentProcessId"]; ppidStr != "" {
		if ppid, err := strconv.ParseUint(ppidStr, 10, 32); err == nil {
			se.ParentProcessId = uint32(ppid)
		}
	}
	se.ParentImage = se.RawData["ParentImage"]
	se.ParentCommandLine = se.RawData["ParentCommandLine"]
	se.ParentUser = se.RawData["ParentUser"]
}

// parseNetworkConnect parses Event ID 3 - Network Connection
func (se *SysmonEvent) parseNetworkConnect() {
	se.Protocol = se.RawData["Protocol"]
	se.Initiated = se.RawData["Initiated"] == "true"
	
	// Source
	se.SourceIsIpv6 = se.RawData["SourceIsIpv6"] == "true"
	se.SourceIp = se.RawData["SourceIp"]
	se.SourceHostname = se.RawData["SourceHostname"]
	if portStr := se.RawData["SourcePort"]; portStr != "" {
		if port, err := strconv.ParseUint(portStr, 10, 16); err == nil {
			se.SourcePort = uint16(port)
		}
	}
	se.SourcePortName = se.RawData["SourcePortName"]
	
	// Destination
	se.DestinationIsIpv6 = se.RawData["DestinationIsIpv6"] == "true"
	se.DestinationIp = se.RawData["DestinationIp"]
	se.DestinationHostname = se.RawData["DestinationHostname"]
	if portStr := se.RawData["DestinationPort"]; portStr != "" {
		if port, err := strconv.ParseUint(portStr, 10, 16); err == nil {
			se.DestinationPort = uint16(port)
		}
	}
	se.DestinationPortName = se.RawData["DestinationPortName"]
	
	se.User = se.RawData["User"]
}

// parseImageLoad parses Event ID 7 - Image Load
func (se *SysmonEvent) parseImageLoad() {
	se.ImageLoaded = se.RawData["ImageLoaded"]
	se.Signed = se.RawData["Signed"] == "true"
	se.Signature = se.RawData["Signature"]
	se.SignatureStatus = se.RawData["SignatureStatus"]
	
	// Parse hashes
	if hashStr := se.RawData["Hashes"]; hashStr != "" {
		parts := strings.Split(hashStr, ",")
		for _, part := range parts {
			kv := strings.SplitN(part, "=", 2)
			if len(kv) == 2 {
				se.Hashes[kv[0]] = kv[1]
			}
		}
	}
}

// parseRegistryEvent parses Event IDs 12, 13, 14 - Registry events
func (se *SysmonEvent) parseRegistryEvent() {
	se.EventTypeRegistry = se.RawData["EventType"]
	se.TargetObject = se.RawData["TargetObject"]
	se.Details = se.RawData["Details"]
	se.NewName = se.RawData["NewName"]
}

// parseFileCreate parses Event ID 11 - File Create
func (se *SysmonEvent) parseFileCreate() {
	se.TargetFilename = se.RawData["TargetFilename"]
	
	if timeStr := se.RawData["CreationUtcTime"]; timeStr != "" {
		if t, err := time.Parse("2006-01-02 15:04:05.999", timeStr); err == nil {
			se.CreationUtcTime = t
		}
	}
}

// parseDnsQuery parses Event ID 22 - DNS Query
func (se *SysmonEvent) parseDnsQuery() {
	se.QueryName = se.RawData["QueryName"]
	se.QueryStatus = se.RawData["QueryStatus"]
	se.QueryResults = se.RawData["QueryResults"]
}

// parseProcessTerminate parses Event ID 5 - Process Terminate
func (se *SysmonEvent) parseProcessTerminate() {
	se.User = se.RawData["User"]
}

// String returns a string representation of the Sysmon event
func (se *SysmonEvent) String() string {
	return fmt.Sprintf(
		"SysmonEvent{Type=%s, ID=%d, Process=%s, PID=%d, Time=%s}",
		se.EventType,
		se.EventID,
		se.Image,
		se.ProcessId,
		se.UtcTime.Format(time.RFC3339),
	)
}

// SysmonSubscriber is a specialized subscriber for Sysmon events
type SysmonSubscriber struct {
	subscriber *Subscriber
}

// SysmonEventCallback is the callback for Sysmon events
type SysmonEventCallback func(event *SysmonEvent) error

// NewSysmonSubscriber creates a new Sysmon event subscriber
func NewSysmonSubscriber(callback SysmonEventCallback, opts ...SubscriberOption) *SysmonSubscriber {
	wrappedCallback := func(event *Event) error {
		sysmonEvent, err := ParseSysmonEvent(event)
		if err != nil {
			return err
		}
		return callback(sysmonEvent)
	}
	
	return &SysmonSubscriber{
		subscriber: NewSubscriber(SysmonChannel, wrappedCallback, opts...),
	}
}

// Start starts the Sysmon subscription
func (ss *SysmonSubscriber) Start() error {
	return ss.subscriber.Start()
}

// Stop stops the Sysmon subscription
func (ss *SysmonSubscriber) Stop() error {
	return ss.subscriber.Stop()
}

// IsRunning returns whether the subscriber is running
func (ss *SysmonSubscriber) IsRunning() bool {
	return ss.subscriber.IsRunning()
}

// SysmonQuery helps build queries for Sysmon events
type SysmonQuery struct {
	builder *QueryBuilder
}

// NewSysmonQuery creates a new Sysmon query builder
func NewSysmonQuery() *SysmonQuery {
	return &SysmonQuery{
		builder: NewQueryBuilder(),
	}
}

// ProcessCreate filters for process creation events
func (sq *SysmonQuery) ProcessCreate() *SysmonQuery {
	sq.builder.EventID(SysmonEventProcessCreate)
	return sq
}

// NetworkConnect filters for network connection events
func (sq *SysmonQuery) NetworkConnect() *SysmonQuery {
	sq.builder.EventID(SysmonEventNetworkConnect)
	return sq
}

// ImageLoad filters for image load events
func (sq *SysmonQuery) ImageLoad() *SysmonQuery {
	sq.builder.EventID(SysmonEventImageLoad)
	return sq
}

// RegistryEvents filters for registry events
func (sq *SysmonQuery) RegistryEvents() *SysmonQuery {
	// Registry events are IDs 12, 13, 14
	// We'll need to create a custom query for multiple IDs
	return sq
}

// FileCreate filters for file creation events
func (sq *SysmonQuery) FileCreate() *SysmonQuery {
	sq.builder.EventID(SysmonEventFileCreate)
	return sq
}

// DnsQuery filters for DNS query events
func (sq *SysmonQuery) DnsQuery() *SysmonQuery {
	sq.builder.EventID(SysmonEventDnsQuery)
	return sq
}

// ProcessTerminate filters for process termination events
func (sq *SysmonQuery) ProcessTerminate() *SysmonQuery {
	sq.builder.EventID(SysmonEventProcessTerminate)
	return sq
}

// Build builds the query string
func (sq *SysmonQuery) Build() string {
	return sq.builder.Build()
}

// ReadSysmonEvents reads Sysmon events from the log
func ReadSysmonEvents(query ...string) ([]*SysmonEvent, error) {
	queryStr := "*"
	if len(query) > 0 {
		queryStr = query[0]
	}
	
	events, err := ReadAllEvents(SysmonChannel, queryStr)
	if err != nil {
		return nil, err
	}
	
	sysmonEvents := make([]*SysmonEvent, 0, len(events))
	for _, event := range events {
		sysmonEvent, err := ParseSysmonEvent(event)
		if err != nil {
			event.Close()
			continue
		}
		sysmonEvents = append(sysmonEvents, sysmonEvent)
	}
	
	return sysmonEvents, nil
}

// IsSysmonInstalled checks if Sysmon is installed by checking if the channel exists
func IsSysmonInstalled() bool {
	channels, err := ListChannels()
	if err != nil {
		return false
	}
	
	for _, channel := range channels {
		if channel == SysmonChannel {
			return true
		}
	}
	return false
}
