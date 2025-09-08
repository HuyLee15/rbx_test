package main

import (
	"fmt"
)

// Đọc log file và build map[CustomerId]set[PageId]

func main() {

	logDay1 := "./data_log/06-09-2025.txt"
	logDay2 := "./data_log/07-09-2025.txt"

	customersDay1, err := readLogFile(logDay1)
	if err != nil {
		panic(err)
	}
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
