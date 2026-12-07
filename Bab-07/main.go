
package main

import "fmt"

func main() {
	// 1. IF, ELSE IF, ELSE
	fmt.Println("=== IF ELSE ===")

	nilai := 85

	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// 2. SWITCH
	fmt.Println("\n=== SWITCH ===")

	hari := "Senin"

	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. FOR STANDAR
	fmt.Println("\n=== FOR STANDAR ===")

	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// 4. FOR TANPA KONDISI
	fmt.Println("\n=== FOR TANPA KONDISI ===")

	for {
		fmt.Println("Terus jalan...")
		break
	}

	// 5. FOR DENGAN RANGE
	fmt.Println("\n=== FOR RANGE ===")

	angka := []int{1, 2, 3, 4}

	for index, value := range angka {
		fmt.Println("Index:", index, "Nilai:", value)
	}

	// 6. RANGE HANYA NILAI
	fmt.Println("\n=== RANGE VALUE ===")

	for _, value := range angka {
		fmt.Println(value)
	}
}
