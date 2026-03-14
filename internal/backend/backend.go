package backend

import (
	"context"

	"github.com/savalione/go-science-metadata/internal/domain"
)

type Backend interface {
	Initialize(ctx context.Context) error
	Drop(ctx context.Context) error
	Upload(ctx context.Context, in <-chan domain.Record) error
}
