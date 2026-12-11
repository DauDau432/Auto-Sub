package pipeline

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type SubtitleEntry struct {
	Index int
	Start string // "HH:MM:SS,mmm"
	End   string // "HH:MM:SS,mmm"
	Text  string
}

// ParseSRT parses an SRT file into a slice of SubtitleEntry objects.
func ParseSRT(filePath string) ([]SubtitleEntry, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var entries []SubtitleEntry
	var currentEntry *SubtitleEntry
	scanner := bufio.NewScanner(file)

	// A simple state machine to parse SRT format
	state := 0 // 0: Index, 1: Time, 2: Text, 3: Blank line

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Ignore BOM character if present
		line = strings.TrimPrefix(line, "\xef\xbb\xbf")

		switch state {
		case 0: // Expecting Index
			if line == "" {
				continue
			}
			idx, err := strconv.Atoi(line)
			if err != nil {
				// Sometimes SRT formatting is broken and there's no index.
				// We can try to be forgiving, but for now we expect strict SRT.
				continue
			}
			currentEntry = &SubtitleEntry{Index: idx}
			state = 1
		case 1: // Expecting Time range "00:00:00,000 --> 00:00:00,000"
			parts := strings.Split(line, " --> ")
			if len(parts) == 2 {
				currentEntry.Start = strings.TrimSpace(parts[0])
				currentEntry.End = strings.TrimSpace(parts[1])
				state = 2
			} else {
				state = 0 // Reset on failure
			}
		case 2: // Expecting Text
			if line == "" {
				// End of subtitle text
				entries = append(entries, *currentEntry)
				state = 0 // Back to expecting Index
			} else {
				if currentEntry.Text == "" {
					currentEntry.Text = line
				} else {
					currentEntry.Text += "\n" + line
				}
			}
		}
	}

	// Catch the last entry if the file doesn't end with a blank line
	if state == 2 && currentEntry != nil && currentEntry.Text != "" {
		entries = append(entries, *currentEntry)
	}

	return entries, scanner.Err()
}

// WriteSRT writes a slice of SubtitleEntry objects to an SRT file.
func WriteSRT(filePath string, entries []SubtitleEntry) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for i, entry := range entries {
		// Enforce index order
		idx := i + 1
		writer.WriteString(fmt.Sprintf("%d\n%s --> %s\n%s\n\n", idx, entry.Start, entry.End, entry.Text))
	}
	return writer.Flush()
}

// ConvertSRTTimeToDuration converts "HH:MM:SS,mmm" to time.Duration
func ConvertSRTTimeToDuration(srtTime string) (time.Duration, error) {
	srtTime = strings.ReplaceAll(srtTime, ",", ".")
	parts := strings.Split(srtTime, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid SRT time format: %s", srtTime)
	}
	durStr := fmt.Sprintf("%sh%sm%ss", parts[0], parts[1], parts[2])
	return time.ParseDuration(durStr)
}
