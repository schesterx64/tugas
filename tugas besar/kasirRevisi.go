package main
import "fmt"
const NMAX int = 100000
type Barang struct {
	nama string
	jumlah int
	harga float64
}
type Transaksi struct {
	totalBelanja, totalDiskon, totalBayar, uangBayar, kembalian float64
}
type tabBelanja [NMAX]Barang

func inputBarang(T *tabBelanja, i *int) {
	var konfirmasi string
	for *i < NMAX {
		fmt.Printf("\nBarang ke-%d\n", *i+1)
		fmt.Print("Nama barang: ")
		fmt.Scanln(&T[*i].nama)
		fmt.Print("Harga: ")
		fmt.Scanln(&T[*i].harga)
		fmt.Print("Jumlah: ")
		fmt.Scanln(&T[*i].jumlah)
		*i++

		fmt.Println("Apakah ada barang lain? (y/n)")
		fmt.Scanln(&konfirmasi)
		if konfirmasi != "Y" && konfirmasi != "y" {
			break
		}
	}
}
func hitungSubtotal(T tabBelanja, idx int) float64 {
	return T[idx].harga * float64(T[idx].jumlah)
}
func hitungTotalBelanja(T tabBelanja, n int) float64 {
	var total float64
	for i := 0; i < n; i++ {
		total += hitungSubtotal(T, i)
	}
	return total
}
func hitungDiskon(totalBelanja float64) float64 {

} 
func inputUangBayar(T *Transaksi) {
	for {
		fmt.Printf("\nTotal yang harus dibayarkan: Rp. %.2f\n", T.totalBayar)
		fmt.Print("Uang bayar")
		fmt.Scanln(&T.uangBayar)

		if T.uangBayar >= T.totalBayar {
			T.kembalian = T.uangBayar - T.totalBayar
			return 
		}
		fmt.Println("Uang kurang")
	}
}
func cetakStruk(T tabBelanja, n int, t Transaksi) {
	fmt.Println("========= STRUK PEMBAYARAN =========")
	for i := 0; i < n; i++ {
		subtotal := hitungSubtotal(T, i)
		fmt.Printf(" %d. %s (Rp. %.2f x %d) = Rp. %.2f\n", i+1, T[i].nama, T[i].harga, T[i].jumlah, subtotal)
	}
	fmt.Println("------------------------------------")
	fmt.Printf("Total Belanja : Rp. %.2f\n", t.totalBelanja)
	fmt.Printf("Total Diskon  : Rp. %.2f\n", t.totalDiskon)
	fmt.Printf("Total Bayar   : Rp. %.2f\n", t.totalBayar)
	fmt.Printf("Uang Bayar    : Rp. %.2f\n", t.uangBayar)
	fmt.Printf("Kembalian     : Rp. %.2f\n", t.kembalian)
	fmt.Println("=====================================")
}
func main() {
	var transaksiLain string
	for {
		var dataBelanja tabBelanja
		var dataTransaksi Transaksi
		var n int

		inputBarang(&dataBelanja, &n)

		dataTransaksi.totalBelanja = hitungTotalBelanja(dataBelanja, n)
		dataTransaksi.totalDiskon = hitungDiskon(dataTransaksi.totalBelanja)
		dataTransaksi.totalBayar = dataTransaksi.totalBelanja - dataTransaksi.totalDiskon
		inputUangBayar(&dataTransaksi)

		cetakStruk(dataBelanja, n, dataTransaksi)

		fmt.Print("Apakah ada transaksi lagi? (y/n)")
		fmt.Scanln(&transaksiLain)
		if transaksiLain != "Y" && transaksiLain != "y" {
			break
		}
	}
	fmt.Println("Program selesai")
}