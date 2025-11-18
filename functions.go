package main

import "fmt"

// Function with parameters and return
func greet(name string) string {
    return "Hello, " + name
}

// Function with multiple returns
func divide(a, b int) (int, int) {
    quotient := a / b
    remainder := a % b
    return quotient, remainder
}

// Function with named returns
func calculateCircle(radius float64) (area, circumference float64) {
    area = 3.14 * radius * radius
    circumference = 2 * 3.14 * radius
    return
}

func main() {
    fmt.Println(greet("Rakesh"))

    q, r := divide(10, 3)
    fmt.Println("Quotient:", q, "Remainder:", r)

    a, c := calculateCircle(5)
    fmt.Println("Area:", a, "Circumference:", c)

	
}

