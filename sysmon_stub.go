//go:build !windows

package wineventlog

import "time"

// SysmonEvent stub
type SysmonEvent struct {
	*Event
	EventType            string
	UtcTime              time.Time
	ProcessGuid          string
	ProcessId            uint32
	Image                string
	CommandLine          string
	CurrentDirectory     string
	User                 string
	LogonGuid            string
	LogonId              string
	TerminalSessionId    string
	IntegrityLevel       string
	Hashes               map[string]string
	ParentProcessGuid    string
	ParentProcessId      uint32
	ParentImage          string
	ParentCommandLine    string
	ParentUser           string
	Protocol             string
	Initiated            bool
	SourceIsIpv6         bool
	SourceIp             string
	SourceHostname       string
	SourcePort           uint16
	SourcePortName       string
	DestinationIsIpv6    bool
	DestinationIp        string
	DestinationHostname  string
	DestinationPort      uint16
	DestinationPortName  string
	ImageLoaded          string
	Signed               bool
	Signature            string
	SignatureStatus      string
	EventTypeRegistry    string
	TargetObject         string
	Details              string
	NewName              string
	TargetFilename       string
	CreationUtcTime      time.Time
	QueryName            string
	QueryStatus          string
	QueryResults         string
	RawData              map[string]string
}

func (se *SysmonEvent) String() string {
	return "SysmonEvent{not supported on this platform}"
}

const SysmonChannel = "Microsoft-Windows-Sysmon/Operational"

const (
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

func SysmonEventType(eventID uint16) string {
	return "not supported on this platform"
}

func ParseSysmonEvent(event *Event) (*SysmonEvent, error) {
	return nil, errNotSupported
}

type SysmonSubscriber struct{}

type SysmonEventCallback func(event *SysmonEvent) error

func NewSysmonSubscriber(callback SysmonEventCallback, opts ...SubscriberOption) *SysmonSubscriber {
	return &SysmonSubscriber{}
}

func (ss *SysmonSubscriber) Start() error {
	return errNotSupported
}

func (ss *SysmonSubscriber) Stop() error {
	return errNotSupported
}

func (ss *SysmonSubscriber) IsRunning() bool {
	return false
}

type SysmonQuery struct{}

func NewSysmonQuery() *SysmonQuery {
	return &SysmonQuery{}
}

func (sq *SysmonQuery) ProcessCreate() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) NetworkConnect() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) ImageLoad() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) RegistryEvents() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) FileCreate() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) DnsQuery() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) ProcessTerminate() *SysmonQuery {
	return sq
}

func (sq *SysmonQuery) Build() string {
	return "*"
}

func ReadSysmonEvents(query ...string) ([]*SysmonEvent, error) {
	return nil, errNotSupported
}

func IsSysmonInstalled() bool {
	return false
}
