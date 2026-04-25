package main

import (
	"booking-app/helper"
	"fmt"
	"sync"
	"time"
)

const conferenceTickets uint = 50

var conferenceName string = "Cat Conference" // Inferred
var remainingTickets uint = 50               // Must be this syntax if package level variable
var bookings = make([]UserData, 0)  // Empty list ofmaps

type UserData struct {
	firstName string
	lastName string
	emailAddress string
	numberOfTickets uint
}

var wg = sync.WaitGroup{}

func main() {

	greetUsers() // No need to declare variables in the function as they are declared above!

	for { // If remainingTickets is more than 0

		firstName, lastName, emailAddress, userTickets := getUserInput()

		isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInput(firstName, lastName, emailAddress, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTicketNumber { // Execute booking with input validation

			bookTicket(userTickets, firstName, lastName, emailAddress)

			wg.Add(1)
			go SendTicket(userTickets, firstName, lastName, emailAddress)

			firstNames := getFirstNames()

			fmt.Printf("The following users have booked on: %v\n", firstNames)

			if remainingTickets == 0 {
				fmt.Println("All tickets bought up!")
				break
			}
		} else {
			if !isValidName {
				fmt.Printf("Input valid data for User name, user entered %v %v, try again.\n", firstName, lastName)
			}
			if !isValidEmail {
				fmt.Printf("input data invalid for email address, user entered %v, try again.\n", emailAddress)
			}
			if !isValidTicketNumber {
				fmt.Printf("input data invalid for Ticket number, user entered %v, try again.\n", userTickets)
			}
		}
		wg.Wait()
	}

}

func greetUsers() {
	fmt.Printf("Welcome to our %v!\n", conferenceName)
	fmt.Printf("conferenceTickets is %T, remainingTickets is %T, conferenceName is %T\n", conferenceTickets, remainingTickets, conferenceName)

	fmt.Printf("Hello Booking App Users, welcome to the %v!\n", conferenceName)
	fmt.Printf("We have a total of %v available, and %v left.\n", conferenceTickets, remainingTickets)
	// fmt.Println("Tickets here!")
}

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings { // Loop on range of bookings
		firstNames = append(firstNames, booking.firstName) // Append list with the Firstname
	}
	return firstNames
}

func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var emailAddress string
	var userTickets uint

	fmt.Println("What is your First name?")
	fmt.Scan(&firstName) // Read what the user enters - it's not set yet so use the pointer!

	fmt.Println("What is your last name?")
	fmt.Scan(&lastName)

	fmt.Println("What is your e-mail address?")
	fmt.Scan(&emailAddress)

	fmt.Println("How many tickets would you like?")
	fmt.Scan(&userTickets)

	return firstName, lastName, emailAddress, userTickets
}

func bookTicket(userTickets uint, firstName string, lastName string, emailAddress string) {
	remainingTickets = remainingTickets - userTickets

	var userData = UserData {
		firstName: firstName,
		lastName: lastName,
		emailAddress: emailAddress,
		numberOfTickets: userTickets,
	} // Struct

	bookings = append(bookings, userData)

	fmt.Printf("Struct of Bookings is %v\n", bookings)

	fmt.Printf("User %v booked %v tickets! You will recieve a confirmation e-mail at %v\n", firstName, userTickets, emailAddress)
	fmt.Printf("%v tickets remaining for the %v!\n", remainingTickets, conferenceName)

}

func SendTicket(userTickets uint, firstName string, lastName string, emailAddress string) {
	time.Sleep(10 * time.Second)
	// Sends ticket per e-mail
	var ticket = fmt.Sprintf("%v tickets for %v, %v", userTickets, firstName, lastName) // Instead of printing, save it to string variable
	fmt.Println("##########################")
	fmt.Printf("Sending ticket %v to email address %v...\n", ticket, emailAddress)
	fmt.Println("##########################")
	wg.Done()
}