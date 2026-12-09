# Notes Tool 
## Overview

### Notestool is a simple tool that allows you to manage everyday notes.
### It's possible to create one or more Notebooks

## Features

* Create or Read note Notebooks.
* Add new notes to the Notebooks.
* Remove notes from the Notebooks.

## How to use the tool

#### Start by creating a collection or running an existing one using:

```
$ ./notestool <your_collection_name>
```

#### Select the operation you would like to do:

* Show notes
* Add a note
* Delete a note
* Exit the program

##### Usage example:
```
sh-5.3$ ./notestool Notify

---Welcome to the notes tool!---

Select an operation:
1. Show notes
2. Add a note
3. Delete a note
4. Exit
1

Notes:
001 - Test 1
002 - Test 2
003 - Test 3

Select an operation:
1. Show notes
2. Add a note
3. Delete a note
4. Exit
2

Enter a new note:
Test 4

Select an operation:
1. Show notes
2. Add a note
3. Delete a note
4. Exit
1

Notes:
001 - Test 1
002 - Test 2
003 - Test 3
004 - Test 4

Select an operation:
1. Show notes
2. Add a note
3. Delete a note
4. Exit
3

Enter the number of note to remove or 0 to cancel:
4

Select an operation:
1. Show notes
2. Add a note
3. Delete a note
4. Exit
1

Notes:
001 - Test 1
002 - Test 2
003 - Test 3

Select an operation:
1. Show notes
2. Add a note
3. Delete a note
4. Exit
4

---Bye Bye! :)---
```
## Data storage

#### Each note collection is stored as a ***plain-text file*** named after the collection, for example:
```
$ ./notestool Notify
```
#### This **creates** or **loads** a pre-existing file named "Notify".
#### Each note is stored on a separate line in the file, for example:
 ```
001 - Test 1
002 - Test 2
003 - Test 3
```
#### When the program starts, it reads the desired file and loads the existing notes. 
#### When notes are added or removed, the file is updated so the data persists between program runs.

## Input validation in the program

* Checks that exactly one argument as Notebook is provided.
* Shows a help message for invalid inputs or "help".
* Only accepts valid options from the selection menu.
* Does not allow empty notes.

## Libraries used in the program

* ***fmt*** for user interaction and output.
* ***bufio*** for reading user input.
* ***os*** for accessing standart input.
* ***strings*** for processing and validating text input.
* ***strconv*** for implementing conversion from string to integer, used for deleting the corresponding note.

