package main

import "fmt"

func main() {
	var pemain, status string
	var n, i, skorMatch, total, totalSemua3Poin, jumlahPemain, p int
	var rataRata, rataRataPerPemain float64
	var minimalDuaTiapMatch bool

	n = 5
	totalSemua3Poin = 0

	fmt.Print("Jumlah pemain : ")
	fmt.Scan(&jumlahPemain)

	for jumlahPemain <= 0 {
		fmt.Println("Input > 0, ulangi jumlah pemain.")
		fmt.Print("Jumlah pemain : ")
		fmt.Scan(&jumlahPemain)
	}

	p = 0
	for p < jumlahPemain {
		p++
		total = 0
		minimalDuaTiapMatch = true

		fmt.Println("==============================")
		fmt.Printf("Pemain %d      : ", p)
		fmt.Scan(&pemain)

		i = 0
		for i < n {
			fmt.Printf("Match %d       : ", i+1)
			fmt.Scan(&skorMatch)

			if skorMatch < 0 {
				fmt.Println("Input >= 0, ulangi match ini.")
			} else {
				total += skorMatch

				if skorMatch < 2 {
					minimalDuaTiapMatch = false
				}
				i++
			}
		}

		totalSemua3Poin += total
		rataRata = float64(total) / float64(n)

		if rataRata > 4 {
			status = "onfire"
		} else if rataRata >= 2 {
			status = "oke"
		} else {
			status = "lemah"
		}

		fmt.Println("------------------------------")
		fmt.Printf("Pemain %d      : %s\n", p, pemain)
		fmt.Printf("Total 3P      : %d\n", total)
		fmt.Printf("Rata2         : %.1f\n", rataRata)
		fmt.Printf("Status        : %s\n", status)
		fmt.Printf("Min >=2       : %t\n", minimalDuaTiapMatch)
		fmt.Println("==============================")
	}

	if p > 0 {
		rataRataPerPemain = float64(totalSemua3Poin) / float64(p)
	}

	fmt.Println("==============================")
	fmt.Printf("Total pemain  : %d\n", p)
	fmt.Printf("Total semua 3P: %d\n", totalSemua3Poin)
	fmt.Printf("Rata2/pemain  : %.1f\n", rataRataPerPemain)
	fmt.Println("==============================")
}
