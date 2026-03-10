package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Todo struct {
	Text string `json:"text"`
}

func New(text string) (*Todo, error) {
	if text == "" {
		return nil, errors.New("Text can't be blank")
	}

	return &Todo{
		Text: text,
	}, nil
}

func (this *Todo) Display() {
	fmt.Println("-------------------------------")
	fmt.Printf("Text: %s\n", this.Text)
	fmt.Println("-------------------------------")
}

func (this *Todo) Save() error {
	filename := "todo.json"
	json, err := json.Marshal(this)

	if err != nil {
		return err
	}

	return os.WriteFile(filename, json, 0644)
}
