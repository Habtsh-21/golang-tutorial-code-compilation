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
	NoteTitle       string `json:"title"`
	NoteDescription string `json:"description"`
	CreatedAt       time.Time   `json:"created_at"`
}

func New(title, description string) (*Note, error) {
	if title == "" || description == "" {
		return &Note{}, errors.New("invalid input")
	}
	return &Note{NoteTitle: title, NoteDescription: description, CreatedAt: time.Now()}, nil
}

func (n *Note) Output() {
	fmt.Println(n.NoteTitle, ",", n.NoteDescription, "CREATED AT:", n.CreatedAt)
}
  
func (n *Note) Save() error {
	fileName := strings.ReplaceAll(n.NoteTitle, " ", "_")
	fileName = strings.ToLower(fileName) + ".json"

	json, err := json.Marshal(n)

	if err != nil {
		return err
	}
	return os.WriteFile(fileName, json, 0644)
}
