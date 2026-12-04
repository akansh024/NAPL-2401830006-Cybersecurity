package main

import "fmt"

func main() {
	var n, sum int

	fmt.Print("Enter number of elements: ")
	fmt.Scan(&n)

	a := make([]int, n)
	count := map[string]int{"even": 0, "odd": 0}

	fmt.Println("Enter elements:")
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}
	fmt.Println("Original:", a)

	for i := 0; i < n/2; i++ {
		a[i], a[n-1-i] = a[n-1-i], a[i]
	}
	fmt.Println("Reversed:", a)

	for _, v := range a {
		sum += v

		if v%2 == 0 {
			count["even"]++
		} else {
			count["odd"]++
		}
	}

	fmt.Println("Sum:", sum)
	fmt.Printf("Average: %.2f\n", float64(sum)/float64(n))
	fmt.Println("Even:", count["even"])
	fmt.Println("Odd:", count["odd"])
}
