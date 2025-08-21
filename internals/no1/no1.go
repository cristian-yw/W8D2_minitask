package no1

import (
	"bufio"
	"fmt"
	"os"
)

func ReadFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("Gagal membuka file: %w", err)
	}
	var result string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result += scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		panic(fmt.Sprintf("gagal membaca konten: %v", err))
	}
	defer file.Close()
	return result, nil
}
