package main

import (
	"fmt"
	"sort"
	"strings"
)

type LanguageStats struct {
	Language string
	Stats Stats
}

// PrintResults prints the aggregated results with optional size display and sorting
func PrintResults(agg map[string]Stats, showSize bool) {
	// Convert map to slice for sorting
	var langStats []LanguageStats
	for lang, stats := range agg {
		langStats = append(langStats, LanguageStats{
			Language: lang,
			Stats:    stats,
		})
	}

	// Sort by size if showSize is true, otherwise keep original order
	if showSize {
		sort.Slice(langStats, func(i, j int) bool {
			return langStats[i].Stats.Size > langStats[j].Stats.Size // Largest first
		})
	} else {
		// Sort alphabetically by language name for consistent output
		sort.Slice(langStats, func(i, j int) bool {
			return langStats[i].Language < langStats[j].Language
		})
	}

	// Print header
	if showSize {
		fmt.Println(strings.Repeat("-", 95))
		fmt.Printf("%-15s %8s %10s %10s %10s %15s\n", "Language", "Files", "Blank", "Comment", "Code", "Size")
		fmt.Println(strings.Repeat("-", 95))
	} else {
		fmt.Println(strings.Repeat("-", 80))
		fmt.Printf("%-15s %8s %10s %10s %10s\n", "Language", "Files", "Blank", "Comment", "Code")
		fmt.Println(strings.Repeat("-", 80))
	}

	// Print each language's stats
	var sum Stats
	for _, langStat := range langStats {
		code := langStat.Stats.Lines - langStat.Stats.Blanks - langStat.Stats.Comments
		
		if showSize {
			fmt.Printf("%-15s %8d %10d %10d %10d %15s\n", 
				langStat.Language, 
				langStat.Stats.Files, 
				langStat.Stats.Blanks, 
				langStat.Stats.Comments, 
				code, 
				FormatFileSize(langStat.Stats.Size))
		} else {
			fmt.Printf("%-15s %8d %10d %10d %10d\n", 
				langStat.Language, 
				langStat.Stats.Files, 
				langStat.Stats.Blanks, 
				langStat.Stats.Comments, 
				code)
		}

		// Accumulate totals
		sum.Files += langStat.Stats.Files
		sum.Blanks += langStat.Stats.Blanks
		sum.Comments += langStat.Stats.Comments
		sum.Lines += langStat.Stats.Lines
		sum.Size += langStat.Stats.Size
	}

	// Print summary
	if showSize {
		fmt.Println(strings.Repeat("-", 95))
		fmt.Printf("%-15s %8d %10d %10d %10d %15s\n", 
			"SUM:", 
			sum.Files, 
			sum.Blanks, 
			sum.Comments, 
			sum.Lines-sum.Blanks-sum.Comments, 
			FormatFileSize(sum.Size))
		fmt.Println(strings.Repeat("-", 95))
	} else {
		fmt.Println(strings.Repeat("-", 80))
		fmt.Printf("%-15s %8d %10d %10d %10d\n", 
			"SUM:", 
			sum.Files, 
			sum.Blanks, 
			sum.Comments, 
			sum.Lines-sum.Blanks-sum.Comments)
		fmt.Println(strings.Repeat("-", 80))
	}
}

