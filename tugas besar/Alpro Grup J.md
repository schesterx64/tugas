<h1 align="center"> Tugas Besar - 	Sistem Kasir Minimarket Sederhana</h1>
<h4 align="center"> Grup J</h4>

### Anggota Kelompok
1. Zeda Briyan Dinillah - 109092600014
2. Nabil Aqbar Kurniawijaya Putra - 109092600021
3. Alfaro Steve Christian Hadiwiyata - 109092600022

### Deskripsi Program
Program ini adalah suatu sistem aplikasi kasir atau pencatatan transaksi penjualan (_Point of Sales_) sederhana. 

### Tujuan
Tujuan sistem ini adalah untuk mengotomatisasi proses perhitungan transaksi penjualan kasir, mulai dari pendataan, perhitungan nominal belanja, validasi pembayaran, hingga pencetakan struk dan pencarian riwayat berdasarkan ID secara akurat.

### Flowchart
![Flowchart](./alpro%20grup%20j%20revisi.drawio.svg)

### _Source Code_
```go
package main
import "fmt"
const NMAX int = 100
type Barang struct {
	nama string
	jumlah int
	harga float64
}
type Transaksi struct {
	totalBelanja, totalDiskon, persenDiskon, totalBayar, uangBayar, kembalian, minBelanja float64
}
type tabBelanja [NMAX]Barang
type riwayatTransaksi struct {
	id int
	daftarBarang tabBelanja
	jumlahBarang int
	dataTransaksi Transaksi
}
type tabRiwayat [NMAX]riwayatTransaksi
type daftarRiwayat struct {
	data tabRiwayat
	jumlahTransaksi int
}

func diskon(T *Transaksi) {
	fmt.Print("Minimal belanja untuk mendapat diskon: Rp. ")
	fmt.Scanln(&T.minBelanja)
	fmt.Print("Persentase diskon: ")
	fmt.Scanln(&T.persenDiskon)
	T.persenDiskon = T.persenDiskon / 100.0
}

func inputBarang(T *tabBelanja, i *int) {
	var konfirmasi string
	for *i < NMAX {
		fmt.Println("------------------------------------")
		fmt.Printf("Barang ke-%d\n", *i+1)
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
func hitungTotalBelanja(T tabBelanja, n int, t *Transaksi) {
	t.totalBelanja = 0
	for i := 0; i < n; i++ {
		t.totalBelanja += hitungSubtotal(T, i)
	}
}
func hitungDiskon(T *Transaksi) {
	if T.totalBelanja >= T.minBelanja {
		T.totalDiskon = T.totalBelanja * T.persenDiskon
	} else {
		T.totalDiskon = 0
	}
	T.totalBayar = T.totalBelanja - T.totalDiskon
} 
func inputUangBayar(T *Transaksi) {
	for {
		fmt.Printf("\nTotal yang harus dibayarkan: Rp. %.2f\n", T.totalBayar)
		fmt.Print("Uang bayar: ")
		fmt.Scanln(&T.uangBayar)

		if T.uangBayar >= T.totalBayar {
			T.kembalian = T.uangBayar - T.totalBayar
			return 
		}
		fmt.Println("Uang kurang")
	}
}
func cetakStruk(R riwayatTransaksi) {
	fmt.Println("\n========= STRUK PEMBAYARAN =========")
	fmt.Printf("ID Transaksi  : %d\n", R.id)
	for i := 0; i < R.jumlahBarang; i++ {
		subtotal := hitungSubtotal(R.daftarBarang, i)
		fmt.Printf(" %d. %s (Rp. %.2f x %d) = Rp. %.2f\n", i+1, R.daftarBarang[i].nama, R.daftarBarang[i].harga, R.daftarBarang[i].jumlah, subtotal)
	}
	fmt.Println("------------------------------------")
	fmt.Printf("Total Belanja : Rp. %.2f\n", R.dataTransaksi.totalBelanja)
	fmt.Printf("Total Diskon  : Rp. %.2f\n", R.dataTransaksi.totalDiskon)
	fmt.Printf("Total Bayar   : Rp. %.2f\n", R.dataTransaksi.totalBayar)
	fmt.Printf("Uang Bayar    : Rp. %.2f\n", R.dataTransaksi.uangBayar)
	fmt.Printf("Kembalian     : Rp. %.2f\n", R.dataTransaksi.kembalian)
	fmt.Println("=====================================")
}
func cariTransaksi(R daftarRiwayat, T riwayatTransaksi) int {
	for i := 0; i < R.jumlahTransaksi; i++ {
		if R.data[i].id == T.id {
			return i
		}
	}
	return -1
}
func main() {
	var transaksiLain string
	var dataTransaksi Transaksi
	var riwayat daftarRiwayat
	var cariID string

	diskon(&dataTransaksi)
	for {
		var dataBelanja tabBelanja
		var n int
		idBaru := riwayat.jumlahTransaksi + 1

		fmt.Printf("\n--- Transaksi Baru (ID: %d) ---\n", idBaru)
		inputBarang(&dataBelanja, &n)
		hitungTotalBelanja(dataBelanja, n, &dataTransaksi)
		hitungDiskon(&dataTransaksi)
		inputUangBayar(&dataTransaksi)

		transaksiBaru := riwayatTransaksi {
			id: idBaru,
			daftarBarang: dataBelanja,
			jumlahBarang: n,
			dataTransaksi: dataTransaksi,
		}
		riwayat.data[riwayat.jumlahTransaksi] = transaksiBaru
		riwayat.jumlahTransaksi++

		cetakStruk(transaksiBaru)

		fmt.Print("Apakah ada transaksi lagi? (y/n): ")
		fmt.Scanln(&transaksiLain)
		if transaksiLain != "Y" && transaksiLain != "y" {
			break
		}
	}
	for {
		fmt.Print("Cari transaksi? (y/n): ")
		fmt.Scanln(&cariID)
		if cariID != "Y" && cariID != "y" {
			break
		}

		var ID riwayatTransaksi
		fmt.Print("ID transaksi yang dicari: ")
		fmt.Scanln(&ID.id)

		idx := cariTransaksi(riwayat, ID)
		if idx != -1 {
			cetakStruk(riwayat.data[idx])
		} else {
			fmt.Println("ID transaksi tidak ditemukan")
		}
	}
	fmt.Println("Program selesai")
}
```