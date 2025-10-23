package main

import "fmt"

func main(){
	fmt.Println("##### The To-Do List app has been launched! #####")
	showMyTodos()
}

func showMyTodos(){
	var taskItems = []string{	"Создать приложение",	"Оформить репозиторий",	"Создать докер контейнер с приложением",	"Запустить приложение в докер контейнере"	};

	for index, task := range taskItems{
		fmt.Printf("%d. %s\n", index+1, task)
	}

}