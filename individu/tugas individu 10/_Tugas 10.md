# <h1 align="center"> Tugas Individu: Procedure</h>
## 1. Soal Paket Donat
```go
package main
import "fmt"

func kemasDonat(total int, p12, p6, p1 *int) {
	var sisa int
	*p12 = total / 12
	sisa = total % 12
	*p6 = sisa / 6
	*p1 = sisa % 6
}
func main() {
	var total, p12, p6, p1 int

	fmt.Scan(&total)
	kemasDonat(total, &p12, &p6, &p1)

	fmt.Println(p12, "paket isi 12")
	fmt.Println(p6, "paket isi 6")
	fmt.Println(p1, "satuan")
}
```
#### Output
![Output](./paketDonat_output.png)

## 2. Soal Konversi Berat
```go
package main
import "fmt"

func konversiBerat(kg float64, g, ons, pon *float64) {
	*g = kg * 1000
	*ons = *g / 100
	*pon = *g / 500
}
func main() {
	var kg, g, ons, pon float64

	fmt.Scan(&kg)
	konversiBerat(kg, &g, &ons, &pon)

	fmt.Printf("%.0f g, %.0f ons, %.0f pon", g, ons, pon)
}
```
#### Output
![Output](./konversiBerat_output.png)

## 3. Soal Terurut Menurun
```go
package main
import "fmt"

func mengurutkanMenurun(a, b *int) {
	if *a < *b {
		*a, *b = *b, *a
	}
}
func main() {
	var a, b int

	fmt.Scan(&a, &b)
	for a != b {
		mengurutkanMenurun(&a, &b)
		fmt.Println(a, b)
		fmt.Scan(&a, &b)
	}
}
```
#### Output
![Output](./terurutMenurun_output.png)

## 4. Soal Tracing
```
procedure procX(...)
algoritma
    p <- p * 2
    q <- p + q
endprogram

program tracing3
kamus
    m : integer
algoritma
    m <- 5
    procX(m, m)
    output(m)
endprogram
```

Apa yang ditampilkan pada baris ke-13, apabila titik-titik di pada parameter formal di baris ke-1 diisi dengan;
a. in p, q : integer
b. in p : integer, in/out q : integer
c. in/out p : integer, in q : integer
d. in/out p, q : integer

Jawab:
a. 5 
b. 15 
c. 10 
d. 20 