# BAB X – Array, Slice dan Map Golang

## Deskripsi
Pada bab ini, saya mempelajari tentang Array, Slice, dan Map dalam bahasa pemrograman Go (Golang). Ketiganya digunakan untuk menyimpan dan mengelola kumpulan data, tetapi memiliki karakteristik dan cara penggunaan yang berbeda.

## Materi yang Dipelajari

1. **Array**
   - Digunakan untuk menyimpan beberapa data dengan tipe yang sama.
   - Memiliki ukuran tetap saat dideklarasikan.
   - Setiap elemen diakses menggunakan index yang dimulai dari 0.

2. **Slice**
   - Merupakan bagian dari array yang lebih fleksibel.
   - Ukurannya dapat bertambah atau berkurang.
   - Dapat dibuat menggunakan fungsi `make()` atau langsung dengan deklarasi.

3. **Map**
   - Digunakan untuk menyimpan data dalam bentuk pasangan key dan value.
   - Setiap value dapat diakses menggunakan key.
   - Key harus bersifat unik.

## Contoh Kode

### 1. Deklarasi Array
```go
var angka [3]int

angka[0] = 100
angka[1] = 200
angka[2] = 300

fmt.Println("Isi array:", angka)
```

### 2. Deklarasi Slice
```go
angka := []int{10, 20, 30}

angka = append(angka, 40)

fmt.Println("Isi slice:", angka)
```

### 3. Deklarasi Map
```go
mahasiswa := map[string]int{
    "Andi": 90,
    "Budi": 85,
}

fmt.Println("Nilai Andi:", mahasiswa["Andi"])
```

## Perbedaan Array, Slice dan Map

| Array | Slice | Map |
|---|---|---|
| Ukuran tetap | Ukuran fleksibel | Berdasarkan pasangan key-value |
| Menggunakan index | Menggunakan index | Menggunakan key |
| Tipe data elemen sama | Tipe data elemen sama | Value memiliki tipe yang ditentukan |

## Kesimpulan
Melalui pembelajaran ini, saya memahami cara menggunakan Array, Slice, dan Map dalam Golang untuk menyimpan serta mengelola kumpulan data. Saya juga memahami perbedaan karakteristik dan penggunaan masing-masing struktur data.

## Sumber Pembelajaran
[SantriKoding – Belajar Golang Dasar #10: Array, Slice dan Map](https://santrikoding.com/belajar-golang-dasar-10-array-slice-dan-map)