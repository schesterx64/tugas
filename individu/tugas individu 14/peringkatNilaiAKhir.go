package main
import "fmt"
const NMAX int = 1000
type mahasiswa struct {
	nama string
	uts, uas, tugas int
	nilaiAkhir float64
}
type tabMahasiswa [NMAX]mahasiswa

func hitungNilaiAkhir(uts, uas, tugas int) float64 {
	return 0.3 * float64(uts) + 0.4 * float64(uas) + 0.3 * float64(tugas)
}
func insertionSort(T *tabMahasiswa, n int) {
	for i := 1; i < n; i++ {
		temp := T[i]

		j := i - 1
		for j >= 0 && (T[j].nilaiAkhir < temp.nilaiAkhir || (T[j].nilaiAkhir == temp.nilaiAkhir && T[j].nama > temp.nama)) {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}
func main() {
	var data tabMahasiswa
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].uts, &data[i].uas, &data[i].tugas)
		data[i].nilaiAkhir = hitungNilaiAkhir(data[i].uts, data[i].uas, data[i].tugas)
	}
	
	insertionSort(&data, n)

	for i := 0; i < n; i++ {
		fmt.Printf("%s %.1f\n", data[i].nama, data[i].nilaiAkhir)
	}
}
