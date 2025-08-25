/*

The main entry point of the program. gloc is the Go rewrite of the `cloc` with taking inspirations from Tokei, with it's ignorefiles rules where user can skip the files or directory by mentioning it in a ignore file - like .gitignore or such.

The code uses byte instead of string for speed, using `byte` instead of string, gave a speed boost of about 4-6x.
*/

package main

import (
	"bytes"
	"flag"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const version = "2.0.2"

type Stats struct {
	Files, Lines, Blanks, Comments, Size uint64
}

// Optimized file processing - read entire file and process in memory
func processFile(path string) (string, Stats) {
	ext := filepath.Ext(path)
	tokens := commentTokens[ext]
	lang := detectLang(ext)

	file, err := os.Open(path)
	if err != nil {
		return lang, Stats{}
	}
	defer file.Close()
	var stats Stats

	//get File Size
	fileInfo, err := file.Stat()
	if err != nil {
		return lang, Stats{}
	}
	fileSize := uint64(fileInfo.Size())
	stats.Size = fileSize

	// Read entire file into memory
	content, err := io.ReadAll(file)
	if err != nil {
		return lang, Stats{}
	}

	stats.Files = 1

	// Process content using bytes for better performance
	lines := bytes.Split(content, []byte{'\n'})
	stats.Lines = uint64(len(lines))

	var inBlockComment bool
	var blockEndToken []byte

	for _, line := range lines {
		line = bytes.TrimSpace(line)

		if len(line) == 0 {
			stats.Blanks++
			continue
		}

		if inBlockComment {
			stats.Comments++
			if bytes.Contains(line, blockEndToken) {
				inBlockComment = false
			}
			continue
		}

		isComment := false

		// Check for block comment start
		for _, token := range tokens {
			tokenBytes := []byte(token)
			if (token == "/*" || token == "<!--" || token == `"""` || token == "'''") &&
				bytes.Contains(line, tokenBytes) {
				inBlockComment = true
				switch token {
				case "/*":
					blockEndToken = []byte("*/")
				case "<!--":
					blockEndToken = []byte("-->")
				case `"""`:
					blockEndToken = []byte(`"""`)
				case "'''":
					blockEndToken = []byte("'''")
				}
				stats.Comments++
				isComment = true
				break
			}
		}

		if !isComment {
			// Check for line comment
			for _, token := range tokens {
				tokenBytes := []byte(token)
				if bytes.HasPrefix(line, tokenBytes) {
					stats.Comments++
					isComment = true
					break
				}
			}
		}
	}

	return lang, stats
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	noDot := flag.Bool("no-dotfiles", false, "exclude files/dirs starting with dot")
	size := flag.Bool("s", false, "show file sizes and print sorted by size (largest first)")
	workers := flag.Int("workers", runtime.NumCPU()*2, "number of concurrent workers") // Reduced workers
	showHelp := flag.Bool("help", false, "show help")
	showHelpShort := flag.Bool("h", false, "show help")
	showVersion := flag.Bool("version", false, "print version")
	showVersionShort := flag.Bool("v", false, "print version")

	flag.Parse()

	// Handle version flag
    if *showVersion || *showVersionShort {
        Version()
        return
    }

    // Handle help flag
    if *showHelp || *showHelpShort {
        Help()
        return
    }

	// Get directory from command line arguments, default to current directory
	var dir string
	args := flag.Args()
	if len(args) > 0 {
			dir = args[0]
	} else {
		dir = "."
	}

	// Gather all paths
	var paths []string
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() && name == ".git" {
			return filepath.SkipDir
		}
		if *noDot && strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			ext := filepath.Ext(name)
			if _, ok := commentTokens[ext]; ok {
				paths = append(paths, path)
			}
		}
		return nil
	})

	// Process files with worker pool
	filesCh := make(chan string, len(paths))
	resultsCh := make(chan struct {
		lang  string
		stats Stats
	}, len(paths))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range filesCh {
				lang, stats := processFile(path)
				resultsCh <- struct {
					lang  string
					stats Stats
				}{lang, stats}
			}
		}()
	}

	// Send all files to workers
	go func() {
		for _, path := range paths {
			filesCh <- path
		}
		close(filesCh)
		wg.Wait()
		close(resultsCh)
	}()

	// Aggregate results
	agg := make(map[string]Stats)
	for result := range resultsCh {
		stats := agg[result.lang]
		stats.Files += result.stats.Files
		stats.Lines += result.stats.Lines
		stats.Blanks += result.stats.Blanks
		stats.Comments += result.stats.Comments
		stats.Size += result.stats.Size
		agg[result.lang] = stats
	}

	PrintResults(agg, *size)
}
