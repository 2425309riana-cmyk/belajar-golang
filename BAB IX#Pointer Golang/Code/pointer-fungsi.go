package main
import "fmt"

func ubah(x *int) {
    *x = 300
}

func main() {
    angka := 100
    ubah(&angka)

    fmt.Println("Nilai setelah diubah:", angka)
}