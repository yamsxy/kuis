package main

import "fmt"

func tabungan(n int) int {
	if n == 0 {
		return 0
	}
	if n%2 == 0 {
		return 2*n + tabungan(n-1)
	}
	return n + tabungan(n-1)
}

func main() {
	var n = 6

	fmt.Println("Jumlah koin pada hari ke", n, "=", tabungan(n))
}
