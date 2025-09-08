package main

import (
	"bufio"
	"os"
	"strings"
)

func readLogFile(filename string) (map[string]map[string]struct{}, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	customers := make(map[string]map[string]struct{})
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue // bỏ qua dòng lỗi
		}
		pageID := parts[1]
		customerID := parts[2]

		if _, ok := customers[customerID]; !ok {
			customers[customerID] = make(map[string]struct{})
		}
		customers[customerID][pageID] = struct{}{}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return customers, nil
}
