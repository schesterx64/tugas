# <h1 align="center"> Tugas Individu: Pengurutan (Sorting)</h>

## 1. Soal Modus
```go
package main
import "fmt"
const NMAX int = 1000
type tabAngka [NMAX]int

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
func cariModus(T *tabAngka, n int) int {
	insertionSort(T, n)
	
	modus := T[0]
	idxMax := 0
	idx := 0
	nilai := T[0]

	for i := 1; i < n; i++ {
		if T[i] == nilai {
			idx++
		} else {
			if idx > idxMax {
				idxMax = idx
				modus = nilai
			}
			nilai = T[i]
			idx = 1
		}
	}
	if idx > idxMax {
		modus = nilai
	}
	
	return modus
}
func main() {
	var data tabAngka
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	fmt.Println(cariModus(&data, n))
}
```
#### Output
![Output](./modus_output.png)

## 2. Soal Pasangan Terdekat
```go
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
```
#### Output
![Output](./pasanganTerdekat_output.png)

## 3. Soal Peringkat Nilai Akhir
```go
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

```
#### Output
![Output](./peringkatNilaiAkhir_output.png)