package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"schodev.it/todos/note"
	"schodev.it/todos/todo"
)

type Displayer interface {
	Display()
}

type Saver interface {
	Save() error
}

type Outputable interface {
	Displayer
	Saver
}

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

func Save(s Saver) {
	err := s.Save()

	if err != nil {
		fmt.Println("Saving failed: ", err)
		return
	}
}

func Output(o Outputable) {
	o.Display()
	Save(o)
}

func main() {
	title := getInput("Title: ")
	content := getInput("Content: ")
	text := getInput("To do: ")

	note, err := note.New(title, content)
	todo, err := todo.New(text)

	if err != nil {
		fmt.Println(err)
		return
	}

	Output(note)
	Output(todo)
}
