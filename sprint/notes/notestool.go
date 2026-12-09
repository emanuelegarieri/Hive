package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Create the scanner function
var scan_term = bufio.NewScanner(os.Stdin) 

// Main function, it checks how the user digits the input, manage help and errors and send to nNotify the name of the Collection 
func main() { // OK
	// If the command in the terminal is './notestool help' or './notestool' or './notestool SOMETHING INVALID', We print the Usage
	if len(os.Args) != 2 || os.Args[1] == "help" {
		// Print an empty line on terminal
		fmt.Println()
		// Print the help message
		fmt.Println("Run the tool digiting: \033[33m'./notestool'\033[0m and the \033[1m\033[4mname\033[0m of your Collection.\n" +
		"Type the command\033[33m\033[3m\033[1m ls --ignore='*.*' --ignore='notestool' \033[0mfor checking the already existing Collections.\n" +
		"Digiting a \033[1m\033[4mnew name\033[0m will create a new Collection with the selected name.\n")
		return
	}

	// Otherwise collection variable will store what has been digit as a Collection name
	collection := os.Args[1]

	// The we run the function nNotify based on the Collection name
	nNotify(collection)
}

// This function is used as 'frontend'. It store the opened Collection and prints the instruction for the user and it runs the other functions based on the selection
func nNotify(collection string) { // OK
	fmt.Println()
	fmt.Println("\033[34m\033[1m---Welcome to the notes tool!---\033[0m")
	for {
		fmt.Println()
		fmt.Println("\033[32mSelect an operation:\033[0m")
		fmt.Println("1. Show notes")
		fmt.Println("2. Add a note")
		fmt.Println("3. Delete a note")
		fmt.Println("4. Exit")

		selection := getInput()

		if selection == "1" {
			nRead(collection)
		} else if selection == "2" {
			nAdd(collection)
		} else if selection == "3" {
			nDelete(collection)
		} else if selection == "4" {
			fmt.Println()
			fmt.Println("\033[34m\033[1m---Bye Bye! :)---\033[0m\n")
			break
		} else {
			fmt.Println()
			fmt.Println("\033[31mInvalid Input!\033[0m")
			continue
		}
	}
}

// This function just manage the user input and send it back to the other functions as a string
func getInput() string { // OK
	
	scan_term.Scan()
	input := scan_term.Text()
	input = strings.TrimSpace(input)
	return input
}

// This function read the Collection and it print1s back on the terminal what is in the Collection file row by row, appending the index
func nRead(collection string) {

	// Open or Create the Collection file with os function
	file, _ := os.OpenFile(collection, os.O_CREATE | os.O_RDONLY, 0644)

	// Scan the whole file
	scan_file := bufio.NewScanner(file)

	// Creates an empty variable note, it will contain line by line the text in the Collection
	var note string
	index := 1

	// Print an empty line on terminal
	fmt.Println()

	// Print on terminal the "digit input" question
	fmt.Println("\033[33mNotes:\033[0m")

	// For each row scanned for the total amount of rows
	for scan_file.Scan() {

		// Put the text using .Text in a variable called note
		note = scan_file.Text()

		// Print formatting the index as "001..+" and the note as a string after " - "
		fmt.Printf("%03d - %s\n", index, note)
		index++
	}

	// close the file
	file.Close()
}

// This function append a new note to the Collection, if the collection do not exists, then create it too
func nAdd(collection string) {

	// Open the Collection file with os function, in append mode
	file, _ := os.OpenFile(collection, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)

	// Print an empty line on terminal
	fmt.Println()

	// Print on terminal the "digit input" question
	fmt.Println("\033[33mEnter a new note:\033[0m")

	// Get the text of the new note from the user
	note := getInput()

	// If the input is empty, return to the main function
	if note == "" {
		return
		
	// Otherwise append the note to the file and close the file
	} else {
		fmt.Fprintln(file, note)
		file.Close()
	}
	
}

// This function delete a note based on the given index in one of the existing Collection
func nDelete(collection string) {

	// Create an empty list of strings
	var newList []string

	// Open the Collection file with os function, read-only, just to scan the newList
	file, _ := os.OpenFile(collection, os.O_RDONLY, 0644)

	// 
	scan_file := bufio.NewScanner(file)
	
	// Print an empty line on terminal
	fmt.Println()

	// Print on terminal the "digit input" question
	fmt.Println("\033[32mEnter the number of note to remove or 0 to cancel:\033[0m")

	// Get the text of the new note from the user
	selection := getInput()

	// I have my selection as an integer
	num, _ := strconv.Atoi(selection)

	// If the selection is 0, then it return to the main function
	if num == 0 {
		return
	}

	// Scan the whole file 
	for scan_file.Scan() {
		// and fill the list
		newList = append(newList, scan_file.Text())
	}

	// If the note is not in the list, return (to check now cause we didn't know how many rows there where)
	if num > len(newList) {
		fmt.Println()
		fmt.Println("\033[31mThe note does not exist!\033[0m")
		return
	}

	// We define the index value, it cannot be 0, we defined in the previous if condition
	index := num - 1
	newList = append(newList[:index], newList[index+1:]...)

	file, _ = os.Create(collection)

	for _, note := range newList {
		fmt.Fprintln(file, note)
	}

	// Close the file
	file.Close()
}
