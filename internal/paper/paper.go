// Package paper reads PDF files: the text layer when there is one, otherwise
// the text recognition built into macOS.
package paper

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework PDFKit -framework Vision
#include <stdlib.h>
#include "paper.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unsafe"
)

// Line is one line of a page. Coordinates are shares of the page, from its top left corner.
type Line struct {
	Page                int
	X, Y, Width, Height float64
	Scanned             bool // recognized from an image
	Text                string
}

// Read returns the lines of a PDF file.
func Read(path string) ([]Line, error) {
	lines, err := read(path, 1, C.PAPER_MIXED)
	if err != nil || !Garbled(lines) {
		return lines, err
	}
	return read(path, 1, C.PAPER_IMAGES)
}

// ReadText returns the lines of the text layer from a page on; pages are
// counted from 1. Pictures are left out.
func ReadText(path string, page int) ([]Line, error) {
	if page < 1 {
		return nil, fmt.Errorf("page %d of %s: pages are counted from 1", page, path)
	}
	return read(path, page, C.PAPER_TEXT)
}

func read(path string, page int, mode C.enum_paper_mode) ([]Line, error) {
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	var problem *C.char
	out := C.paper_read(name, C.ulong(page-1), mode, &problem)
	if out == nil {
		defer C.free(unsafe.Pointer(problem))
		return nil, errors.New(C.GoString(problem))
	}
	defer C.free(unsafe.Pointer(out))
	return parse(C.GoString(out))
}

var (
	word  = regexp.MustCompile(`\p{L}{4,}`)
	mixed = regexp.MustCompile(`\p{Latin}\p{Cyrillic}|\p{Cyrillic}\p{Latin}|\p{Ll}\p{Lu}`)
)

// Garbled tells whether the text layer was made by poor recognition of a scan:
// "рЕшЕ,ниЕ клзлнскоЙ дуI\4ы". Among 370 files of Kazan good texts have up to
// 0.5% of such words and broken ones start at 7%.
func Garbled(lines []Line) bool {
	all, bad := 0, 0
	for _, line := range lines {
		if line.Scanned {
			continue
		}
		for _, w := range word.FindAllString(line.Text, -1) {
			if all++; mixed.MatchString(w) {
				bad++
			}
		}
	}
	return bad*100 > all*4
}

// lawNumber finds "№ 150-Ф3": in 86 laws of December 2026 four numbers of ten
// were recognized with the digit three instead of the letter.
var lawNumber = regexp.MustCompile(`(\d\s?-\s?ФК?)3`)

func parse(out string) ([]Line, error) {
	var lines []Line
	for row := range strings.Lines(out) {
		fields := strings.SplitN(strings.TrimSuffix(row, "\n"), "\t", 7)
		if len(fields) != 7 {
			return nil, fmt.Errorf("unexpected row %q", row)
		}
		var numbers [5]float64
		for i := range numbers {
			n, err := strconv.ParseFloat(fields[i], 64)
			if err != nil {
				return nil, fmt.Errorf("row %q: %w", row, err)
			}
			numbers[i] = n
		}
		scanned, text := fields[5] == "scan", fields[6]
		if scanned {
			text = lawNumber.ReplaceAllString(text, "${1}З")
		}
		lines = append(lines, Line{int(numbers[0]), numbers[1], numbers[2], numbers[3], numbers[4], scanned, text})
	}
	return lines, nil
}
