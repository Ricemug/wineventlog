//go:build !windows

package wineventlog

import (
	"errors"
	"time"
)

var errNotSupported = errors.New("wineventlog: not supported on this platform")

// Event stub
type Event struct {
	ProviderName  string
	EventID       uint16
	TimeCreated   time.Time
	EventRecordID uint64
	Channel       string
	Computer      string
	XML           string
}

func (e *Event) Close() error {
	return errNotSupported
}

func (e *Event) GetEventData() (map[string]string, error) {
	return nil, errNotSupported
}

func (e *Event) String() string {
	return "Event{not supported on this platform}"
}

// Subscriber stub
type Subscriber struct{}

type EventCallback func(event *Event) error
type SubscriberOption func(*Subscriber)

func WithQuery(query string) SubscriberOption {
	return func(s *Subscriber) {}
}

func NewSubscriber(channel string, callback EventCallback, opts ...SubscriberOption) *Subscriber {
	return &Subscriber{}
}

func (s *Subscriber) Start() error {
	return errNotSupported
}

func (s *Subscriber) Stop() error {
	return errNotSupported
}

func (s *Subscriber) IsRunning() bool {
	return false
}

// Query stub
type Query struct{}

type QueryOption func(*Query)

func WithQueryString(query string) QueryOption {
	return func(q *Query) {}
}

func NewQuery(channel string, opts ...QueryOption) (*Query, error) {
	return nil, errNotSupported
}

func (q *Query) Next(timeout uint32) (*Event, error) {
	return nil, errNotSupported
}

func (q *Query) GetEvents(maxEvents int, timeout uint32) ([]*Event, error) {
	return nil, errNotSupported
}

func (q *Query) Seek(position int64, flags uint32) error {
	return errNotSupported
}

func (q *Query) SeekToFirst() error {
	return errNotSupported
}

func (q *Query) SeekToLast() error {
	return errNotSupported
}

func (q *Query) Close() error {
	return errNotSupported
}

// QueryBuilder stub
type QueryBuilder struct{}

func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{}
}

func (qb *QueryBuilder) EventID(id uint16) *QueryBuilder {
	return qb
}

func (qb *QueryBuilder) EventIDRange(min, max uint16) *QueryBuilder {
	return qb
}

func (qb *QueryBuilder) Level(level uint8) *QueryBuilder {
	return qb
}

func (qb *QueryBuilder) Provider(name string) *QueryBuilder {
	return qb
}

func (qb *QueryBuilder) TimeRange(start, end string) *QueryBuilder {
	return qb
}

func (qb *QueryBuilder) Build() string {
	return "*"
}

// Channel functions stub
func ListChannels() ([]string, error) {
	return nil, errNotSupported
}

func ClearChannel(channelName string, backupPath ...string) error {
	return errNotSupported
}

func ExportChannel(channelName, outputPath string, query ...string) error {
	return errNotSupported
}

type ChannelInfo struct {
	Name        string
	Enabled     bool
	LogFilePath string
	MaxSize     uint64
	EventCount  uint64
}

func GetChannelInfo(channelName string) (*ChannelInfo, error) {
	return nil, errNotSupported
}

type Bookmark struct{}

func NewBookmark(xml ...string) (*Bookmark, error) {
	return nil, errNotSupported
}

func (b *Bookmark) Update(event *Event) error {
	return errNotSupported
}

func (b *Bookmark) GetXML() (string, error) {
	return "", errNotSupported
}

func (b *Bookmark) Close() error {
	return errNotSupported
}

type ChannelReader struct{}

func NewChannelReader(channel string, opts ...QueryOption) (*ChannelReader, error) {
	return nil, errNotSupported
}

func (cr *ChannelReader) Read() (*Event, error) {
	return nil, errNotSupported
}

func (cr *ChannelReader) ReadBatch(maxEvents int) ([]*Event, error) {
	return nil, errNotSupported
}

func (cr *ChannelReader) Seek(position int64, flags uint32) error {
	return errNotSupported
}

func (cr *ChannelReader) Close() error {
	return errNotSupported
}

func ReadAllEvents(channel string, query ...string) ([]*Event, error) {
	return nil, errNotSupported
}

func CountEvents(channel string, query ...string) (int, error) {
	return 0, errNotSupported
}
