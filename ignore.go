// ignore.go

/*

This is similar to how .gitignore works in git, it was inspired by tokei ignore feature.
This will also be made to follow the .gitignore files, and user can also create their own .glocignore file or any file with ignore in it.

If you don't want to ignore anything, just add `--all` flag in the command line and no ignore files will be followed.

*/

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

type IgnoreRules struct {
	Pattern    []byte // The actual pattern/string
	IsNegative bool   // true if the line starts with `!`
	IsDir      bool   // true if name ends with `/`
	IsAbsolute bool   // true if name starts with `/`
}

type GlocIgnore struct {
	Rules []IgnoreRules
}

func NewGlocIgnore() *GlocIgnore {
	return &GlocIgnore{
		Rules: make([]IgnoreRules, 0),
	}
}

func (gi *GlocIgnore) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if os.IsNotExist(err) {
		return nil
	}
	check(err)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())

		if len(line) == 0 || bytes.HasPrefix(line, []byte("#")) {
			continue
		}

		rule := gi.parseRule(line)
		gi.Rules = append(gi.Rules, rule)
	}
	return scanner.Err()
}

func (gi *GlocIgnore) parseRule(line []byte) IgnoreRules {
	rule := IgnoreRules{}
	pattern := line

	// matches only the prefix
	var match = func(pat, pat2 string) bool {
		if pat2 == "suffix" {
			return bytes.HasSuffix(pattern, []byte(pat))
		}
		return bytes.HasPrefix(pattern, []byte(pat))
	}

	if match("!", "prefix") {
		rule.IsNegative = true
		pattern = pattern[1:]
	}

	if match("/", "prefix") {
		rule.IsAbsolute = true
		pattern = pattern[1:]
	}

	if match("/", "suffix") {
		rule.IsDir = true
		pattern = bytes.TrimSuffix(pattern, []byte("/"))
	}

	rule.Pattern = pattern
	return rule
}

func (gi *GlocIgnore) ShouldIgnore(path []byte, isDir bool) bool {
	ignored := false

	for _, rule := range gi.Rules {
		if gi.matchesRule(rule, path, isDir) {
			ignored = !rule.IsNegative // If it's a negation rule, don't ignore
		}
	}
	return ignored
}

// check if a path matches a specific ignore rule
func (gi *GlocIgnore) matchesRule(rule IgnoreRules, path []byte, isDir bool) bool {

	// If rule is directory-only but path is not a directory, no match
	if rule.IsDir && !isDir {
		return false
	}

	// Clean the path (remove leading ./ etc)
	cleanPath := CleanBytes(path)
	if bytes.Equal(cleanPath, []byte(".")) {
		cleanPath = []byte("")
	}

	// Handling absolute paths
	if rule.IsAbsolute {
		return gi.matchPattern(rule.Pattern, cleanPath)
	}

	parts := bytes.Split(cleanPath, []byte("\\"))

	if gi.matchPattern(rule.Pattern, cleanPath) {
		return true
	}

	for i := 0; i < len(parts); i++ {
		// Check individual segments
		if gi.matchPattern(rule.Pattern, parts[i]) {
			return true
		}

		// Check suffixes (for patterns like "*.go" matching "src/main.go")
		if i < len(parts) {
			suffix := JoinBytes(parts[i:]...)
			if gi.matchPattern(rule.Pattern, suffix) {
				return true
			}
		}
	}

	return false

}

func (gi *GlocIgnore) matchPattern(pattern []byte, path []byte) bool {
	// Simple cases first
	if bytes.Equal(pattern, path) {
		return true
	}

	// handle wildcard
	return gi.wildCardMatch(pattern, path)
}

func (gi *GlocIgnore) wildCardMatch(pattern, path []byte) bool {
	return wildcardMatchRecursive(pattern, path, 0, 0)
}

func wildcardMatchRecursive(pattern, str []byte, p, s int) bool {
	if p == len(pattern) {
		return s == len(str)
	}

	// End of string but pattern has non-* characters left
	if s == len(str) {
		// Check if remaining pattern is all *
		for i := p; i < len(pattern); i++ {
			if pattern[i] != '*' {
				return false
			}
		}
		return true
	}

	// Handle different pattern characters
	switch pattern[p] {
	case '*':
		// * matches any sequence of characters
		// Try matching * with empty string (skip *)
		if wildcardMatchRecursive(pattern, str, p+1, s) {
			return true
		}
		// Try matching * with one character and continue
		return wildcardMatchRecursive(pattern, str, p, s+1)

	case '?':
		// ? matches any single character
		return wildcardMatchRecursive(pattern, str, p+1, s+1)

	default:
		// Regular character must match exactly
		if pattern[p] == str[s] {
			return wildcardMatchRecursive(pattern, str, p+1, s+1)
		}
		return false
	}

}

// AddRule manually adds a rule (useful for testing or programmatic rules)
func (gi *GlocIgnore) AddRule(pattern []byte) {
	rule := gi.parseRule(pattern)
	gi.Rules = append(gi.Rules, rule)
}
