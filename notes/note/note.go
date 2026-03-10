package note

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func New(title, content string) (*Note, error) {
	if title == "" {
		return nil, errors.New("Title can't be blank")
	}

	if content == "" {
		return nil, errors.New("Content can't be blank")
	}

	return &Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}

func (this *Note) Display() {
	fmt.Println("-------------------------------")
	fmt.Printf("Title: %s\n", this.Title)
	fmt.Println("-------------------------------")
	fmt.Printf("Content: %s\n", this.Content)
	fmt.Println("-------------------------------")
}

func (this *Note) Save() error {
	filename := strings.ReplaceAll(this.Title, " ", "_")
	filename = strings.ToLower(filename) + ".json"

	json, err := json.Marshal(this)

	if err != nil {
		return err
	}

	return os.WriteFile(filename, json, 0644)
}
