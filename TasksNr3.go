package main

import (
    "bufio"
    "fmt"
    "os"
)

// Read notes from the file into memory
func loadNotes(filePath string) ([]string, error) {
    file, err := os.Open(filePath) // Open the file specified by filePath.
    if err != nil { // Check if there is an error opening the file.
        return nil, err // Return nil and the error if the file can't be opened.
    }
    defer file.Close() // Ensure the file is closed when the function completes.

    var notes []string // Initialize a slice to hold the notes.
    scanner := bufio.NewScanner(file) // Create a new scanner to read the file.
    for scanner.Scan() { // Loop over each line in the file.
        notes = append(notes, scanner.Text()) // Append each line to the notes slice.
    }

    if err := scanner.Err(); err != nil { // Check if there were any errors during scanning.
        return nil, err // Return nil and the error if scanning failed.
    }
    return notes, nil // Return the notes slice and nil error on success.
}

// Save the collection to a file
func saveCollection(notes []string, collection string) {
    filePath := collection + ".txt" // Define the file path based on the collection name.
    file, err := os.Create(filePath) // Create or truncate the file specified by filePath.
    if err != nil { // Check if there is an error creating the file.
        fmt.Println("Error creating file:", err) // Print an error message.
        return // Exit the function.
    }
    defer file.Close() // Ensure the file is closed when the function completes.

    writer := bufio.NewWriter(file) // Create a new buffered writer for the file.
    for _, note := range notes { // Loop over each note in the notes slice.
        _, err := writer.WriteString(note + "\n") // Write the note to the file with a newline.
        if err != nil { // Check if there is an error writing the note.
            fmt.Println("Error writing to file:", err) // Print an error message.
            return // Exit the function.
        }
    }

    err = writer.Flush() // Flush any buffered data to the underlying writer.
    if err != nil { // Check if there is an error during the flush.
        fmt.Println("Error flushing writer:", err) // Print an error message.
    }
}

