package typesense

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/savalione/go-science-metadata/internal/domain"
	"github.com/savalione/go-science-metadata/internal/stats"
	"github.com/typesense/typesense-go/v4/typesense"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/api/pointer"
)

type Config struct {
	URL        string
	Key        string
	Collection string
	BatchSize  int
	Workers    int
	Retries    int
	Timeout    time.Duration
	Stats      stats.Collector
}

type Backend struct {
	client         *typesense.Client
	collectionName string
	batchSize      int
	numWorkers     int
	maxRetries     int
	stats          stats.Collector
}

func New(cfg Config) *Backend {
	return &Backend{
		client: typesense.NewClient(
			typesense.WithServer(cfg.URL),
			typesense.WithAPIKey(cfg.Key),
			typesense.WithConnectionTimeout(cfg.Timeout),
		),
		collectionName: cfg.Collection,
		batchSize:      cfg.BatchSize,
		numWorkers:     cfg.Workers,
		maxRetries:     cfg.Retries,
		stats:          cfg.Stats,
	}
}

func (b *Backend) Initialize(ctx context.Context) error {
	schema := &api.CollectionSchema{
		Name: b.collectionName,
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "doi", Type: "string", Optional: pointer.True()},
			{Name: "titles", Type: "string[]"},
			{Name: "abstracts", Type: "string[]"},
			{Name: "authors", Type: "string[]"},
			{Name: "categories", Type: "string[]", Facet: pointer.True()},
			{Name: "date", Type: "string", Sort: pointer.True()},
			{Name: "content_type", Type: "string", Facet: pointer.True()},
			{Name: "publisher", Type: "string", Facet: pointer.True(), Optional: pointer.True()},
			{Name: "url", Type: "string", Index: pointer.False(), Optional: pointer.True()},
			{Name: "source", Type: "string", Facet: pointer.True(), Optional: pointer.True()},
		},
		DefaultSortingField: pointer.String("date"),
	}

	_, err := b.client.Collections().Create(ctx, schema)
	if err != nil && !isAlreadyExistsError(err) {
		return fmt.Errorf("failed to create collection: %w", err)
	}
	return nil
}

func isAlreadyExistsError(err error) bool {
	return err != nil && (err.Error() == "Collection already exists" || err.Error() == "409 Conflict")
}

func (b *Backend) Drop(ctx context.Context) error {
	_, err := b.client.Collection(b.collectionName).Delete(ctx)
	if err != nil {
		return fmt.Errorf("error deleting collection %s: %w", b.collectionName, err)
	}

	return nil
}

func (b *Backend) Upload(ctx context.Context, in <-chan domain.Record) error {
	jobs := make(chan []interface{}, b.numWorkers)
	var wg sync.WaitGroup

	// Start worker pool
	for i := 0; i < b.numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			b.worker(ctx, workerID, jobs)
		}(i)
	}

	// Batching loop
	batch := make([]interface{}, 0, b.batchSize)

	for record := range in {
		doc := b.transformRecord(record)
		batch = append(batch, doc)

		if len(batch) >= b.batchSize {
			batchToSend := make([]interface{}, len(batch))
			copy(batchToSend, batch)

			select {
			case jobs <- batchToSend:
				batch = batch[:0] // Reset slice length, keeping capacity
			case <-ctx.Done():
				break
			}
		}
	}

	// Send final partial batch
	if len(batch) > 0 {
		select {
		case jobs <- batch:
			batch = batch[:0] // Reset slice length, keeping capacity
		case <-ctx.Done():
		}
	}

	close(jobs)
	wg.Wait()

	return nil
}

func (b *Backend) transformRecord(r domain.Record) map[string]interface{} {
	if r.Titles == nil {
		r.Titles = []string{}
	}
	if r.Abstracts == nil {
		r.Abstracts = []string{}
	}
	if r.Authors == nil {
		r.Authors = []string{}
	}
	if r.Categories == nil {
		r.Categories = []string{}
	}

	return map[string]interface{}{
		"id":           r.ID,
		"doi":          r.DOI,
		"titles":       r.Titles,
		"abstracts":    r.Abstracts,
		"authors":      r.Authors,
		"categories":   r.Categories,
		"date":         r.UpdateDate,
		"content_type": r.ContentType,
		"publisher":    r.Publisher,
		"url":          r.URL,
		"source":       r.Source,
	}
}

func (b *Backend) worker(ctx context.Context, id int, jobs <-chan []interface{}) {
	for batch := range jobs {
		attempt := 0
		success := false

		for attempt < b.maxRetries && !success {
			if ctx.Err() != nil {
				return
			}

			action := api.IndexAction("upsert")
			res, err := b.client.Collection(b.collectionName).Documents().Import(ctx, batch, &api.ImportDocumentsParams{
				Action: &action,
			})

			if err != nil {
				if ctx.Err() != nil {
					return
				}

				attempt++
				sleepTime := time.Duration(attempt) * 2 * time.Second

				// b.logger.Warn("[Worker %d] Upload error (Attempt %d/%d): %w. Retrying in %v...", id, attempt, b.maxRetries, err, sleepTime)
				fmt.Printf("[Worker %d] Upload error (Attempt %d/%d): %v. Retrying in %v...\n", id, attempt, b.maxRetries, err, sleepTime)

				select {
				case <-ctx.Done():
					return
				case <-time.After(sleepTime):
				}
				continue
			}

			// Parse success count
			successCount := uint64(0)
			for _, docRes := range res {
				if docRes != nil && docRes.Success {
					successCount++
				}
			}

			failedCount := uint64(len(batch)) - successCount

			b.stats.AddUploaded(successCount)
			b.stats.AddUploadFailed(failedCount)

			if failedCount > 0 {
				// b.logger.Warn("[Worker %d] Partial batch failure: %d/%d documents failed to import", id, failedCount, len(batch))
				fmt.Printf("[Worker %d] Partial batch failure: %d/%d documents failed to import\n", id, failedCount, len(batch))
			}

			success = true
		}

		if !success {
			b.stats.AddUploadFailed(uint64(len(batch)))
			// b.logger.Warn("[Worker %d] FAILED batch of %d after %d attempts. Data dropped", id, len(batch), b.maxRetries)
			fmt.Printf("[Worker %d] FAILED batch of %d after %d attempts. Data dropped\n", id, len(batch), b.maxRetries)
		}
	}
}
