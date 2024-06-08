
// Function to diplay all notes
func displayNotes(notes []string) {
	fmt.Println("\nNotes:") // to print a header "Notes:""
	// The following part iterates over the notes slice. i is the index and 'note' is the note content
	for i, note := range notes {
		fmt.Printf("%03d - %s\n", i+1, note)
	}
	fmt.Println()
}

// To add a new note to the notes slice and save the updated collection to the file
func addNote(notes *[]string, collection string) { //notes *[]string is a pointer to a slice of strings to allow the function to modify the original slice. "collection string" is used to save notes
	fmt.Println("\nEnter the note text:")
	reader := bufio.NewReader(os.Stdin) // to read the user input
	note, _ := reader.ReadString('\n')  // read input until a new line is entered
	note = strings.TrimSpace(note)      // remove whitespaces
	*notes = append(*notes, note)       // append new note to the notes slice
	saveCollection(*notes, collection)  // calls the "saveCollection" function  //Marko is writing this function, please add the correct name of the function here
	fmt.Println("Note added.\n")
}

// To delete from the notes slice based on the user input
func deleteNote(notes *[]string, collection string) {
	displayNotes(*notes) // To call the displayNotes function to show existing notes to the user
	fmt.Println("Enter the number of the note to remove or 0 to cancel:")
	var num int
	fmt.Print("> ")
	fmt.Scanln(&num)                   //reads the user input
	if num > 0 && num <= len(*notes) { //check if the entered number is value
		*notes = append((*notes)[:num-1], (*notes)[num:]...) //removes the selected note by creating a new slice excluding the note at the specified index
		saveCollection(*notes, collection)                   //calls the saveCollection function to add the udpated note to the collection . Marko need to update his function name here.
		fmt.Println("Note removed.\n")
	} else if num != 0 {
		fmt.Println("Invalid note number.\n") //to show user that the input is incorrect.
	}
}