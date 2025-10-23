package main

import "fmt"

func main(){
	fmt.Println("##### The To-Do List app has been launched! #####")
	showMyTodos()
}

func showMyTodos(){
	fmt.Println("1. Создать приложение")
	fmt.Println("2. Оформить репозиторий")
	fmt.Println("3. Создать докер контейнер с приложением")
	fmt.Println("4. Запустить приложение в докер контейнере")
}