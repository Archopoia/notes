package main

import (
	"bufio"          // Provides buffered I/O operations, used to read input from the user
	"crypto/sha256"  // Implements SHA256 hashing algorithm, used to hash passwords
	"encoding/base64" // Provides base64 encoding and decoding, used to encode and decode encrypted note data
	"fmt"            // Implements formatted I/O, used for printing and scanning input
	"os"             // Provides platform-independent interface to operating system functionality, used for file operations
	"strings"        // Provides string manipulation functions, used for trimming and splitting strings
	"time"           // Provides time functionality, used for generating timestamps
)

// Note structure holding the details of a single note.
type Note struct {
	Title     string   // Title of the note
	Content   string   // Content of the note
	Timestamp string   // Timestamp when the note was created
	Tags      []string // Tags associated with the note
}

func main() {

	if len(os.Args) != 2 || os.Args[1] == "help" { // Checks if the number of arguments is not equal to 2 or the argument is "help"
		showHelp() // if true, shows the help message
		return
	}

	var collectionName = os.Args[1] // gets the collection name from the arguments

	if !checkPassword(collectionName) { // Check password for the collection
		fmt.Println("Incorrect password.")
		return
	}

	initCollection(collectionName) // initialize the collection to create the file, if it doesnt exist
	notes, err := loadNotes(collectionName + ".txt") // Load notes from the collection file
	if err != nil {
		fmt.Println("Error loading notes:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin) // create the new reader, to read user input

	for { // loop to always display the menu and get user input
		clearScreen() // Clear the terminal screen
		printMenu()   // Print the menu
		fmt.Print("Enter your choice: ")
		choicesStr, err := reader.ReadString('\n') // read the user choice as a string
		if err != nil {
			fmt.Println("Error reading input:", err) // if there is error reading the input, print an error and continue loop
			continue
		}

		choicesStr = strings.TrimSpace(choicesStr) // remove the new line character from the user choice as an int

		var choices int
		_, err = fmt.Sscanf(choicesStr, "%d", &choices) // convert the input string into int
		if err != nil {
			fmt.Println("Invalid input, please enter a number.")
			continue
		}

		switch choices {
		case 1:
			displayNotes(notes) // Display notes
			fmt.Println("Press Enter to return to the menu...")
			reader.ReadString('\n') // Wait for user to press Enter
		case 2:
			addNoteMenu(&notes, collectionName) // Add a new note
		case 3:
			deleteNoteMenu(&notes, collectionName) // Delete a note
		case 4:
			changePassword(collectionName) // Change password
		case 5:
			fmt.Println("Exiting Notes Tool, Goodbye!")
			return
		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}

func initCollection(Name string) { // check if the file with the given name exists
	if _, err := os.Stat(Name + ".txt"); os.IsNotExist(err) { // If the file doesnt exist, create a new one
		file, err := os.Create(Name + ".txt")
		if err != nil { // If there is an error creating the file, print an error
			fmt.Println("Error creating a file", err)
			return
		}
		file.Close() // close the file to save resources
	}
}

// - Feature : HELP
func showHelp() { // Display the help message
	fmt.Println("Welcome to our Notes Tool!")
	fmt.Println("To manage your notes, please use the following commands:")
	fmt.Println("help <== Shows help message")
	fmt.Println("[COLLECTION NAME] <== To open the specified collection")
	fmt.Println("./notestool [COLLECTION NAME] <== Creates the specified collection")
	fmt.Println("example: ./notestool MyNotes (Creates a collection called MyNotes)")
}


// - Feature : MENU
// printMenu prints the main menu
func printMenu() {
	// Print the menu options
	fmt.Println("Select operation:")
	fmt.Println("1. Show notes")
	fmt.Println("2. Add a note")
	fmt.Println("3. Delete a note")
	fmt.Println("4. Change password")
	fmt.Println("5. Exit")
}


// - Feature : ADD/DELETE/DISPLAY NOTES
// addNoteMenu handles adding a new note
func addNoteMenu(notes *[]Note, collection string) {
	clearScreen() // Clear the terminal screen
	fmt.Println("Enter note title:")
	title, _ := bufio.NewReader(os.Stdin).ReadString('\n') // Read note title
	title = strings.TrimSpace(title)

	fmt.Println("Enter note content:")
	content, _ := bufio.NewReader(os.Stdin).ReadString('\n') // Read note content
	content = strings.TrimSpace(content)

	fmt.Println("Enter tags (comma-separated):")
	tagsInput, _ := bufio.NewReader(os.Stdin).ReadString('\n') // Read note tags
	tags := strings.Split(strings.TrimSpace(tagsInput), ",")

	*notes = append(*notes, Note{
		Title:     title,
		Content:   content,
		Timestamp: time.Now().Format(time.RFC3339), // Add current timestamp
		Tags:      tags,
	})
	saveNotes(*notes, collection+".txt") // Save the notes
	fmt.Println("Note added. Press Enter to return to the menu...")
	bufio.NewReader(os.Stdin).ReadString('\n') // Wait for user to press Enter
}

// deleteNoteMenu handles deleting a note
func deleteNoteMenu(notes *[]Note, collection string) {
	displayNotes(*notes) // To call the displayNotes function to show existing notes to the user
	fmt.Println("Enter the number of the note to remove or 0 to cancel:")
	var num int
	fmt.Print("> ")
	fmt.Scanln(&num) // reads the user input
	if num > 0 && num <= len(*notes) { // check if the entered number is valid
		*notes = append((*notes)[:num-1], (*notes)[num:]...) // removes the selected note by creating a new slice excluding the note at the specified index
		saveNotes(*notes, collection+".txt") // calls the saveCollection function to add the updated note to the collection
		fmt.Println("Note removed. Press Enter to return to the menu...")
		bufio.NewReader(os.Stdin).ReadString('\n') // Wait for user to press Enter
	} else if num != 0 {
		fmt.Println("Invalid note number. Press Enter to return to the menu...") // to show user that the input is incorrect
		bufio.NewReader(os.Stdin).ReadString('\n') // Wait for user to press Enter
	}
}

// displayNotes displays all notes
func displayNotes(notes []Note) {
	clearScreen() // Clear the terminal screen
	fmt.Println("\nNotes:") // Print the header "Notes:"
	if len(notes) == 0 { // Check if there are no notes
		fmt.Println("No notes available.") // Inform the user that no notes are available
	}
	// Iterate over each note and print its details
	for i, note := range notes {
		fmt.Printf("%03d - %s (%s)\nTags: %s\nContent: %s\n\n",
			i+1, note.Title, note.Timestamp, strings.Join(note.Tags, ", "), note.Content)
	}
}


// - Feature : SAVE/LOAD NOTES
// loadNotes loads notes from a file
func loadNotes(filePath string) ([]Note, error) { //error: The function returns an error if something goes wrong.
	file, err := os.Open(filePath) // Open the file
	if err != nil { //Tries to open the file. If it fails, it returns an error.
		return nil, err
	}
	defer file.Close() //ensures that the file is closed when the function finishes.

	var notes []Note
	scanner := bufio.NewScanner(file) // Create a new scanner to read the file line by line
	for scanner.Scan() {
		noteData := decrypt(scanner.Text()) // Gets the current line (as a string) that was read by scanner.Scan(). Takes the encrypted line of text and returns the decrypted version.
		parts := strings.Split(noteData, "|") //Split the line into parts if it finds the | character.
		if len(parts) >= 4 { //If there are at least 4 parts (title, Content, etc.), create a Note object and add it to the list of notes.
			notes = append(notes, Note{ //This creates a new Note object with the data from parts and adds it to the notes slice.
				Title:     parts[0],
				Content:   parts[1],
				Timestamp: parts[2],
				Tags:      strings.Split(parts[3], ","),
			})
		}
	}
	fmt.Printf("DEBUG: Loaded notes: %v\n", notes) // Debug statement to show loaded notes
	return notes, scanner.Err() //Return the list of notes and any error encountered during scanning.
}

// saveNotes saves the notes to a file
func saveNotes(notes []Note, filePath string) error { //error: The function returns an error if something goes wrong.
	file, err := os.Create(filePath) // Create or truncate the file
	if err != nil { //Tries to open the file. If it fails, it returns an error.
		return err
	}
	defer file.Close() //ensures that the file is closed when the function finishes.

	writer := bufio.NewWriter(file) // Create a new buffered writer
	for _, note := range notes { //Slice and writes its data to a file after formatting and encrypting it.
		noteData := fmt.Sprintf("%s|%s|%s|%s", //Split the line into parts if it finds the | character.
			note.Title,
			note.Content,
			note.Timestamp,
			strings.Join(note.Tags, ",")) //This joins the tags of the note into a single string with each tag separated by a comma.
		_, err := writer.WriteString(encrypt(noteData) + "\n") // Encrypt and write note data. Writes the encrypted note data (with the newline) to the file.
		if err != nil { // If there was an error, the function returns the error and stops execution.
			return err
		}
	}
	return writer.Flush() //Ensure all data is written to the file.
}


// - Extra Feature : AESTHETICS
// clearScreen clears the terminal screen
func clearScreen() {
	// ANSI escape code to clear the terminal screen
	fmt.Print("\033[H\033[2J")
}


// - Extra Feature : EN/DECRYPTION of notes
// encrypt encrypts the note data using a simple XOR encryption and base64 encoding
func encrypt(data string) string {
	key := "pleasegetmeoutofhere" // Define a simple key for XOR encryption
	result := make([]byte, len(data)) // Create a byte slice to store the encrypted data
	// XOR each byte of the data with the corresponding byte of the key
	for i := range data {
		result[i] = data[i] ^ key[i%len(key)] //This performs a bitwise XOR operation between the element at index i in data and the corresponding element in key.
	}
	// Return the base64 encoded string of the encrypted data
	return base64.StdEncoding.EncodeToString(result)
}

// decrypt decrypts the note data using a simple XOR decryption and base64 decoding
func decrypt(data string) string {
	key := "pleasegetmeoutofhere" // Define a simple key for XOR decryption
	decoded, _ := base64.StdEncoding.DecodeString(data) // Base64 decode the encrypted data
	result := make([]byte, len(decoded)) // Create a byte slice to store the decrypted data
	// XOR each byte of the decoded data with the corresponding byte of the key
	for i := range decoded {
		result[i] = decoded[i] ^ key[i%len(key)] //This performs a bitwise XOR operation between the element at index i in data and the corresponding element in key.
	}
	// Return the decrypted string
	return string(result)
}


// - Extra Feature : PASSWORD
// checkPassword checks if the password for the collection is correct
func checkPassword(collection string) bool {
	passwordFile := collection + ".pwd" // Define the password file path
	if _, err := os.Stat(passwordFile); os.IsNotExist(err) {
		// If password file does not exist, prompt user to set a new password
		fmt.Print("Set a password for this collection: ")
		password, _ := bufio.NewReader(os.Stdin).ReadString('\n') // Read the new password
		password = strings.TrimSpace(password) // Trim whitespace from the password
		savePassword(password, passwordFile) // Save the new password
		return true // Password set successfully
	}

	// Prompt user to enter the existing password
	fmt.Print("Enter the password for this collection: ")
	password, _ := bufio.NewReader(os.Stdin).ReadString('\n') // Read the password. "_" is used to ignore the second return value from the ReadString method.
	password = strings.TrimSpace(password) // Trim whitespace from the password
	return verifyPassword(password, passwordFile) // Verify the entered password
}

// savePassword saves the hashed password to a file
func savePassword(password, filePath string) {
	hash := sha256.Sum256([]byte(password)) // Hash the password using SHA256
	// Write the hashed password to the specified file
	os.WriteFile(filePath, []byte(fmt.Sprintf("%x", hash)), 0600) // %x coverts integer as hexadecimal string
}

// verifyPassword verifies the entered password against the stored hash
func verifyPassword(password, filePath string) bool {
	hash := sha256.Sum256([]byte(password)) // Hash the entered password using SHA256
	storedHash, _ := os.ReadFile(filePath) // Read the stored hash from the file. is used to ignore the second return value from the ReadFile method.
	// Compare the entered hash with the stored hash
	return string(storedHash) == fmt.Sprintf("%x", hash) // %x coverts integer as hexadecimal string
}

// changePassword changes the password for the collection
func changePassword(collection string) {
	// Prompt user to enter the current password
	fmt.Print("Enter current password: ")
	currentPassword, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	currentPassword = strings.TrimSpace(currentPassword) // Trim whitespace from the current password
	if !verifyPassword(currentPassword, collection+".pwd") { // Verify the current password
		// If password verification fails, notify the user and return to menu
		fmt.Println("Incorrect password. Press Enter to return to the menu...")
		bufio.NewReader(os.Stdin).ReadString('\n')
		return
	}

	// Prompt user to enter a new password
	fmt.Print("Enter new password: ")
	newPassword, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	newPassword = strings.TrimSpace(newPassword) // Trim whitespace from the new password
	savePassword(newPassword, collection+".pwd") // Save the new password
	fmt.Println("Password changed. Press Enter to return to the menu...")
	bufio.NewReader(os.Stdin).ReadString('\n') // Wait for user to press Enter
}
