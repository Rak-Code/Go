package main

import "fmt"

func main(){
    // fmt.Println("Hello! World");

	for i := 1; i < 10; i++ {
		fmt.Println(i)
	}

	i := 0
	for i < 5 {
		fmt.Println(i)
		i++
	}

	// for{
	// 	fmt.Println("----Infinite Looping-------")
	// }

	fmt.Println("----------------------------------------")
	nums := []int{12,23,4,5,3,23,43,2,4,3,23}

	for _,values := range nums{
		fmt.Println(values)
	}
		var n int
	fmt.Print("Enter how many numbers: ")
	fmt.Scan(&n)

	numbers := make([]int, n)

	// Loop: read user inputs
	for i := 0; i < n; i++ {
		fmt.Printf("Enter number %d: ", i+1)
		fmt.Scan(&numbers[i])
	}

	// Initialize values
	sum := 0
	largest := numbers[0]
	smallest := numbers[0]

	// Loop: analyze numbers
	for _, num := range numbers {
		sum += num

		if num > largest {
			largest = num
		}
		if num < smallest {
			smallest = num
		}
	}

	average := float64(sum) / float64(n)

	// Loop: separate even/odd
	evens := []int{}
	odds := []int{}

	for _, num := range numbers {
		if num%2 == 0 {
			evens = append(evens, num)
		} else {
			odds = append(odds, num)
		}
	}

	// Results
	fmt.Println("\n--- Results ---")
	fmt.Println("Sum:", sum)
	fmt.Println("Largest:", largest)
	fmt.Println("Smallest:", smallest)
	fmt.Printf("Average: %.2f\n", average)

	fmt.Print("Even numbers: ")
	for _, e := range evens {
		fmt.Print(e, " ")
	}

	fmt.Print("\nOdd numbers: ")
	for _, o := range odds {
		fmt.Print(o, " ")
	}
}

