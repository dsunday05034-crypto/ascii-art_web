package main

import "fmt"

const (
	charHeight = 8
	separator  = 1
	topOffset  = 1
	startAscii = 32
	maxAscii   = 126
)

func getCharacterRow(ch rune, row int, bannerLines []string) (string, error) {
	if ch < startAscii || ch > maxAscii {
		ch = startAscii
	}
	index := int(ch) - startAscii
	startLine := topOffset + index*(charHeight+separator)
	lineIndex := startLine + row

	if lineIndex < 0 || lineIndex >= len(bannerLines) {
		return "", fmt.Errorf("error: %v", lineIndex)
	}
	return bannerLines[lineIndex], nil
}
