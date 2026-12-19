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