package main
import "fmt"
const NMAX int = 1000
type tabAngka [NMAX]int
type pasangan struct {
	titik1, titik2, jarak int
}

func insertionSort(T *tabAngka, n int) {
	for i := 1; i < n; i++ {
		temp := T[i]

		j := i - 1
		for j >= 0 && T[j] > temp {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}
func cariPasanganTerdekat(T *tabAngka, n int, hasil *pasangan) {
	insertionSort(T, n)

	hasil.titik1 = T[0]
	hasil.titik2 = T[1]
	hasil.jarak = T[1] - T[0]

	for i := 1; i < n - 1; i++ {
		jarak := T[i+1] - T[i]
		if jarak < hasil.jarak {
			hasil.titik1 = T[i]
			hasil.titik2 = T[i+1]
			hasil.jarak = jarak
		}
	}
}
func main() {
	var data tabAngka
	var n int
	var hasil pasangan

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}
	
	cariPasanganTerdekat(&data, n, &hasil)
	fmt.Println(hasil.titik1, hasil.titik2, hasil.jarak)
}