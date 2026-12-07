
package main

import "fmt"

// Variabel di luar fungsi
var versi = "1.0.0"

func main() {
    // 1. Menggunakan var
    var nama string = "Andika TP"
    var umur int = 18

    // 2. Type Inference
    var sekolah = "SMK Negeri 2 Subang"

    // 3. Short Declaration
    jurusan := "Rekayasa Perangkat Lunak"

    // 4. Multiple Declaration
    var a, b, c int = 1, 2, 3

    // 5. Mengubah nilai variabel
    var nilai int = 80
    nilai = 95

    // 6. Menampilkan hasil
    fmt.Println("=== BELAJAR VARIABEL ===")
    fmt.Println("Nama    :", nama)
    fmt.Println("Umur    :", umur)
    fmt.Println("Sekolah :", sekolah)
    fmt.Println("Jurusan :", jurusan)
    fmt.Println("Angka   :", a, b, c)
    fmt.Println("Nilai   :", nilai)
    fmt.Println("Versi   :", versi)
}
