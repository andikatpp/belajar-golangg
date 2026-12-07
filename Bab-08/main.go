
package main

import "fmt"

// 1. Fungsi tanpa parameter
func sapa() {
	fmt.Println("Halo, selamat belajar Golang!")
}

// 2. Fungsi dengan parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// 3. Fungsi dengan return value
func tambah(a, b int) int {
	return a + b
}

// 4. Fungsi dengan multiple return value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 5. Fungsi dengan return bernama
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	fmt.Println("=== FUNGSI TANPA PARAMETER ===")
	sapa()

	fmt.Println("\n=== FUNGSI DENGAN PARAMETER ===")
	halo("Andika")

	fmt.Println("\n=== FUNGSI DENGAN RETURN VALUE ===")
	hasil := tambah(10, 5)
	fmt.Println("Hasil penjumlahan:", hasil)

	fmt.Println("\n=== MULTIPLE RETURN VALUE ===")
	jumlah, perkalian := hitung(4, 3)
	fmt.Println("Hasil penjumlahan:", jumlah)
	fmt.Println("Hasil perkalian:", perkalian)

	fmt.Println("\n=== RETURN BERNAMA ===")
	hasilBagi := bagi(20, 4)
	fmt.Println("Hasil pembagian:", hasilBagi)

	fmt.Println("\n=== FUNCTION AS VALUE ===")
	f := func(nama string) {
		fmt.Println("Selamat datang,", nama)
	}

	f("Golang")
}
