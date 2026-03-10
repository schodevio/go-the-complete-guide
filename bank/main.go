package main

import (
	"fmt"

	"github.com/Pallinder/go-randomdata"
	"schodev.it/bank/utils"
)

func main() {
	var choice = 0

	phoneNumber := randomdata.PhoneNumber()
	balance, err := utils.ReadFromFile("balance.txt")

	if err != nil {
		fmt.Println(err)
		// panic(err)
	}

	for choice != 4 {
		fmt.Println("=======================")
		fmt.Println("Welcome to the Go bank!")
		fmt.Println("Phone Number:", phoneNumber)
		fmt.Println("=======================")

		fmt.Println("What do you want to do?")

		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

		fmt.Print("Your choice: ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			fmt.Printf("Your balance is: $%.2f\n", balance)
		case 2:
			fmt.Print("Enter amount to deposit: ")

			var amount float64
			fmt.Scanln(&amount)

			if amount <= 0 {
				fmt.Println("Invalid amount! Please enter a positive number.")
				continue
			}

			balance += amount
			utils.WriteToFile("balance.txt", balance)

			fmt.Printf("You deposited $%.2f\n", amount)
		case 3:
			fmt.Print("Enter amount to withdraw: ")

			var amount float64
			fmt.Scanln(&amount)

			if amount <= 0 {
				fmt.Println("Invalid amount! Please enter a positive number.")
				continue
			}

			if amount > balance {
				fmt.Println("Insufficient funds!")
			} else {
				balance -= amount
				utils.WriteToFile("balance.txt", balance)

				fmt.Printf("You withdrew $%.2f\n", amount)
			}
		case 4:
			fmt.Println("Thank you for using the Go bank! Goodbye!")
		default:
			fmt.Println("Invalid choice! Please try again.")
		}
	}
}
