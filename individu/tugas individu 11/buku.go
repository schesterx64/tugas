package main
import "fmt"
const NMAX int = 500
type buku struct {
	kode, judul, penerbit string
	tahun int
}
type tabBuku [NMAX]buku

func tambahBuku(T *tabBuku, N *int) {
	var b buku
	if *N < NMAX {
		fmt.Scan(&b.kode, &b.judul, &b.penerbit, &b.tahun)
		T[*N] = b
		*N++
	} else {
		fmt.Println("data penuh")
	}
}
func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].penerbit == X {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n", T[i].kode, T[i].judul, T[i].penerbit, T[i].tahun)
		}
	}
}
func main() {
	var T tabBuku
	var N int
	var cariPenerbit string

	for i := 0; i < 10; i++ {
		tambahBuku(&T, &N)
	}
	fmt.Scan(&cariPenerbit)
	cetak(T, N, cariPenerbit)
}