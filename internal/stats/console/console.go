package console

import (
	"context"
	"fmt"
	"time"

	"github.com/savalione/go-science-metadata/internal/stats"
)

type Console struct {
	collector   stats.Collector
	backendName string
}

func New(collector stats.Collector, backendName string) *Console {
	return &Console{
		collector:   collector,
		backendName: backendName,
	}
}

func (c *Console) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.printProgress()
		}
	}
}

func (c *Console) printProgress() {
	snap := c.collector.Snapshot()

	speed := 0.0
	if snap.Uptime.Seconds() > 0 {
		speed = float64(snap.UploadSuccess) / snap.Uptime.Seconds()
	}

	fmt.Printf("[%s] Extracted: %d (Failed: %d) | Uploaded: %d (Failed: %d) | Speed: %.0f rec/sec | Uptime: %v\n",
		c.backendName,
		snap.ExtractedSuccess,
		snap.ExtractedFailed,
		snap.UploadSuccess,
		snap.UploadFailed,
		speed,
		snap.Uptime.Round(time.Second),
	)
}

func (c *Console) PrintFinalSummary() {
	snap := c.collector.Snapshot()
	fmt.Printf("\nDone. Uploaded: %d (Failed: %d) | Extracted: %d (Failed: %d) | Total time: %v",
		snap.UploadSuccess, snap.UploadFailed, snap.ExtractedSuccess, snap.ExtractedFailed, snap.Uptime.Round(time.Second))
}
