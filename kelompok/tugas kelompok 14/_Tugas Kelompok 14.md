# <h1 align="center"> Median</h>
```go
package main
import "fmt"
const NMAX int = 1000
type tabAngka [NMAX]int

func insertionSort(T *tabAngka, n int) {
	for i := 1; i < n; i++ {
		temp :=  T[i]

		j := i - 1
		for j >= 0 && T[j] > temp {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}
func hitungMedian(T *tabAngka, n int) float64 {
	insertionSort(T, n)

	tengah := n / 2
	if n % 2 == 1 {
		return float64(T[tengah])
	}
	return float64(T[tengah-1] + T[tengah]) / 2.0
}
func main () {
	var data tabAngka
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	fmt.Println(hitungMedian(&data, n))
}
```
## Output
![Output](./median_output.png)