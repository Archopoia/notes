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
   Enter tags: sample, test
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
#### Overview
The Notes Tool stores data in text files, ensuring that each collection is kept in its own separate file. This approach helps in managing multiple collections and maintaining data organization and security.

#### Note Storage
Each collection is saved as a text file with the .txt extension. The file's name corresponds to the collection's name. For instance, a collection named "MyNotes" will be stored in a file called MyNotes.txt.

##### Format
Each note is stored in the following format:
- Title: The title of the note.
- Content: The main text content of the note.
- Timestamp: The date and time when the note was created or last modified, formatted according to the RFC3339 standard.
- Tags: A list of tags associated with the note, separated by commas.

These fields are concatenated into a single string, separated by the | character. This string is then encrypted before being stored in the file to ensure data security.

##### Encryption
Notes are encrypted using a simple XOR encryption method combined with base64 encoding. This process transforms the note data into an encoded string that is not readable in plain text.

##### Example:
A note with the following details:

- Title: "Sample Note"
- Content: "This is a sample note."
- Timestamp: "2024-06-09T12:34:56Z"
- Tags: "sample, test"

Before encryption, the combined string will look like this:
```
Sample Note|This is a sample note.|2024-06-09T12:34:56Z|sample, test
```

After encryption and base64 encoding, it might be stored as:
```
U29tZVRpdGxlfVNvbWUgQ29udGVudHx0aW1lc3RhbXB8dGFncw==
```

#### Password Management
Passwords are used to secure each collection. When a password is set or changed, it is hashed using the SHA256 algorithm and saved in a file with the .pwd extension.

##### Storage
The password hash is stored in a file named after the collection, with the .pwd extension. For example, the password for "MyNotes" will be stored in a file called MyNotes.pwd.

##### Example:
If the password for a collection is "mypassword", its SHA256 hash will be computed and saved. This ensures that the actual password is never stored directly, enhancing security.

#### Example of Note Storage
When a note is added, it is saved in the encrypted format described above. For instance, a note might be stored as:
```
U29tZVRpdGxlfVNvbWUgQ29udGVudHx0aW1lc3RhbXB8dGFncw==
```
This string represents the base64 encoded result of the XOR encryption of the note data, ensuring that the notes are secure and not stored in plain text.
