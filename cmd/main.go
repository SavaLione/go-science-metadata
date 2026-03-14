package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/savalione/go-science-metadata/internal/backend/typesense"
	"github.com/savalione/go-science-metadata/internal/domain"
	"github.com/savalione/go-science-metadata/internal/provider/arxiv"
	"github.com/savalione/go-science-metadata/internal/stats"
	"github.com/savalione/go-science-metadata/internal/stats/console"
	"golang.org/x/sync/errgroup"
)

func main() {
	// Graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Stats
	collector := stats.NewInMemory()

	ui := console.New(collector, "arXiv")
	go ui.Start(ctx)
	defer ui.PrintFinalSummary()

	p := arxiv.New("C:\\arxiv\\arxiv-273.zip", collector)
	// p := arxiv.New("./test.json", collector)
	// p := datacite.New("C:\\arxiv\\DataCite_Public_Data_File_2025.tar")

	back := typesense.New(typesense.Config{
		URL:        "http://192.168.205.55:8108",
		Key:        "abcd1234",
		Collection: "arxiv-some-test",
		BatchSize:  2500,
		Workers:    24,
		Retries:    5,
		Timeout:    30 * time.Second,
		Stats:      collector,
	})
	// back := jsonl.New("./test.json")
	back.Drop(ctx)

	// back := jsonl.New("./test-123.json", collector)

	back.Initialize(ctx)

	records := make(chan domain.Record, 1024)

	eg, egCtx := errgroup.WithContext(ctx)

	// Extract metadata and convert it
	eg.Go(func() error {
		return back.Upload(egCtx, records)
	})

	// Upload metadata and convert it
	eg.Go(func() error {
		defer close(records)
		return p.Extract(egCtx, records)
	})

	if err := eg.Wait(); err != nil {
		fmt.Printf("pipeline terminated abruptly: %v", err)
	}
}
