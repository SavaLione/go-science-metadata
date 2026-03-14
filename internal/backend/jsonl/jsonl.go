package jsonl

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/savalione/go-science-metadata/internal/domain"
	"github.com/savalione/go-science-metadata/internal/stats"
)

type Backend struct {
	path  string
	stats stats.Collector
}

func New(filePath string, stats stats.Collector) *Backend {
	return &Backend{
		path:  filePath,
		stats: stats,
	}
}

func (b *Backend) Initialize(ctx context.Context) error {
	f, err := os.OpenFile(b.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	return f.Close()
}

func (b *Backend) Drop(ctx context.Context) error {
	err := os.Remove(b.path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to drop jsonl file: %w", err)
	}
	return nil
}

func (b *Backend) Upload(ctx context.Context, in <-chan domain.Record) error {
	f, err := os.OpenFile(b.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", b.path, err)
	}
	defer f.Close()

	encoder := json.NewEncoder(f)

	for record := range in {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := encoder.Encode(record); err != nil {
			b.stats.AddUploadFailed(1)
			// b.logger.Warn("failed to encode record %s: %w", record.ID, err)
			fmt.Printf("failed to encode record %s: %v\n", record.ID, err)
			continue
		}
		b.stats.AddUploaded(1)
	}

	return nil
}
