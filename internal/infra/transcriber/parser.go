package transcriber

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"

	"streaming/internal/domain"
)

// timeToSeconds converts a timestamp like 00:01:23.456 or 00:01:23,456 to seconds
func timeToSeconds(ts string) (float64, error) {
	// normalize comma to dot
	ts = strings.ReplaceAll(ts, ",", ".")
	parts := strings.Split(ts, ":")
	if len(parts) != 3 {
		return 0, nil
	}
	hours, _ := strconv.ParseFloat(parts[0], 64)
	mins, _ := strconv.ParseFloat(parts[1], 64)
	secs, _ := strconv.ParseFloat(parts[2], 64)
	return hours*3600 + mins*60 + secs, nil
}

// ParseVTT parses WebVTT files into snippets and full text
func ParseVTT(r io.Reader) ([]domain.Snippet, string, error) {
	scanner := bufio.NewScanner(r)
	var snippets []domain.Snippet
	var full []string
	var curStart, curEnd float64
	var curText []string
	// timestamp regex: 00:00:00.000 --> 00:00:05.000
	timeRe := regexp.MustCompile(`([0-9:.]+)\s+-->\s+([0-9:.]+)`)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" {
			if len(curText) > 0 {
				text := strings.Join(curText, " ")
				snippets = append(snippets, domain.Snippet{StartSeconds: curStart, EndSeconds: curEnd, Text: text})
				full = append(full, text)
				curText = nil
			}
			continue
		}
		m := timeRe.FindStringSubmatch(line)
		if len(m) == 3 {
			// flush previous if any
			if len(curText) > 0 {
				text := strings.Join(curText, " ")
				snippets = append(snippets, domain.Snippet{StartSeconds: curStart, EndSeconds: curEnd, Text: text})
				full = append(full, text)
				curText = nil
			}
			s, _ := timeToSeconds(m[1])
			e, _ := timeToSeconds(m[2])
			curStart = s
			curEnd = e
			continue
		}
		// skip WebVTT header lines like "WEBVTT" or cue identifiers
		if strings.HasPrefix(line, "WEBVTT") || strings.HasPrefix(line, "NOTE") {
			continue
		}
		curText = append(curText, line)
	}
	if len(curText) > 0 {
		text := strings.Join(curText, " ")
		snippets = append(snippets, domain.Snippet{StartSeconds: curStart, EndSeconds: curEnd, Text: text})
		full = append(full, text)
	}
	return snippets, strings.Join(full, "\n"), scanner.Err()
}

// ParseSRT parses SubRip files into snippets and full text
func ParseSRT(r io.Reader) ([]domain.Snippet, string, error) {
	scanner := bufio.NewScanner(r)
	var snippets []domain.Snippet
	var full []string
	var curStart, curEnd float64
	var curText []string
	// time regex: 00:00:01,000 --> 00:00:04,000
	timeRe := regexp.MustCompile(`([0-9:,]+)\s+-->\s+([0-9:,]+)`)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" {
			if len(curText) > 0 {
				text := strings.Join(curText, " ")
				snippets = append(snippets, domain.Snippet{StartSeconds: curStart, EndSeconds: curEnd, Text: text})
				full = append(full, text)
				curText = nil
			}
			continue
		}
		m := timeRe.FindStringSubmatch(line)
		if len(m) == 3 {
			// flush previous
			if len(curText) > 0 {
				text := strings.Join(curText, " ")
				snippets = append(snippets, domain.Snippet{StartSeconds: curStart, EndSeconds: curEnd, Text: text})
				full = append(full, text)
				curText = nil
			}
			s, _ := timeToSeconds(m[1])
			e, _ := timeToSeconds(m[2])
			curStart = s
			curEnd = e
			continue
		}
		// skip numeric index lines
		if _, err := strconv.Atoi(line); err == nil {
			continue
		}
		curText = append(curText, line)
	}
	if len(curText) > 0 {
		text := strings.Join(curText, " ")
		snippets = append(snippets, domain.Snippet{StartSeconds: curStart, EndSeconds: curEnd, Text: text})
		full = append(full, text)
	}
	return snippets, strings.Join(full, "\n"), scanner.Err()
}
