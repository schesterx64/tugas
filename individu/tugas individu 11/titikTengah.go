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