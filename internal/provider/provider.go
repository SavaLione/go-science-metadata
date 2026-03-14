package provider

import (
	"context"

	"github.com/savalione/go-science-metadata/internal/domain"
)

type Provider interface {
	Extract(ctx context.Context, out chan<- domain.Record) error
}
