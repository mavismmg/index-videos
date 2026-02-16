package usecase

import (
	"context"
	"streaming/internal/ports"
)

func ProcessNext(ctx context.Context, q ports.Queue, d ports.Downloader) error {
	url, err := q.Dequeue(ctx)
	if err != nil {
		return err
	}
	if url == "" {
		return nil
	}
	return d.Download(url)
}
