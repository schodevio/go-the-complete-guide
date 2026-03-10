package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"schodev.it/notes/note"
)

func getInput(prompt string) string {
	fmt.Print(prompt)

	// var value string
	// fmt.Scanln(&value)

	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	value = strings.TrimSuffix(value, "\n")
	value = strings.TrimSuffix(value, "\r")

	return value
}

func main() {
	title := getInput("Enter your title: ")
	content := getInput("Enter your content: ")

	note, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	note.Display()
	err = note.Save()

	if err != nil {
		fmt.Println("Saving failed: ", err)
		return
	}
}
