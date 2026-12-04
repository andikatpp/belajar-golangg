
package main

import "fmt"

func main() {
    // 1. Tipe Data Integer
    var umur int = 18

    // 2. Tipe Data Float
    var tinggi float64 = 170.5

    // 3. Tipe Data String
    var nama string = "Andika TP"

    // 4. Tipe Data Boolean
    var aktif bool = true

    // 5. Deklarasi tanpa tipe data
    sekolah := "SMK Negeri 2 Subang"
    jurusan := "Rekayasa Perangkat Lunak"

    // 6. Zero Value
    var angka int

    // 7. Konversi Tipe Data
    var nilai float64 = float64(umur)

    // Menampilkan Output
    fmt.Println("=== BIODATA DIRI ===")
    fmt.Println("Nama     :", nama)
    fmt.Println("Umur     :", umur)
    fmt.Println("Tinggi   :", tinggi)
    fmt.Println("Aktif    :", aktif)
    fmt.Println("Sekolah  :", sekolah)
    fmt.Println("Jurusan  :", jurusan)
    fmt.Println("Zero Value:", angka)
    fmt.Println("Konversi  :", nilai)
}
