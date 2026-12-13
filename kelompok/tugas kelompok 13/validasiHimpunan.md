# <h1 align="center"> Validasi Himpunan </h1>
```go
package main
import "fmt"
const NMAX int = 100
type tabInt [NMAX]int

func validHimpunan(T tabInt, n int) bool {
	valid := true

	for i := 0; i < n && valid; i++ {
		j := 0
		for j <= i - 1 && T[j] != T[i] {
			j++
		}
		if j <= i - 1 {
			valid = false
		}
	}
	return valid
}
func main() {
	T1 := tabInt{11, 28, 33, 64}
	n1 := 4
	fmt.Println("T1 valid:", validHimpunan(T1, n1))

	T2 := tabInt{11, 28, 33, 28}
	n2 := 4
	fmt.Println("T2 valid:", validHimpunan(T2, n2))
}
```
### Output
![Output](./validasiHimpunan_output.png)