package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readFile(input string) (string, error) {
	inputfile, err := os.Open(input)
	if err != nil {
		return "", err
	}
	defer inputfile.Close()

	sample := bufio.NewScanner(inputfile)
	var result []string

	for sample.Scan() {
		result = append(result, sample.Text())
	}

	err = sample.Err()
	if err != nil {
		return "", err
	}
	return strings.Join(result, "\n"), nil
}

func printAscii(input string, banner string) (string, error) {
	filepath := "banners/" + banner + ".txt"
	content, err := readFile(filepath)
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
		}
		for row := 0; row < 8; row++ {
			for _, char := range line {
				if char < 32 || char > 126 {
					char = 32
				}
				index := int(char) - 32
				startLine := 1 + index*(8+1)
				lineIndex := startLine + row

				if lineIndex >= 0 && lineIndex < len(bannerLines) {
					result.WriteString(bannerLines[lineIndex])
				} else {
					return "", fmt.Errorf("lime index %v out of range", lineIndex)
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}
