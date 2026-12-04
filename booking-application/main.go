package main

import "fmt"

func main(){
	var firstName string
	var lastName string
	const conferenceTickets = 50
	var remaningTickets uint= 50
	var bookedTickets uint
	
	fmt.Print("First Name: ")
	fmt.Scan(&firstName)

	fmt.Print("Last Name: ")
	fmt.Scan(&lastName)

	// Array Example
	// var bookings = [50]string{} // Array defination 1
	// var bookings [50]string // Array defination 2
	// bookings[0] = firstName + " " + lastName
	// fmt.Printf("Welcome %v!\n", bookings[0])

	// Slice
	// var bookings = []string{} // Slice Defination 1
	var bookings []string // Slice Defination 2
	bookings = append(bookings, firstName + " " + lastName)
	fmt.Printf("Welcome %v!\n", bookings[0])

	fmt.Printf("Total tickets: %v & Available tickets: %v\n", conferenceTickets, remaningTickets)

	fmt.Print("No of tickets to book: ")
	fmt.Scan(&bookedTickets)

	remaningTickets = remaningTickets - bookedTickets
	fmt.Printf("Booked: %v \nRemaning Tickets: %v\n", bookedTickets, remaningTickets)
}