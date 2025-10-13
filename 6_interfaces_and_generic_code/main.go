package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note/note"
	"example.com/note/todo"
)

type saver interface {
	Save() error
}

type displayer interface {
	Display()
}

type outputtable interface {
	saver
	displayer
}

func main() {
	title, content := getNoteData()
	todoText := getUserInput("Todo text: ")

	userNote, err := note.New(title, content)
	if err != nil {
		fmt.Println(err)
		return
	}

	userTodo, err := todo.New(todoText)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = outPutData(userNote)
	if err != nil {
		return
	}

	err = outPutData(userTodo)
	if err != nil {
		return
	}

	fmt.Println("Saving note successful")

	num := add(1, 2)
	str := add("Hello", "World")
	fmt.Println("Added numbers:", num)
	fmt.Println("Added strings:", str)

}

func add[T int | string | float64](a, b T) T {
	return a + b
}

func saveData(data saver) error {
	err := data.Save()
	if err != nil {
		fmt.Println("saving note failed")
		return err
	}
	return nil
}

func outPutData(data outputtable) error {
	data.Display()
	return saveData(data)
}

func getNoteData() (string, string) {
	title := getUserInput("Note title: ")
	content := getUserInput("Note content: ")

	return title, content
}

func getUserInput(prompt string) string {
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

// func printData(value interface{}) {
// 	fmt.Println(value)
// }
// func printData(value any) {
// 	fmt.Println(value)
// }

// func printSomething(value any) {
// 	switch value.(type) {
// 	case int:
// 		fmt.Println("Integer:", value)
// 	case float64:
// 		fmt.Println("Float:", value)
// 	case string:
// 		fmt.Println("String:", value)
// 	}
// 	fmt.Println(value)
// }

// func printSomething(value any) {
// 	typedValue, ok = value.(int)
// 	if ok {
// 		typedValue + 1
// 	}
// 	value + 1
// 	typedValue + 1
// }
