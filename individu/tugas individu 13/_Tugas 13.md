# <h1 align="center"> Tugas Individu: Tipe Bentukan dan Array</h>

```go
package main

import "fmt"

const NMAX int = 100

type Monster struct {
	nama string
	HP, attack, defense, speed int
}

type tabMonster [NMAX]Monster

func prosesMonster(M tabMonster, n int, x string) (string, string, Monster, bool) {
	idxMax := 0
	idxMin := 0
	ketemu := false
	var hasilCari Monster

	for i := 0; i < n; i++ {
		if M[i].HP > M[idxMax].HP {
			idxMax = i
		}
		if M[i].HP < M[idxMin].HP {
			idxMin = i
		}
		if !ketemu && M[i].nama == x {
			ketemu = true
			hasilCari = M[i]
		}
	}

	return M[idxMax].nama, M[idxMin].nama, hasilCari, ketemu
}

func main() {
	var data tabMonster
	var n int
	var x string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].HP, &data[i].attack, &data[i].defense, &data[i].speed)
	}

	fmt.Scan(&x)
	maxNama, minNama, hasilCari, ketemu := prosesMonster(data, n, x)

	fmt.Println(maxNama)
	fmt.Println(minNama)
	if ketemu {
		fmt.Println(hasilCari.nama, hasilCari.HP, hasilCari.attack, hasilCari.defense, hasilCari.speed)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}
```
![Output](./gim_output.png)