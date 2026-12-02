package db

import (
	"context"
	"errors"
)

type Document = map[string]any

var (
	ErrNotFound     = errors.New("charging data not found")
	ErrQuotaChanged = errors.New("charging quota changed concurrently")
)

type ChfDbOperation interface {
	GetQuota(ctx context.Context, ueID string, ratingGroup uint32) (Document, error)
	PutQuota(ctx context.Context, ueID string, ratingGroup uint32, expected, quota string) error
	GetTariff(ctx context.Context, ueID string, ratingGroup uint32) (Document, error)
	Close(context.Context) error
}
