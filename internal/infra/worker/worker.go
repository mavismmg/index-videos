package worker

import (
	"context"
	"log"

	"streaming/internal/ports"
)

func StartDownloadWorker(ctx context.Context, q ports.Queue, d ports.Downloader) {
	for {
		select {
		case <-ctx.Done():
			log.Println("worker stopping: context canceled")
			return
		default:
			url, err := q.Dequeue(ctx)
			if err != nil {
				log.Printf("Erro ao consumir fila: %v", err)
				continue
			}
			if url == "" {
				continue
			}
			log.Printf("Downloading: %s", url)
			if err := d.Download(url); err != nil {
				log.Printf("Erro ao baixar vídeo: %v", err)
			}
		}
	}
}
