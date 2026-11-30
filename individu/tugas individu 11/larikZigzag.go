package main

import "fmt"

const NMax int = 128

type tabInt [NMax]int

func isiArray(T *tabInt, n *int) {
	fmt.Scan(n)
	for i := 0; i < *n && i < NMax; i++ {
		fmt.Scan(&T[i])
	}
}

func reverseArray(T *tabInt, n int) {
	for i := 0; i < n/2; i++ {
		T[i], T[n-1-i] = T[n-1-i], T[i]
	}
}

func isZigzag(T tabInt, n int) bool {
	if n <= 1 {
		return true
	}
	if n == 2 {
		return T[0] != T[1]
	}

	zigzag := true
	i := 1
	for i < n-1 && zigzag {
		puncak := T[i] > T[i-1] && T[i] > T[i+1]
		lembah := T[i] < T[i-1] && T[i] < T[i+1]
		if !puncak && !lembah {
			zigzag = false
		}
		i++
	}
	return zigzag
}

func main() {
	var A tabInt
	var n int

	isiArray(&A, &n)

	if isZigzag(A, n) {
		fmt.Println("Array awal berpola zigzag")
	} else {
		fmt.Println("Array awal bukan pola zigzag")
	}

	reverseArray(&A, n)

	fmt.Print("Isi array setelah dibalik: ")
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()

	if isZigzag(A, n) {
		fmt.Println("Array setelah dibalik berpola zigzag")
	} else {
		fmt.Println("Array setelah dibalik bukan pola zigzag")
	}
}