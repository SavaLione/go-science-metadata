package config

import (
	"errors"
	"flag"
)

// MUST BE SET by go build -ldflags "-X main.version=999"
var version string // git describe --tags --always --dirty

// Config holds configuration values, populated from command-line flags.
type Config struct {
	Collection string // Typesense collection name
	URL        string // Typesense server URL
	Key        string // Typesense API key

	Operation        string
	MetadataLocation string

	BatchSize  int
	NumWorkers int
	MaxRetries int
}

/*
	BatchSize      = 100 // Increased batch size for better throughput
	NumWorkers     = 4   // Number of parallel uploaders
	MaxRetries     = 5
*/

// ParseConfig defines and parses command-line flags, validates them, and returns a populated Config struct.
func ParseConfig() (Config, error) {
	var c Config

	flag.StringVar(&c.Collection, "collection", "", "typesense collection name")
	flag.StringVar(&c.URL, "url", "", "typesense server URL")
	flag.StringVar(&c.Key, "key", "", "typesense API key")
	flag.StringVar(&c.Operation, "operation", "", "operation")
	flag.StringVar(&c.MetadataLocation, "metadata-location", "", "metadata location")

	flag.IntVar(&c.BatchSize, "batch-size", 100, "batch size")
	flag.IntVar(&c.NumWorkers, "workers", 4, "number of workers")
	flag.IntVar(&c.MaxRetries, "max-retries", 5, "max retries")

	flag.Parse()

	if c.Collection == "" {
		return c, errors.New("collection name cannot be empty")
	}

	if c.URL == "" {
		return c, errors.New("url cannot be empty")
	}

	if c.Key == "" {
		return c, errors.New("key cannot be empty")
	}

	if c.Operation == "" {
		return c, errors.New("operation cannot be empty")
	}

	if c.Operation == "upload" {
		if c.MetadataLocation == "" {
			return c, errors.New("metadata-location cannot be empty")
		}
	}

	return c, nil
}
