package main

import "fmt"

type Belanja struct {
	namaBarang string
	harga      float64
	jumlahBeli int
}

func inputBarang(T Belanja, n int) (string, float64, int) {
	fmt.Println("Masukkan nama barang:")
	fmt.Scanln(&T.namaBarang)

	fmt.Println("Harga barang:")
	fmt.Scanln(&T.harga)

	fmt.Println("Masukkan jumlah:")
	fmt.Scanln(&T.jumlahBeli)

	return T.namaBarang, T.harga, T.jumlahBeli
}
func inputBayar(totalBayar float64) float64 {
	var uangBayar float64
	for {
		fmt.Printf("\nTotal yang harus dibayarkan: %.2f\n", totalBayar)
		fmt.Println("Masukkan uang bayar:")
		fmt.Scanln(&uangBayar)

		if uangBayar >= totalBayar {
			return uangBayar
		}
	}
}
