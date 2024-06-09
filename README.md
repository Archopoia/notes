## Notes Tool

### What does the tool do?
The Notes Tool is a command-line application that allows users to manage a collection of notes securely. Users can create, display, add, delete, and tag notes, as well as set and change passwords for each collection to ensure data privacy.

### Tool usage with examples
To use the Notes Tool, run the program with a collection name as an argument. If the collection does not exist, it will be created. You can also use the `help` command to display the help message.

#### Basic Commands
- **Help**:
  ```
  ./notestool help
  ```
  Displays the help message with instructions on how to use the tool.

- **Open/Create a Collection**:
  ```
  ./notestool MyNotes
  ```
  Opens the specified collection called "MyNotes" or creates it if it does not exist.

#### Menu Options
Once a collection is opened, the following options are available:

1. **Show notes**: Displays all notes in the collection.
   ```
   Enter your choice: 1
   ```

2. **Add a note**: Allows you to add a new note.
   ```
   Enter your choice: 2
   Enter note title: Sample Note
   Enter note content: This is a sample note.
   Enter tags (comma-separated): sample, test
   ```

3. **Delete a note**: Allows you to delete an existing note.
   ```
   Enter your choice: 3
   Enter the number of the note to remove or 0 to cancel: 1
   ```

4. **Change password**: Allows you to change the password for the collection.
   ```
   Enter your choice: 4
   ```

5. **Exit**: Exits the tool.
   ```
   Enter your choice: 5
   ```

### Explanation of how the data is stored
The Notes Tool stores data in text files, with each collection having its own file named after the collection with a `.txt` extension. Notes are encrypted using a simple XOR encryption method and base64 encoding to ensure data security.

#### Note Storage
Each note is stored in the following format:
- Title
- Content
- Timestamp
- Tags (comma-separated)

These fields are combined into a single string separated by the `|` character and encrypted before being saved to the file.

#### Password Management
Passwords for collections are hashed using SHA256 and stored in a file with the `.pwd` extension. When a password is set or changed, the SHA256 hash of the password is saved to this file.

### Example of Note Storage
When a note is added, it is saved in the file in the following encrypted format:
```
U29tZVRpdGxlfVNvbWUgQ29udGVudHx0aW1lc3RhbXB8dGFncw==
```
This string is the base64 encoded result of XOR encryption of the note data, ensuring that the notes are not stored in plain text.
