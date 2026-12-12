// Package batch reads lists of YouTube URLs from text files.
package batch

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ReadURLs reads a text file with one YouTube URL per line.
//
// Blank lines and lines starting with '#' are ignored; surrounding
// whitespace is trimmed; duplicate URLs are dropped, preserving order.
func ReadURLs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open URL list: %w", err)
	}
	defer f.Close()

	var urls []string
	seen := make(map[string]bool)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for sc.Scan() {
		line++
		s := strings.TrimSpace(sc.Text())
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if seen[s] {
			continue
		}
		seen[s] = true
		urls = append(urls, s)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read URL list line %d: %w", line, err)
	}
	if len(urls) == 0 {
		return nil, fmt.Errorf("no URLs found in %s", path)
	}
	return urls, nil
}
