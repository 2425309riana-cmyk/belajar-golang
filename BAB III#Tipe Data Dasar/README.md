# BAB 3 – Tipe Data Dasar Golang

## Deskripsi
Pada bab ini, saya mempelajari tipe data dasar dalam bahasa pemrograman Go (Golang), mulai dari deklarasi variabel, tipe data Boolean, Zero Value, hingga konversi tipe data.

## Materi Pembelajaran

### 1. Deklarasi Variabel Tanpa Tipe Data
Deklarasi variabel tanpa tipe data dilakukan menggunakan tanda `:=`. Go akan menentukan tipe data secara otomatis berdasarkan nilai yang diberikan.

Contoh:
```go
nama := "Riana"
umur := 17
aktif := true
```

### 2. Tipe Data Boolean
Boolean merupakan tipe data yang hanya memiliki dua nilai, yaitu `true` dan `false`.

Contoh:
```go
var apakahMotorItuBagus bool = true
fmt.Println(apakahMotorItuBagus)
```

### 3. Zero Value
Zero Value merupakan nilai default yang diberikan secara otomatis oleh Go ketika sebuah variabel dideklarasikan tanpa nilai awal.

Contoh:
```go
var nama string
var umur int
var tinggi float64
var aktif bool
```

Nilai default:
- String: kosong (`""`)
- Integer: `0`
- Float: `0`
- Boolean: `false`

### 4. Konversi Tipe Data
Konversi tipe data merupakan proses mengubah suatu nilai dari satu tipe data ke tipe data lainnya.

Contoh:
```go
var x int = 10
var y float64 = float64(x)

fmt.Println(x)
fmt.Println(y)
```

Pada contoh tersebut, nilai variabel `x` dikonversi dari tipe `int` menjadi `float64`.

## Kesimpulan
Melalui pembelajaran BAB 3, saya memahami cara menggunakan variabel, mengenal tipe data Boolean, memahami Zero Value, serta melakukan konversi tipe data dalam bahasa pemrograman Golang.

## Tujuan Pembelajaran
Memahami dasar penggunaan tipe data dalam Golang sebagai bekal untuk mempelajari materi pemrograman selanjutnya.