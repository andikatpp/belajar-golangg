
package main

import "fmt"

// Fungsi tanpa pointer
func ubahNilai(x int) {
	x = 100
}

// Fungsi menggunakan pointer
func ubahPointer(x *int) {
	*x = 100
}

func main() {
	// 1. POINTER DAN ALAMAT MEMORI
	fmt.Println("=== POINTER DAN ALAMAT MEMORI ===")

	angka := 10
	ptr := &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)

	// 2. MENGAKSES NILAI DARI POINTER
	fmt.Println("\n=== MENGAKSES NILAI POINTER ===")

	fmt.Println("Nilai melalui pointer:", *ptr)

	// 3. POINTER TANPA MENGUBAH NILAI ASLI
	fmt.Println("\n=== TANPA POINTER ===")

	a := 10
	ubahNilai(a)

	fmt.Println("Nilai a:", a)

	// 4. POINTER UNTUK MENGUBAH NILAI
	fmt.Println("\n=== DENGAN POINTER ===")

	b := 10
	ubahPointer(&b)

	fmt.Println("Nilai b:", b)

	// 5. POINTER MENGGUNAKAN NEW()
	fmt.Println("\n=== POINTER NEW ===")

	angkaBaru := new(int)
	*angkaBaru = 50

	fmt.Println("Nilai angka baru:", *angkaBaru)
	fmt.Println("Alamat angka baru:", angkaBaru)
}
