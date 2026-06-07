package main

import (
	"strings"
)

func printAscii(input string, banner string) (string, error) {

	filePath := "banners/" + banner + ".txt"

	content, err := readFile(filePath)
	if err != nil {
		return "", err
	}

	bannerLines := strings.Split(content, "\n")
	input = strings.ReplaceAll(input, "\\n", "\n")
	inputLines := strings.Split(input, "\n")

	var result strings.Builder

	for _, line := range inputLines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		for row := 0; row < charHeight; row++ {
			for _, ch := range line {
				charRow, err := getCharacterRow(ch, row, bannerLines)
				if err != nil {
					return "", err
				}
				result.WriteString(charRow)
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}
