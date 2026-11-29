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