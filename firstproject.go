package main

import "fmt"

func main(){

	var balance float64 = 20000
	var amount float64
	var choice int

	fmt.Println("---ATM SIMULATOR-----")
	 
	for{
		fmt.Println("\n1. Check Balance")
        fmt.Println("2. Deposit Money")
        fmt.Println("3. Withdraw Money")
        fmt.Println("4. Exit")
        fmt.Print("Enter your choice: ")
        fmt.Scan(&choice)

		switch choice{
		case 1:
			fmt.Println("Your Avaliable balnce is ", balance)

		case 2:
			fmt.Print("Enter amount to deposit: ")
            fmt.Scan(&amount)
			 if amount > 0 {
				balance += amount
				fmt.Println("Amount deposited successfully!")
			 }else{
				fmt.Println("Invalid amount ")
			 }
		      case 3:
            fmt.Print("Enter amount to withdraw: ")
            fmt.Scan(&amount)

            if amount <= 0 {
                fmt.Println("Invalid withdrawal amount")
            } else if amount > balance {
                fmt.Println("Insufficient funds")
            } else {
                balance -= amount
                fmt.Println("Withdrawal successful!")
            }
			case 4:
            fmt.Println("Thank you for using the ATM. Goodbye!")
            return

        default:
            fmt.Println("Invalid choice. Please try again.")
        }
		
		}
	}


