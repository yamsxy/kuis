package main

import "fmt"

func totalToko(data [3][3]int, toko int) int {
	var total int
	for j := 0; j < 3; j++ {
		total = total + data[toko][j]
	}
	return total
}

func main() {
	var data = [3][3]int{
		{5, 7, 6},
		{8, 4, 9},
		{3, 11, 5},
	}

	var terbaik int = 0

	for i := 0; i < 3; i++ {
		total := totalToko(data, i)

		if total < 20 {
			fmt.Println("Toko", i+1, "total", total, "Perlu Evaluasi")
		} else {
			fmt.Println("Toko", i+1, "total", total, "Baik")
		}

		if total > totalToko(data, terbaik) {
			terbaik = i
		}
	}

	fmt.Println("Penerima penghargaan: Toko", terbaik+1)
}
