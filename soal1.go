package main

import "fmt"

func rataRata(nilai [5]int) float64 {
	var total int
	for i := 0; i < 5; i++ {
		total = total + nilai[i]
	}
	return float64(total) / 5
}

func jumlahRemedial(nilai [5]int) int {
	var jumlah int
	for i := 0; i < 5; i++ {
		if nilai[i] < 65 {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var nilai = [5]int{70, 55, 80, 60, 91}

	fmt.Println("Rata-rata =", rataRata(nilai))
	fmt.Println("Banyak remedial =", jumlahRemedial(nilai))

	for i := 0; i < 5; i++ {
		if nilai[i] < 65 {
			fmt.Println("Mahasiswa", i+1, "nilai", nilai[i])
		}
	}
}
