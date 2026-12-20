package main
import "fmt"
const NMAX int = 10000
type Belanja struct {
	namaBarang string
	harga      float64
	jumlahBeli int
	totalBayar float64
	totalDiskon float64
	kembalian float64
}
type tabBelanja [NMAX]int

/*func inputBarang(T Belanja, n int) (string, float64, int) {
	fmt.Println("Masukkan nama barang:")
	fmt.Scanln(&T.namaBarang)

	fmt.Println("Harga:")
	fmt.Scanln(&T.harga)

	fmt.Println("Jumlah:")
	fmt.Scanln(&T.jumlahBeli)

	return T.namaBarang, T.harga, T.jumlahBeli
} */
func inputBayar(T tabBelanja) float64 {
	var uangBayar float64
	for {
		fmt.Printf("\nTotal yang harus dibayarkan: %.2f\n", T.total)
		fmt.Println("Masukkan uang bayar:")
		fmt.Scanln(&uangBayar)

		if uangBayar >= totalBayar {
			return uangBayar
		}
		fmt.Println("Uang kurang.")
	}
}
func hitungSubtotal(T Belanja) float64 {
	return T.harga * float64(T.jumlahBeli)
}
/*func hitungDiskon(T Belanja) float64 {

}*/
func cetakStruk(T Belanja, n int) {
	fmt.Println("========= STRUK PEMBAYARAN =========")
	fmt.Println("Daftar barang:")
	for i := 0; i < n; i++ {
		fmt.Printf("%d %s %.2f\n", i+1, T[i].namaBarang)
	}
	fmt.Printf("Total Belanja : Rp.%.2f\n", T.totalBayar)
}