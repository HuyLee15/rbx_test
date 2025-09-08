package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

func main() {
	logDay1 := "./data_log/06-09-2025.txt"
	logDay2 := "./data_log/07-09-2025.txt"

	var wg sync.WaitGroup
	resultChan := make(chan map[string]int, 2)

	// chạy song song đọc 2 file
	wg.Add(2)
	go readLogFile(logDay1, &wg, resultChan)
	go readLogFile(logDay2, &wg, resultChan)

	wg.Wait()
	close(resultChan)

	results := []map[string]int{}
	for r := range resultChan {
		if r != nil {
			results = append(results, r)
		}
	}

	if len(results) < 2 {
		fmt.Println("Không đọc được đủ dữ liệu từ 2 file log.")
		return
	}

	customersDay1 := results[0]
	customersDay2 := results[1]

	// Tìm khách hàng trung thành
	loyalCustomers := []string{}
	for customerID, pagesDay1 := range customersDay1 {
		pagesDay2, exists := customersDay2[customerID]
		if !exists {
			continue
		}
		if pagesDay1 >= 2 && pagesDay2 >= 2 {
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

func readLogFile(filename string, wg *sync.WaitGroup, resultChan chan<- map[string]int) {
	defer wg.Done()

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", filename, err)
		resultChan <- nil
		return
	}
	defer file.Close()

	customers := make(map[string]map[string]struct{})
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) != 3 {
			continue
		}
		pageID := parts[1]
		customerID := parts[2]

		if _, ok := customers[customerID]; !ok {
			customers[customerID] = make(map[string]struct{})
		}

		// chỉ lưu tối đa 2 page -> đạt điều kiện trung thành
		if len(customers[customerID]) < 2 {
			customers[customerID][pageID] = struct{}{}
		}
	}

	// gom kết quả vào map đơn giản hơn
	result := make(map[string]int)
	for cid, pages := range customers {
		result[cid] = len(pages)
	}

	resultChan <- result
}
