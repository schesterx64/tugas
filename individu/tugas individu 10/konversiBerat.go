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