package main

import "fmt"

func main() {
	var pemain, status, lanjut string
	var n, i, skorMatch, total, totalSemua3Poin, p int
	var rataRata, rataRataPerPemain float64
	var minimalDuaTiapMatch bool

	n = 5
	p = 0
	totalSemua3Poin = 0
	lanjut = "L"

	for lanjut == "L" || lanjut == "l" {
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

		fmt.Print("Lanjut (L)    : ")
		fmt.Scan(&lanjut)
	}

	if p > 0 {
		rataRataPerPemain = float64(totalSemua3Poin) / float64(p)
	}

	fmt.Println("==============================")
	fmt.Printf("Total pemain  : %d\n", p)
	fmt.Printf("Total semua 3P: %d\n", totalSemua3Poin)
	fmt.Printf("Rata2/pemain  : %.1f\n", rataRataPerPemain)
	fmt.Printf("Input stop    : %s\n", lanjut)
	fmt.Println("==============================")
}
