package ports

import "context"

type Queue interface {
	Enqueue(url string) error
	Dequeue(ctx context.Context) (string, error)
}
