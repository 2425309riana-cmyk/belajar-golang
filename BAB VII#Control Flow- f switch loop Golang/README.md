# BAB VII – Control Flow (If, Switch, Loop) Golang

## Deskripsi
Pada bab ini, saya mempelajari tentang Control Flow dalam bahasa pemrograman Go (Golang). Control Flow digunakan untuk mengatur alur jalannya program, seperti mengambil keputusan berdasarkan kondisi dan melakukan perulangan.

## Materi yang Dipelajari

1. **If, Else If, Else**
   - Digunakan untuk membuat percabangan berdasarkan kondisi tertentu.
   - Program akan menjalankan kode sesuai kondisi yang terpenuhi.

2. **Switch Case**
   - Digunakan untuk memilih tindakan berdasarkan beberapa kemungkinan nilai.
   - Memiliki keyword `case` dan `default`.

3. **For Loop**
   - Digunakan untuk melakukan perulangan dalam program.
   - Dapat menggunakan perulangan standar dan nested loop.

4. **Infinite Loop**
   - Perulangan yang berjalan terus-menerus selama tidak dihentikan.
   - Dapat dihentikan menggunakan keyword `break`.

5. **Range**
   - Digunakan untuk melakukan iterasi pada array, slice, map, atau string.
   - Dapat mengambil index dan value dari data.

## Contoh Kode

### 1. If – Else If – Else
```go
nilai := 85

if nilai >= 90 {
    fmt.Println("Nilai A")
} else if nilai >= 80 {
    fmt.Println("Nilai B")
} else {
    fmt.Println("Nilai C atau di bawahnya")
}
```

### 2. Switch Case
```go
hari := "Senin"

switch hari {
case "Senin":
    fmt.Println("Awal minggu")
case "Sabtu", "Minggu":
    fmt.Println("Weekend!")
default:
    fmt.Println("Hari biasa")
}
```

### 3. For Loop
```go
for i := 1; i <= 5; i++ {
    fmt.Println(i)
}
```

### 4. Infinite Loop
```go
for {
    fmt.Println("Looping terus")
    break
}
```

### 5. Range
```go
angka := []int{1, 2, 3, 4}

for index, value := range angka {
    fmt.Println(index, value)
}
```

## Kesimpulan
Melalui pembelajaran ini, saya memahami penggunaan Control Flow dalam Golang, mulai dari percabangan menggunakan if-else, pemilihan kondisi menggunakan switch, hingga perulangan menggunakan for, infinite loop, dan range.

Materi ini membantu saya memahami cara mengatur alur program agar dapat berjalan sesuai kondisi dan kebutuhan.

## Sumber Pembelajaran
[SantriKoding – Belajar Golang Dasar #7: Control Flow (If, Switch, Loop)](https://santrikoding.com/belajar-golang-dasar-7-control-flow-if-switch-loop)