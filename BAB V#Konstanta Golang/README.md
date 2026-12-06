# BAB V – Konstanta Golang

## Deskripsi
Pada bab ini, saya mempelajari tentang konstanta dalam bahasa pemrograman Go (Golang). Konstanta merupakan nilai tetap yang tidak dapat diubah setelah dideklarasikan.

## Materi yang Dipelajari

1. **Pengertian Konstanta**
   - Konstanta digunakan untuk menyimpan nilai yang bersifat tetap.
   - Menggunakan keyword `const`.

2. **Deklarasi Konstanta**
   - Membuat konstanta menggunakan `const`.
   - Nilai konstanta tidak dapat diubah.
   - Tidak menggunakan short declaration (`:=`).

3. **Konstanta Bertipe dan Tanpa Tipe**
   - Typed Constant: konstanta yang memiliki tipe data tertentu.
   - Untyped Constant: konstanta yang tidak ditentukan tipe datanya secara langsung.

4. **Grup Konstanta**
   - Mendeklarasikan beberapa konstanta sekaligus menggunakan blok `const`.

5. **Keyword iota**
   - Digunakan untuk menghasilkan nilai konstanta secara berurutan.
   - Nilai dimulai dari 0 dan bertambah secara otomatis.

## Contoh Kode

### 1. Deklarasi Konstanta
```go
const nama = "Golang"
const umur int = 17
```

### 2. Konstanta Bertipe dan Tanpa Tipe
```go
const angka = 100
const nilai int = 90
```

### 3. Grup Konstanta
```go
const (
    Senin = 1
    Selasa = 2
    Rabu = 3
)
```

### 4. Keyword iota
```go
const (
    A = iota
    B
    C
)
```

Hasil nilai:
- A = 0
- B = 1
- C = 2

## Kesimpulan
Melalui pembelajaran ini, saya memahami penggunaan konstanta dalam Golang, mulai dari deklarasi, konstanta bertipe dan tanpa tipe, grup konstanta, hingga penggunaan keyword `iota` untuk menghasilkan nilai secara berurutan.

## Sumber Pembelajaran
[SantriKoding – Belajar Golang Dasar #5: Konstanta](https://santrikoding.com/belajar-golang-dasar-5-konstanta)