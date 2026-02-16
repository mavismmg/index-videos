package transcriber

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"streaming/internal/domain"
	"streaming/internal/ports"
)

type whisperTranscriber struct {
	model  string
	outDir string
}

func NewWhisperTranscriber(model string, outDir string) ports.Transcriber {
	if _, err := exec.LookPath("whisper"); err != nil {
		return nil
	}

	return &whisperTranscriber{model: model, outDir: outDir}
}

func (w *whisperTranscriber) Transcribe(filePath string) (string, []domain.Snippet, error) {
	if w.outDir == "" {
		w.outDir = os.TempDir()
	}
	base := filepath.Base(filePath)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	// call whisper CLI to produce vtt
	cmd := exec.Command("whisper", filePath, "--model", w.model, "--output_format", "vtt", "--output_dir", w.outDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", nil, fmt.Errorf("whisper error: %v output:%s", err, string(output))
	}
	// expected vtt path
	vttPath := filepath.Join(w.outDir, name+".vtt")
	// if not exists, try .srt
	if _, err := os.Stat(vttPath); os.IsNotExist(err) {
		srtPath := filepath.Join(w.outDir, name+".srt")
		if _, err := os.Stat(srtPath); err == nil {
			// parse srt
			f, err := os.Open(srtPath)
			if err != nil {
				return "", nil, err
			}
			defer f.Close()
			snips, text, err := ParseSRT(f)
			if err != nil {
				return "", nil, err
			}
			_ = os.Remove(srtPath)
			return text, snips, nil
		}
		// fallback: try to find any .vtt in outDir containing name
		matches, _ := filepath.Glob(filepath.Join(w.outDir, "*"+name+"*.vtt"))
		if len(matches) == 0 {
			return "", nil, fmt.Errorf("no vtt/srt output found")
		}
		vttPath = matches[0]
	}

	f, err := os.Open(vttPath)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()

	snips, text, err := ParseVTT(f)
	if err != nil {
		return "", nil, err
	}
	// cleanup
	_ = os.Remove(vttPath)
	return text, snips, nil
}
