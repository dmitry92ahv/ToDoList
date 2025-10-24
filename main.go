package main

import "fmt"



func main(){

	var taskItems = []string{	"Создать приложение",	"Оформить репозиторий",	"Создать докер контейнер с приложением",	"Запустить приложение в докер контейнере"	};

	fmt.Println("##### The To-Do List app has been launched! #####")
	showMyTodos(taskItems)
	taskItems = addTask(taskItems, "New Task")
	showMyTodos(taskItems)
}

func showMyTodos(taskItems []string){
	
	for index, task := range taskItems{
		fmt.Printf("%d. %s\n", index+1, task)
	}
}

//TODO: добавить работу со ссылкой на память
func addTask(taskItems []string, newTask string) []string{
	return append(taskItems, newTask)
	
}
	