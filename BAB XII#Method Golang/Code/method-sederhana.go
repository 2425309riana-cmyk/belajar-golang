package main
import "fmt"

type Kucing struct {
	Nama  string
	Warna string
	Umur  int
}

func (k Kucing) Perkenalan() {
	fmt.Printf("Halo, nama Cuking ini %s.\n", k.Nama)
	fmt.Printf("Warnanya %s dan berumur %d tahun.\n", k.Warna, k.Umur)
}

func main() {
	hewan := Kucing{
		Nama:  "Bare",
		Warna: "Biru",
		Umur:  7,
	}
	hewan.Perkenalan()
}