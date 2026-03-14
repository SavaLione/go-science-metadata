package stats

import (
	"sync/atomic"
	"time"
)

type Snapshot struct {
	ExtractedSuccess uint64
	ExtractedFailed  uint64
	UploadSuccess    uint64
	UploadFailed     uint64
	Uptime           time.Duration
}

type Collector interface {
	AddExtracted(n uint64)
	AddExtractFailed(n uint64)
	AddUploaded(n uint64)
	AddUploadFailed(n uint64)
	Snapshot() Snapshot
}

type InMemory struct {
	start time.Time

	extractedSuccess atomic.Uint64
	extractedFailed  atomic.Uint64
	uploadSuccess    atomic.Uint64
	uploadFailed     atomic.Uint64
}

func NewInMemory() *InMemory {
	return &InMemory{
		start: time.Now(),
	}
}

func (m *InMemory) AddExtracted(n uint64)     { m.extractedSuccess.Add(n) }
func (m *InMemory) AddExtractFailed(n uint64) { m.extractedFailed.Add(n) }
func (m *InMemory) AddUploaded(n uint64)      { m.uploadSuccess.Add(n) }
func (m *InMemory) AddUploadFailed(n uint64)  { m.uploadFailed.Add(n) }

func (m *InMemory) Snapshot() Snapshot {
	return Snapshot{
		ExtractedSuccess: m.extractedSuccess.Load(),
		ExtractedFailed:  m.extractedFailed.Load(),
		UploadSuccess:    m.uploadSuccess.Load(),
		UploadFailed:     m.uploadFailed.Load(),
		Uptime:           time.Since(m.start),
	}
}
