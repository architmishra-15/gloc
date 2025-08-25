package main

import (
	"fmt"
	"os"
)

// FormatFileSize formats file size in bytes to human readable format
func FormatFileSize(bytes uint64) string {
	const unit = 1024
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	units := []string{"KB", "MB", "GB", "TB", "PB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}

// GetFileSize returns the size of a file in bytes
func GetFileSize(filepath string) (uint64, error) {
	fileInfo, err := os.Stat(filepath)
	if err != nil {
		return 0, err
	}
	return uint64(fileInfo.Size()), nil
}
