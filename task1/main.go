package main

import (
	"fmt"
	"math"
)

const (
	_ = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	switch {
	case bytes < 0:
		return "invalid"
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}
	hours := seconds / SecondsPerHour
	minutes := (seconds % SecondsPerHour) / SecondsPerMinute
	remaining := seconds % SecondsPerMinute

	switch {
	case hours > 0:
		return fmt.Sprintf("%dh %02dm %02ds", hours, minutes, remaining)
	case minutes > 0:
		return fmt.Sprintf("%dm %02ds", minutes, remaining)
	default:
		return fmt.Sprintf("%ds", remaining)
	}
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", fmt.Errorf("pages must not be negative")
	}
	if pagesPerHour <= 0 || math.IsNaN(pagesPerHour) {
		return "", fmt.Errorf("pages per hour must be positive")
	}
	seconds := int(math.Round(float64(pages) / pagesPerHour * float64(SecondsPerHour)))
	return FormatDuration(seconds), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n", HumanSize(0), HumanSize(512), HumanSize(KB+KB/2), HumanSize(5*MB))
	fmt.Printf("%s | %s | %s\n", HumanSize(3*GB), HumanSize(TB), HumanSize(-1))
	fmt.Printf("%s | %s | %s | %s\n", FormatDuration(2*SecondsPerHour+5*SecondsPerMinute+9), FormatDuration(5*SecondsPerMinute+9), FormatDuration(9), FormatDuration(-1))

	for _, example := range []struct {
		pages int
		speed float64
	}{{352, 40}, {120, 45}, {120, 0}} {
		result, err := ReadingTime(example.pages, example.speed)
		if err != nil {
			fmt.Println("error:", err)
		} else {
			fmt.Printf("%d pages at %g pages/hour: %s\n", example.pages, example.speed, result)
		}
	}
}
