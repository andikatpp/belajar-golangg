
package main

import "fmt"

func main() {
	// 1. ARRAY
	fmt.Println("=== ARRAY ===")

	var angka [3]int

	angka[0] = 10
	angka[1] = 20
	angka[2] = 30

	fmt.Println("Isi array:", angka)
	fmt.Println("Elemen index 1:", angka[1])

	// Array dengan nilai langsung
	buah := [3]string{"Apel", "Jeruk", "Mangga"}
	fmt.Println("Daftar buah:", buah)

	// 2. SLICE
	fmt.Println("\n=== SLICE ===")

	nilai := []int{80, 85, 90}

	fmt.Println("Isi slice:", nilai)
	fmt.Println("Elemen pertama:", nilai[0])

	// Menambahkan data menggunakan append
	nilai = append(nilai, 95)
	fmt.Println("Setelah ditambah:", nilai)

	// Membuat slice dari array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]

	fmt.Println("Array:", arr)
	fmt.Println("Hasil slice:", slice)

	// 3. MAP
	fmt.Println("\n=== MAP ===")

	dataNilai := map[string]int{
		"Andi":  90,
		"Budi":  85,
		"Citra": 88,
	}

	fmt.Println("Nilai Andi:", dataNilai["Andi"])
	fmt.Println("Semua data:", dataNilai)

	// Menambahkan data
	dataNilai["Dina"] = 92
	fmt.Println("Setelah menambah data:", dataNilai)

	// Mengubah data
	dataNilai["Budi"] = 95
	fmt.Println("Setelah mengubah data:", dataNilai)

	// Menghapus data
	delete(dataNilai, "Citra")
	fmt.Println("Setelah menghapus data:", dataNilai)

	// Mengecek apakah key tersedia
	val, ok := dataNilai["Dina"]

	if ok {
		fmt.Println("Nilai Dina ditemukan:", val)
	} else {
		fmt.Println("Data Dina tidak ditemukan")
	}
}
	