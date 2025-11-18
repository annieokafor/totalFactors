package main

import "fmt"

func getFactors(a int) {

	fmt.Printf("Factors of %d are:\n", a)

	if a <= 0 {
		fmt.Println("Enter a positive integer.")
		return
	}

	for i := 1; i <= a; i++ {
		if a%i == 0 {

			fmt.Println(i)
		}
	}
}

func main() {
	var number int
	var err error

	fmt.Print("Enter a positive integer to find its factors: ")
	_, err = fmt.Scan(&number)

	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	getFactors(number)
}
