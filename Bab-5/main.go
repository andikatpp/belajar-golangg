
package main

import "fmt"

func main() {
	// Konstanta tanpa tipe
	const nama = "Andika"
	const umur = 17

	// Konstanta dengan tipe data
	const sekolah string = "SMK Negeri 2 Subang"
	const nilai float64 = 90.5

	// Kumpulan konstanta
	const (
		senin  = 1
		selasa = 2
		rabu   = 3
	)

	// Konstanta menggunakan iota
	const (
		pertama = iota
		kedua
		ketiga
	)

	// Menampilkan hasil
	fmt.Println("=== DATA DIRI ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Sekolah:", sekolah)
	fmt.Println("Nilai:", nilai)

	fmt.Println("\n=== KUMPULAN KONSTANTA ===")
	fmt.Println("Senin:", senin)
	fmt.Println("Selasa:", selasa)
	fmt.Println("Rabu:", rabu)

	fmt.Println("\n=== KONSTANTA IOTA ===")
	fmt.Println("Pertama:", pertama)
	fmt.Println("Kedua:", kedua)
	fmt.Println("Ketiga:", ketiga)
}
