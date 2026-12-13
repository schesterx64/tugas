# <h1 align="center"> Gim </h1>
```go
package main
import "fmt"
const NMAX int = 100
type Pembalap struct {
	nama string
	waktuLap float64
	topSpeed, pitStop, poin int
}
type tabPembalap [NMAX]Pembalap

func cariNilaiEkstrim(T tabPembalap, n int) (string, string, Pembalap) {
	idxMaxSpeed := 0
	idxMinSpeed := 0
	idxMinLap := 0

	for i := 0; i < n; i++ {
		if T[i].topSpeed > T[idxMaxSpeed].topSpeed {
			idxMaxSpeed = i
		}
		if T[i].topSpeed < T[idxMinSpeed].topSpeed {
			idxMinSpeed = i
		}
		if T[i].waktuLap < T[idxMinLap].waktuLap {
			idxMinLap = i
		}
	}
	return T[idxMaxSpeed].nama, T[idxMinSpeed].nama, T[idxMinLap]
}
func main() {
	var data tabPembalap
	var n int

	fmt.Scan(&n)
	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].waktuLap, &data[i].topSpeed, &data[i].pitStop, &data[i].poin)
	}

	maxSpeedNama, minSpeedNama, tercepat := cariNilaiEkstrim(data, n)

	fmt.Println(maxSpeedNama)
	fmt.Println(minSpeedNama)
	fmt.Printf("%s %.2f %d %d %d\n", tercepat.nama, tercepat.waktuLap, tercepat.topSpeed, tercepat.pitStop, tercepat.poin)
}
```
### Output
![Output](./gim_output.png)