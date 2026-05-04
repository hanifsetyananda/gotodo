package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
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
func deleteTodo(todos []Todo,id int)([]Todo, bool){
	index := -1
	for i, todo := range todos{
		if todo.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		return  todos, false
	}
	todos = append(todos[:index], todos[index+1:]...)
	return todos, true
}


func createTodo(todos []Todo,title  string)[]Todo{
	id := 1
	if len(todos) > 0 {
		id = todos[len(todos)-1].ID +1
	}

	todo := Todo{
		ID : id,
		Title : title,
		Done : false,
	}
	return append(todos, todo)
}
func updateDoneTodo(todos []Todo, id int)([]Todo,bool){
	index := -1
	for i, todo := range todos{
		if todo.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		return  todos, false
	}

	todos[index].Done = true
	return todos,true
}
func main(){
	todos := viewTodo()

	if len(os.Args) < 2 {
		fmt.Println("Usage : todo <command>")
		return
	}

	command := os.Args[1]

	switch command{
	case "add" :
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo add <title>")
			return
		}
		title := os.Args[2]
		todos = createTodo(todos, title)
		saveTodos(todos)
		fmt.Println("Added:", title)
	case "list" :
		if len(todos) == 0 {
			fmt.Println("No Todos")
			return
		}
		for _,todo := range  todos{
			status := "[ ]"
			if todo.Done {
				status = "[x]"
			}
			fmt.Printf("%s %d. %s\n",status,todo.ID,todo.Title)
		}

	case "delete" :
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo delete <id>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		var ok bool
		todos, ok = deleteTodo(todos, id)
		if ok {
			saveTodos(todos)
			fmt.Println("Deleted todo:", id)
		} else {
			fmt.Println("Todo not found:", id)
		}
	case "done" :
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo done <id>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		var ok bool
		todos, ok = updateDoneTodo(todos, id)
		if  ok {

			saveTodos(todos)
			fmt.Println("Updated Status!")
		}else{
			fmt.Println("Todo not found:", id)
		}

	}
}
