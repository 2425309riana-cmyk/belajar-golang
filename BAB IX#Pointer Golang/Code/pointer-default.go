package main
import "fmt"

func main(){
	angka := new(int)
	*angka = 77

	fmt.Println("Nilai:", *angka)
}