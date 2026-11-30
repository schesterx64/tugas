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