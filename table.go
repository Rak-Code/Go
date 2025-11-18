package main

import "fmt"

func main(){
    // fmt.Println("Hello! World");

	var n int
	fmt.Println("ENter Number :")
	fmt.Scan(&n)

	for i := 1; i <= 10; i++ {
		fmt.Println(n," x",i, " =",n*i)
	}

	

}


