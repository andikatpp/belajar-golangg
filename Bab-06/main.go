
package main

import "fmt"

func main() {
	// OPERATOR ARITMATIKA
	a := 10
	b := 3

	fmt.Println("=== OPERATOR ARITMATIKA ===")
	fmt.Println("Penjumlahan:", a+b)
	fmt.Println("Pengurangan:", a-b)
	fmt.Println("Perkalian:", a*b)
	fmt.Println("Pembagian:", a/b)
	fmt.Println("Modulus:", a%b)

	// OPERATOR PERBANDINGAN
	x := 5
	y := 7

	fmt.Println("\n=== OPERATOR PERBANDINGAN ===")
	fmt.Println("Sama dengan:", x == y)
	fmt.Println("Tidak sama dengan:", x != y)
	fmt.Println("Lebih besar:", x > y)
	fmt.Println("Lebih kecil:", x < y)
	fmt.Println("Lebih besar atau sama:", x >= y)
	fmt.Println("Lebih kecil atau sama:", x <= y)

	// OPERATOR LOGIKA
	benar := true
	salah := false

	fmt.Println("\n=== OPERATOR LOGIKA ===")
	fmt.Println("AND:", benar && salah)
	fmt.Println("OR:", benar || salah)
	fmt.Println("NOT:", !benar)
}
