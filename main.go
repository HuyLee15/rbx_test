package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	logDay1 := "./data_log/06-09-2025.txt"
	logDay2 := "./data_log/07-09-2025.txt"

	// lấy data log từ file 1
	customersDay1, err := readLogFile(logDay1)
	if err != nil {
		panic(err)
	}

	// lấy data log từ file 2
	customersDay2, err := readLogFile(logDay2)
	if err != nil {
		panic(err)
	}

	// Tìm khách hàng trung thành
	loyalCustomers := []string{}
	for customerID, pagesDay1 := range customersDay1 {
		pagesDay2, exists := customersDay2[customerID]
		if !exists {
			continue
		}
		if len(pagesDay1) >= 2 && len(pagesDay2) >= 2 {
			loyalCustomers = append(loyalCustomers, customerID)
		}
	}

	// In kết quả
	if len(loyalCustomers) == 0 {
		fmt.Println("Không tìm thấy khách hàng trung thành nào.")
	} else {
		fmt.Println("Danh sách khách hàng trung thành:")
		for _, c := range loyalCustomers {
			fmt.Println(" -", c)
		}
	}
}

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
