// paths.go

/*

This file contains the re-implementation of some of the functions already implemented in the path/filepath package.

Since the implementations in that package mainly deals with strings, whereas []byte has been used throughout the
project, it was necessary to re-implement the functions with byte.

*/

package main

import (
	"os"
	"runtime"
)

// filepath.Clean function but takes byte and returns byte for zero allocation and faster execution.
func CleanBytes(path []byte) []byte {
	if len(path) == 0 {
		return []byte(".")
	}

	// 1. Extract Windows volume or UNC prefix if any
	var prefix []byte
	rest := path

	// Check UNC \\host\share\...
	if len(rest) >= 2 && rest[0] == '\\' && rest[1] == '\\' {
		// UNC: consume \\host\share
		i := 2
		// host
		for i < len(rest) && rest[i] != '\\' && rest[i] != '/' {
			i++
		}
		i++ // skip separator
		for i < len(rest) && rest[i] != '\\' && rest[i] != '/' {
			i++
		}
		// prefix ends here
		prefix = rest[:i]
		rest = rest[i:]
	} else if len(rest) >= 2 && isAlpha(rest[0]) && rest[1] == ':' {
		// Drive letter like "C:"
		prefix = rest[:2]
		rest = rest[2:]
	}

	isSep := func(c byte) bool {
		return c == '/' || c == '\\'
	}

	// 2. Normalize separators, split into segments
	var out [][]byte
	segStart := 0
	for i := 0; i <= len(rest); i++ {
		if i == len(rest) || isSep(rest[i]) {
			seg := rest[segStart:i]
			segStart = i + 1
			if len(seg) == 0 || (len(seg) == 1 && seg[0] == '.') {
				// Skip "." and empty
			} else if len(seg) == 2 && seg[0] == '.' && seg[1] == '.' {
				if len(out) > 0 {
					out = out[:len(out)-1]
				}
			} else {
				out = append(out, seg)
			}
		}
	}

	// 3. If nothing left, return prefix or "."
	if len(out) == 0 {
		if len(prefix) > 0 {
			return append(prefix, pathSeparator())
		}
		return []byte(".")
	}

	// 4. Rebuild with OS-specific separator
	sep := pathSeparator()
	total := 0
	for _, seg := range out {
		total += len(seg)
	}
	total += (len(out) - 1)
	if len(prefix) > 0 {
		total += len(prefix)
	}

	result := make([]byte, total)
	pos := 0

	// Copy prefix
	if len(prefix) > 0 {
		pos += copy(result[pos:], prefix)
		if len(out) > 0 && !isSep(prefix[len(prefix)-1]) {
			result[pos] = sep
			pos++
		}
	}

	for i, seg := range out {
		if i > 0 {
			result[pos] = sep
			pos++
		}
		pos += copy(result[pos:], seg)
	}

	return result
}

// filepath.Join re-definition
func JoinBytes(elem ...[]byte) []byte {
	if len(elem) == 0 {
		return []byte(".")
	}

	sep := os.PathSeparator
	isSep := func(b byte) bool {
		return b == '/' || b == '\\'
	}

	var out []byte
	var last byte

	for i, e := range elem {
		if len(e) == 0 {
			continue
		}
		if i > 0 {
			switch {
			case isSep(last):
				for len(e) > 0 && isSep(e[0]) {
					e = e[1:]
				}
				if len(out) == 1 && out[0] == '\\' && len(e) >= 2 && e[0] == '?' && e[1] == '?' {
					out = append(out, '.', '\\')
				}
			case last == ':':
				// Drive-relative (C:dir) path — no separator added.
			default:
				out = append(out, byte(sep))
			}
		}
		out = append(out, e...)
		last = e[len(e)-1]
	}

	if len(out) == 0 {
		return []byte("")
	}
	return CleanBytes(out)
}

// helper functions

func isAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func pathSeparator() byte {
	if runtime.GOOS == "windows" {
		return '\\'
	}
	return '/'
}
