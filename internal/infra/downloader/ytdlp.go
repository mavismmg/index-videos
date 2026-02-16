package downloader

import (
	"fmt"
	"log"
	"os/exec"

	"streaming/internal/ports"
)

type YTDLPDownloader struct{}

func NewYTDLPDownloader() ports.Downloader {
	return &YTDLPDownloader{}
}

func (d *YTDLPDownloader) Download(url string) error {
	log.Printf("Iniciando download de: %s", url)
	cmd := exec.Command("yt-dlp", "-o", "downloads/%(title)s.%(ext)s", url)
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("Erro no yt-dlp: %s", string(output))
		return fmt.Errorf("failed to download video: %v, output: %s", err, string(output))
	}

	log.Printf("Download concluído com sucesso: %s", url)
	return nil
}
