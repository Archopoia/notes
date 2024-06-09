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
The Notes Tool stores data in text files to help manage and organize multiple collections securely. Each collection has its own separate file.

#### Note Storage
Each collection is saved as a text file with the `.txt` extension. The name of the file matches the name of the collection. For example, if your collection is named "MyNotes", it will be saved in a file called `MyNotes.txt`.


##### Format
Each note is stored in the following format:
- Title: The title of the note.
- Content: The main text content of the note.
- Timestamp: The date and time when the note was created or last modified.
- Tags: A list of tags associated with the note, separated by commas.

These details are combined into one line of text, with each part separated by a `|` character. Before saving this line to the file, it is encrypted to keep the information secure.

##### Encryption
Encryption is a way to convert the note into a code so that it cannot be easily read by others. The Notes Tool uses a simple method called XOR encryption, combined with another method called base64 encoding. This process scrambles the text so that it looks like a random string of characters.

##### Example:
Let's say you have a note with these details:

- Title: "Sample Note"
- Content: "This is a sample note."
- Timestamp: "2024-06-09T12:34:56Z"
- Tags: "sample, test"

Before encryption, this note (combined strings) will look like this:
```
Sample Note|This is a sample note.|2024-06-09T12:34:56Z|sample, test
```

After encryption and (base64) encoding, it might be stored as:
```
U29tZVRpdGxlfVNvbWUgQ29udGVudHx0aW1lc3RhbXB8dGFncw==
```
This encoded string represents the encrypted version of your note.


#### Password Management
To protect each collection, you can set a password. The password is not stored directly; instead, it is transformed into a hash using a method called SHA256. This hash is then saved in a separate file with the `.pwd` extension.

##### Storage
The password hash is stored in a file named after the collection, with the `.pwd` extension. For example, the password for "MyNotes" will be stored in a file called `MyNotes.pwd`.

##### Example:
If your password for the collection is "mypassword", it will be converted into a hash and saved. This way, even if someone accesses the password file, they cannot see your actual password.

#### Example of Note Storage
When you add a note, it is saved in the encrypted format mentioned above. For instance, a note might be stored as :
```
U29tZVRpdGxlfVNvbWUgQ29udGVudHx0aW1lc3RhbXB8dGFncw==
```
This string is the encoded result of the encryption process, ensuring that your notes are stored securely and are not readable without the correct process to decode them.