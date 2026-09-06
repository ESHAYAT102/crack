package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	inputPath := flag.String("i", "", "input password file")
	outputPath := flag.String("o", "list.txt", "output wordlist file")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "Usage: crack -i INPUT [-o OUTPUT]") }
	flag.Parse()
	if *inputPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	input, err := os.Open(*inputPath)
	if err != nil {
		fail(err)
	}
	defer input.Close()

	words, err := readWords(input)
	if err != nil {
		fail(err)
	}

	original := append([]string(nil), words...)
	for _, word := range original {
		words = append(words, strings.ToUpper(word))
	}

	output, err := os.Create(*outputPath)
	if err != nil {
		fail(err)
	}
	defer output.Close()

	writer := bufio.NewWriter(output)
	defer writer.Flush()
	for _, first := range words {
		for _, second := range words {
			if _, err := fmt.Fprintln(writer, first+second); err != nil {
				fail(err)
			}
		}
	}
}

func readWords(file *os.File) ([]string, error) {
	var words []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		words = append(words, strings.TrimSpace(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return words, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
