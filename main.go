package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Todo struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
}

const filename = "data.json"

func viewTodo() []Todo{
	data, err := os.ReadFile("data.json")
	if err != nil {
		return []Todo{}
	}
	var todos []Todo
	json.Unmarshal(data,&todos)

	return todos
}

func saveTodos(todos []Todo){
	data, err := json.MarshalIndent(todos,""," ")
	if err != nil {
		fmt.Println("Error saving",err)
		return
	}
	os.WriteFile(filename,data,0644)
}

func createTodo(todos []Todo,title  string)[]Todo{
	id := 1
	if len(todos) > 0 {
		id = todos[len(todos)-1].ID +1
	}

	todo := Todo{
		ID : id,
		Title : title,
		Done : false
	}
	return append(todos, todo)
}

func main(){

	if len(os.Args) < 2 {
		fmt.Println("Usage : todo <command>")
		return
	}

	command := os.Args[1]

	switch command{
	case "add" :
		id := os.Args[2]
		fmt.Println("Adding",id)
	case "list" :
		fmt.Println("Listing data")
	case "delete" :
		id := os.Args[2]
		fmt.Println("Adding",id)
	case "done" :
		id := os.Args[2]
		fmt.Println("Done",id)
	}
}
