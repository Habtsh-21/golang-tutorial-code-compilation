package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note/note"
)

func all(value any){
	fmt.Println(value)
}
func genericFunc[T int|float64|string](value T) T {
	fmt.Println(value)
	return value
}

func main() {
	all("welcome")
	genericFunc("this is generic function")
	title := inputValue("title: ")
	description := inputValue(("description: "))

	userNote, err := note.New(title, description)

	if err != nil {
		fmt.Println(err)
		return
	}

	userNote.Output()
	err  = userNote.Save()
	if(err != nil){
		fmt.Println(err)
	}

}

func inputValue(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
