package main

import "fmt"

// ✅ Define structs OUTSIDE the main function
type Address struct {
	street  string
	pincode int
}

type User struct {
	name    string
	email   string
	age     int
	address Address
}

func main() {

	// ✅ Correct struct initialization (use : not :=)
	u1 := User{
		name:  "Rakesh",
		email: "xyz@example.com",
		age:   25,
		address: Address{
			street:  "Khar Road",
			pincode: 400051,
		},
	}

	// ✅ Access struct fields
	fmt.Println("User Name:", u1.name)
	fmt.Println("User Email:", u1.email)
	// fmt.Println("User Age:", u1.age)
	// fmt.Println("Street:", u1.address.street)
	// fmt.Println("Pincode:", u1.address.pincode)
}
