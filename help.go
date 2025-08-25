package main

import (
	"fmt"
	"runtime"
	"strings"
)

// Reset code to clear all formatting.
const Reset = "\033[0m"
const repoUrl = "https://github.com/architmishra-15/gloc"

// ANSI escape codes for text styles.
const (
	Bold      = "\033[1m"
	Dim       = "\033[2m"
	Italic    = "\033[3m"
	Underline = "\033[4m"
	Blink     = "\033[5m"
	Reverse   = "\033[7m"
	Hidden    = "\033[8m"
	Strike    = "\033[9m"
)

// ANSI escape codes for standard foreground colors.
const (
	FgBlack   = "\033[30m"
	FgRed     = "\033[31m"
	FgGreen   = "\033[32m"
	FgYellow  = "\033[33m"
	FgBlue    = "\033[34m"
	FgMagenta = "\033[35m"
	FgCyan    = "\033[36m"
	FgWhite   = "\033[37m"
)

// ANSI escape codes for standard background colors.
const (
	BgBlack   = "\033[40m"
	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
	BgWhite   = "\033[47m"
)

// Bright/High intensity foreground colors
const (
	FgBrightBlack   = "\033[90m"
	FgBrightRed     = "\033[91m"
	FgBrightGreen   = "\033[92m"
	FgBrightYellow  = "\033[93m"
	FgBrightBlue    = "\033[94m"
	FgBrightMagenta = "\033[95m"
	FgBrightCyan    = "\033[96m"
	FgBrightWhite   = "\033[97m"
)

func Help() {
	// Header with program name and version info
	fmt.Printf("\n")
	fmt.Printf("%s%s┌─────────────────────────────────────────────────────────────────────────┐%s\n", FgCyan, Bold, Reset)
	fmt.Printf("%s%s│                                  GLOC                                   │%s\n", FgCyan, Bold, Reset)
	fmt.Printf("%s%s│              %sA fast line counter inspired by cloc and tokei%s             │%s\n", FgCyan, Bold, FgBrightWhite, FgCyan+Bold, Reset)
	fmt.Printf("%s%s└─────────────────────────────────────────────────────────────────────────┘%s\n", FgCyan, Bold, Reset)
	fmt.Printf("\n")

	// Usage section
	fmt.Printf("%s%s%sUSAGE:%s\n", FgBrightGreen, Bold, Underline, Reset)
	fmt.Printf("    %s%sgloc%s %s[FLAGS] [OPTIONS] [PATH]%s\n\n", FgGreen, Bold, Reset, FgBrightBlue, Reset)

	// Description
	fmt.Printf("%s%s%sDESCRIPTION:%s\n", FgBrightMagenta, Bold, Underline, Reset)
	fmt.Printf("    Count lines of code in your project with blazing speed. Supports multiple\n")
	fmt.Printf("    programming languages and provides detailed statistics including files,\n")
	fmt.Printf("    blank lines, comments, and code lines. Can also display file sizes.\n\n")

	// Arguments section
	fmt.Printf("%s%s%sARGUMENTS:%s\n", FgBrightBlue, Bold, Underline, Reset)
	fmt.Printf("    %s%-20s%s  %sPath to directory to analyze%s\n", FgYellow, "PATH", Reset, FgWhite, Reset)
	fmt.Printf("    %s%-20s%s  %s[Optional] Defaults to current directory (.)%s\n", FgBrightBlack, "", Reset, FgBrightBlack, Reset)
	fmt.Printf("\n")

	// Flags section
	fmt.Printf("%s%s%sFLAGS:%s\n", FgBrightRed, Bold, Underline, Reset)
	
	flags := []struct {
		flag, shortFlag, description, defaultVal string
	}{
		{"--no-dotfiles", "", "Exclude files and directories starting with dot", "false"},
		{"-s", "", "Show file sizes and sort output by size (largest first)", "false"},
		{"--workers", "", "Number of concurrent worker threads", fmt.Sprintf("%d", runtime.NumCPU()*2)},
		{"--help", "-h", "Display this help message and exit", ""},
		{"--version", "-v", "Display version information and exit", ""},
	}

	for _, f := range flags {
		flagStr := f.flag
		if f.shortFlag != "" {
			flagStr = f.flag + ", " + f.shortFlag
		}
		fmt.Printf("    %s%-25s%s  %s%s%s", FgYellow, flagStr, Reset, FgWhite, f.description, Reset)
		if f.defaultVal != "" {
			fmt.Printf(" %s[default: %s%s%s]%s", FgBrightBlack, FgCyan, f.defaultVal, FgBrightBlack, Reset)
		}
		fmt.Printf("\n")
	}
	fmt.Printf("\n")

	// Examples section
	fmt.Printf("%s%s%sEXAMPLES:%s\n", FgBrightYellow, Bold, Underline, Reset)

	examples := []struct {
		command, description string
	}{
		{"gloc", "Analyze current directory"},
		{"gloc /path/to/project", "Analyze specific directory"},
		{"gloc -s", "Show file sizes, sorted by size"},
		{"gloc --no-dotfiles", "Exclude dotfiles and dot directories"},
		{"gloc -s --no-dotfiles /src", "Combine flags: show sizes, exclude dotfiles, analyze /src"},
		{"gloc --workers 8", "Use 8 worker threads for processing"},
	}

	for _, ex := range examples {
		fmt.Printf("    %s$%s %s%-40s%s %s# %s%s\n", 
			FgBrightBlack, Reset, FgGreen+Bold, ex.command, Reset, 
			FgBrightBlack, ex.description, Reset)
	}
	fmt.Printf("\n")


	// Supported languages note
	// fmt.Printf("%s%s%sFEATURES:%s\n", FgBrightCyan, Bold, Underline, Reset)
	// features := []string{
	// 	"🚀 High-performance concurrent processing",
	// 	"📊 Detailed statistics (files, lines, blanks, comments, code)",
	// 	"📁 File size reporting with human-readable format",
	// 	"🎯 Multiple programming language support",
	// 	"⚡ Memory-efficient byte-based processing",
	// 	"🔧 Configurable worker threads",
	// 	"📋 Clean, formatted output",
	// 	"🙈 Dotfile exclusion support",
	// }
	//
	// for _, feature := range features {
	// 	fmt.Printf("    %s%s%s\n", FgWhite, feature, Reset)
	// }
	// fmt.Printf("\n")

	// Performance info
	fmt.Printf("%s%s%sPERFORMANCE:%s\n", FgBrightRed, Bold, Underline, Reset)
	// fmt.Printf("    • Uses byte-based processing for %s4-6x speed improvement%s\n", FgBrightGreen, Reset)
	fmt.Printf("    • Concurrent processing with %s%d default workers%s\n", FgBrightGreen, runtime.NumCPU()*2, Reset)
	fmt.Printf("    • Memory-efficient file handling\n")
	fmt.Printf("    • Optimized pattern matching for comments\n\n")

	// Footer
	fmt.Printf("%s%s%s", FgBrightBlack, strings.Repeat("─", 113), Reset)
	fmt.Printf("\n%sFor more information or to report issues, visit the project repository - %s%s%s%s\n", FgBrightBlack, Reset, Underline, repoUrl, Reset)
	fmt.Printf("%s%s%s", FgBrightBlack, strings.Repeat("─", 113), Reset)
	fmt.Printf("\n\n")
}

func Version() {
	fmt.Printf("Version: %s\n© Archit Mishra 2025.", version)
}
