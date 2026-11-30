# <h1 align="center"> Tugas Individu: Tipe Bentukan dan Array</h>
## 1. Soal Titik Tengah
```go
package main
import "fmt"
type titik struct {
	x, y float64
}

func tengah(P1, P2 titik) titik {
	var hasil titik
	hasil.x = (P1.x + P2.x) / 2
	hasil.y = (P1.y + P2.y) / 2
	return hasil
}
func main() {
	var A, B, t titik

	fmt.Scan(&A.x, &A.y, &B.x, &B.y)
	t = tengah(A, B)

	fmt.Println(t.x, t.y)
}
```
#### Output
![Output](./titikTengah_output.png)

## 2. Soal Lingkaran
```go
package main
import "fmt"
type circle struct {
	radius float64
	color string
	property geoCircle
}
type geoCircle struct {
	area, circumference float64
}

func isiData(lingkaran *circle) {
	fmt.Scan(&lingkaran.radius, &lingkaran.color)
}
func hitung(lingkaran *circle) {
	const pi = 3.14
	lingkaran.property.area = pi * lingkaran.radius * lingkaran.radius
	lingkaran.property.circumference = 2 * pi * lingkaran.radius
}
func main() {
	var L circle

	isiData(&L)
	hitung(&L)

	fmt.Println(L.property.area, L.property.circumference)
}
```
#### Output
![Output](./lingkaran_output.png)

## 3. Soal Larik Zigzag
```go

```
#### Output
![Output](./)

## 4. Soal Nilai Ujian
```go
package main
import "fmt"
const NMAX int = 100
type tabNilai [NMAX]int

func inputData(t *tabNilai, n *int) {
	var nilai int
	fmt.Scan(&nilai)
	for nilai >= 0 && *n < NMAX {
		t[*n] = nilai
		*n++
		fmt.Scan(&nilai)
	}
}
func tertinggi(t tabNilai, n int) int {
	max := t[0]
	for i := 1; i < n; i++ {
		if t[i] > max {
			max = t[i]
		}
	}
	return max
}
func main() {
	var kelasA, kelasB tabNilai
	var nA, nB int

	inputData(&kelasA, &nA)
	inputData(&kelasB, &nB)

	fmt.Println(tertinggi(kelasA, nA))
	fmt.Println(tertinggi(kelasB, nB))
}
```
#### Output
![Output](./nilaiUjian_output.png)

## 5. Soal Buku
```go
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
```
#### Output
![Output](./buku_output.png)