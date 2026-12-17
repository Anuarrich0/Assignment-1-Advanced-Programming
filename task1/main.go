package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	var unit string
	var size int64
	switch {
	case bytes < 0:
		return "invalid"
	case bytes >= TB:
		unit, size = "TB", TB
	case bytes >= GB:
		unit, size = "GB", GB
	case bytes >= MB:
		unit, size = "MB", MB
	case bytes >= KB:
		unit, size = "KB", KB
	default:
		return fmt.Sprintf("%d B", bytes)
	}
	return fmt.Sprintf("%.2f %s", float64(bytes)/float64(size), unit)
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}
	minutes := seconds % SecondsPerHour / SecondsPerMinute
	remainder := seconds % SecondsPerMinute
	switch {
	case seconds >= SecondsPerHour:
		return fmt.Sprintf("%dh %02dm %02ds", seconds/SecondsPerHour, minutes, remainder)
	case seconds >= SecondsPerMinute:
		return fmt.Sprintf("%dm %02ds", minutes, remainder)
	default:
		return fmt.Sprintf("%ds", seconds)
	}
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", errors.New("pages must not be negative")
	}
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}
	seconds := math.Round(float64(pages) / pagesPerHour * float64(SecondsPerHour))
	return FormatDuration(int(seconds)), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n", HumanSize(0), HumanSize(512), HumanSize(KB+KB/2), HumanSize(5*MB))
	fmt.Printf("%s | %s | %s\n", HumanSize(3*GB), HumanSize(TB), HumanSize(-1))
	fmt.Printf("%s | %s | %s | %s\n", FormatDuration(2*SecondsPerHour+5*SecondsPerMinute+9), FormatDuration(5*SecondsPerMinute+9), FormatDuration(9), FormatDuration(-1))

	for _, example := range []struct {
		pages int
		speed float64
	}{{352, 40}, {120, 45}, {120, 0}} {
		duration, err := ReadingTime(example.pages, example.speed)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("%d pages at %g pages/hour: %s\n", example.pages, example.speed, duration)
	}
}
