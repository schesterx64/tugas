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