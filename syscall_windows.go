//go:build windows

package wineventlog

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// EVT_HANDLE represents a handle to an event log object
type EVT_HANDLE uintptr

// Event subscription flags
const (
	// EvtSubscribeToFutureEvents subscribes to future events
	EvtSubscribeToFutureEvents = 1
	// EvtSubscribeStartAtOldestRecord subscribes starting from the oldest record
	EvtSubscribeStartAtOldestRecord = 2
	// EvtSubscribeStartAfterBookmark subscribes starting after a bookmark
	EvtSubscribeStartAfterBookmark = 3
)

// Event subscription notify actions
const (
	// EvtSubscribeActionError indicates an error occurred
	EvtSubscribeActionError = 0
	// EvtSubscribeActionDeliver indicates an event should be delivered
	EvtSubscribeActionDeliver = 1
)

// Render flags
const (
	// EvtRenderEventValues renders event as values
	EvtRenderEventValues = 0
	// EvtRenderEventXml renders event as XML
	EvtRenderEventXml = 1
	// EvtRenderBookmark renders as bookmark
	EvtRenderBookmark = 2
)

// Render context flags
const (
	// EvtRenderContextValues renders context values
	EvtRenderContextValues = 0
	// EvtRenderContextSystem renders system context
	EvtRenderContextSystem = 1
	// EvtRenderContextUser renders user context
	EvtRenderContextUser = 2
)

// Query flags
const (
	// EvtQueryChannelPath specifies channel path
	EvtQueryChannelPath = 0x1
	// EvtQueryFilePath specifies file path
	EvtQueryFilePath = 0x2
	// EvtQueryForwardDirection queries in forward direction
	EvtQueryForwardDirection = 0x100
	// EvtQueryReverseDirection queries in reverse direction
	EvtQueryReverseDirection = 0x200
	// EvtQueryTolerateQueryErrors tolerates query errors
	EvtQueryTolerateQueryErrors = 0x1000
)

// Seek flags
const (
	// EvtSeekRelativeToFirst seeks relative to first
	EvtSeekRelativeToFirst = 1
	// EvtSeekRelativeToLast seeks relative to last
	EvtSeekRelativeToLast = 2
	// EvtSeekRelativeToCurrent seeks relative to current
	EvtSeekRelativeToCurrent = 3
	// EvtSeekRelativeToBookmark seeks relative to bookmark
	EvtSeekRelativeToBookmark = 4
	// EvtSeekOriginMask is the mask for origin
	EvtSeekOriginMask = 7
	// EvtSeekStrict requires strict seeking
	EvtSeekStrict = 0x10000
)

// System property IDs
const (
	EvtSystemProviderName = iota
	EvtSystemProviderGuid
	EvtSystemEventID
	EvtSystemQualifiers
	EvtSystemLevel
	EvtSystemTask
	EvtSystemOpcode
	EvtSystemKeywords
	EvtSystemTimeCreated
	EvtSystemEventRecordId
	EvtSystemActivityID
	EvtSystemRelatedActivityID
	EvtSystemProcessID
	EvtSystemThreadID
	EvtSystemChannel
	EvtSystemComputer
	EvtSystemUserID
	EvtSystemVersion
	EvtSystemPropertyIdEND
)

var (
	// Load wevtapi.dll
	modwevtapi = windows.NewLazySystemDLL("wevtapi.dll")

	// Define required functions
	procEvtSubscribe           = modwevtapi.NewProc("EvtSubscribe")
	procEvtClose               = modwevtapi.NewProc("EvtClose")
	procEvtRender              = modwevtapi.NewProc("EvtRender")
	procEvtNext                = modwevtapi.NewProc("EvtNext")
	procEvtCreateRenderContext = modwevtapi.NewProc("EvtCreateRenderContext")
	procEvtQuery               = modwevtapi.NewProc("EvtQuery")
	procEvtSeek                = modwevtapi.NewProc("EvtSeek")
	procEvtCreateBookmark      = modwevtapi.NewProc("EvtCreateBookmark")
	procEvtUpdateBookmark      = modwevtapi.NewProc("EvtUpdateBookmark")
	procEvtGetEventInfo        = modwevtapi.NewProc("EvtGetEventInfo")
	procEvtFormatMessage       = modwevtapi.NewProc("EvtFormatMessage")
	procEvtOpenLog             = modwevtapi.NewProc("EvtOpenLog")
	procEvtGetLogInfo          = modwevtapi.NewProc("EvtGetLogInfo")
	procEvtClearLog            = modwevtapi.NewProc("EvtClearLog")
	procEvtExportLog           = modwevtapi.NewProc("EvtExportLog")
	procEvtArchiveExportedLog  = modwevtapi.NewProc("EvtArchiveExportedLog")
	procEvtOpenChannelEnum     = modwevtapi.NewProc("EvtOpenChannelEnum")
	procEvtNextChannelPath     = modwevtapi.NewProc("EvtNextChannelPath")
)

// EvtSubscribe subscribes to events from a channel or log file
func EvtSubscribe(
	session EVT_HANDLE,
	signalEvent windows.Handle,
	channelPath *uint16,
	query *uint16,
	bookmark EVT_HANDLE,
	context uintptr,
	callback uintptr,
	flags uint32,
) (EVT_HANDLE, error) {
	r1, _, err := procEvtSubscribe.Call(
		uintptr(session),
		uintptr(signalEvent),
		uintptr(unsafe.Pointer(channelPath)),
		uintptr(unsafe.Pointer(query)),
		uintptr(bookmark),
		context,
		callback,
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return 0, err
		}
		return 0, syscall.GetLastError()
	}
	return EVT_HANDLE(r1), nil
}

// EvtClose closes an event handle
func EvtClose(handle EVT_HANDLE) error {
	if handle == 0 {
		return nil
	}
	r1, _, err := procEvtClose.Call(uintptr(handle))
	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtRender renders an event as XML or values
func EvtRender(
	context EVT_HANDLE,
	fragment EVT_HANDLE,
	flags uint32,
	bufferSize uint32,
	buffer *byte,
	bufferUsed *uint32,
	propertyCount *uint32,
) error {
	r1, _, err := procEvtRender.Call(
		uintptr(context),
		uintptr(fragment),
		uintptr(flags),
		uintptr(bufferSize),
		uintptr(unsafe.Pointer(buffer)),
		uintptr(unsafe.Pointer(bufferUsed)),
		uintptr(unsafe.Pointer(propertyCount)),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtNext retrieves the next event from a query or subscription result set
func EvtNext(
	resultSet EVT_HANDLE,
	eventsSize uint32,
	events *EVT_HANDLE,
	timeout uint32,
	flags uint32,
	returned *uint32,
) error {
	r1, _, err := procEvtNext.Call(
		uintptr(resultSet),
		uintptr(eventsSize),
		uintptr(unsafe.Pointer(events)),
		uintptr(timeout),
		uintptr(flags),
		uintptr(unsafe.Pointer(returned)),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtCreateRenderContext creates a render context
func EvtCreateRenderContext(
	valuePathsCount uint32,
	valuePaths **uint16,
	flags uint32,
) (EVT_HANDLE, error) {
	r1, _, err := procEvtCreateRenderContext.Call(
		uintptr(valuePathsCount),
		uintptr(unsafe.Pointer(valuePaths)),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return 0, err
		}
		return 0, syscall.GetLastError()
	}
	return EVT_HANDLE(r1), nil
}

// EvtQuery runs a query to retrieve events
func EvtQuery(
	session EVT_HANDLE,
	path *uint16,
	query *uint16,
	flags uint32,
) (EVT_HANDLE, error) {
	r1, _, err := procEvtQuery.Call(
		uintptr(session),
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(query)),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return 0, err
		}
		return 0, syscall.GetLastError()
	}
	return EVT_HANDLE(r1), nil
}

// EvtSeek seeks to a specific position in a result set
func EvtSeek(
	resultSet EVT_HANDLE,
	position int64,
	bookmark EVT_HANDLE,
	timeout uint32,
	flags uint32,
) error {
	r1, _, err := procEvtSeek.Call(
		uintptr(resultSet),
		uintptr(position),
		uintptr(bookmark),
		uintptr(timeout),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtCreateBookmark creates a bookmark
func EvtCreateBookmark(bookmarkXML *uint16) (EVT_HANDLE, error) {
	r1, _, err := procEvtCreateBookmark.Call(
		uintptr(unsafe.Pointer(bookmarkXML)),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return 0, err
		}
		return 0, syscall.GetLastError()
	}
	return EVT_HANDLE(r1), nil
}

// EvtUpdateBookmark updates a bookmark with an event
func EvtUpdateBookmark(bookmark EVT_HANDLE, event EVT_HANDLE) error {
	r1, _, err := procEvtUpdateBookmark.Call(
		uintptr(bookmark),
		uintptr(event),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtOpenLog opens a handle to a log
func EvtOpenLog(
	session EVT_HANDLE,
	path *uint16,
	flags uint32,
) (EVT_HANDLE, error) {
	r1, _, err := procEvtOpenLog.Call(
		uintptr(session),
		uintptr(unsafe.Pointer(path)),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return 0, err
		}
		return 0, syscall.GetLastError()
	}
	return EVT_HANDLE(r1), nil
}

// EvtClearLog clears an event log
func EvtClearLog(
	session EVT_HANDLE,
	channelPath *uint16,
	targetFilePath *uint16,
	flags uint32,
) error {
	r1, _, err := procEvtClearLog.Call(
		uintptr(session),
		uintptr(unsafe.Pointer(channelPath)),
		uintptr(unsafe.Pointer(targetFilePath)),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtExportLog exports events to a file
func EvtExportLog(
	session EVT_HANDLE,
	path *uint16,
	query *uint16,
	targetFilePath *uint16,
	flags uint32,
) error {
	r1, _, err := procEvtExportLog.Call(
		uintptr(session),
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(query)),
		uintptr(unsafe.Pointer(targetFilePath)),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}

// EvtOpenChannelEnum opens a channel enumerator
func EvtOpenChannelEnum(session EVT_HANDLE, flags uint32) (EVT_HANDLE, error) {
	r1, _, err := procEvtOpenChannelEnum.Call(
		uintptr(session),
		uintptr(flags),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return 0, err
		}
		return 0, syscall.GetLastError()
	}
	return EVT_HANDLE(r1), nil
}

// EvtNextChannelPath gets the next channel path from an enumerator
func EvtNextChannelPath(
	channelEnum EVT_HANDLE,
	channelPathBufferSize uint32,
	channelPathBuffer *uint16,
	channelPathBufferUsed *uint32,
) error {
	r1, _, err := procEvtNextChannelPath.Call(
		uintptr(channelEnum),
		uintptr(channelPathBufferSize),
		uintptr(unsafe.Pointer(channelPathBuffer)),
		uintptr(unsafe.Pointer(channelPathBufferUsed)),
	)

	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.GetLastError()
	}
	return nil
}
