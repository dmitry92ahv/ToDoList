package main

import ("fmt"
		"net/http"
)

var taskItems = []string{	"Создать приложение",	"Оформить репозиторий",	"Создать докер контейнер с приложением",	"Запустить приложение в докер контейнере"	};


func main(){

	//var taskItems = []string{	"Создать приложение",	"Оформить репозиторий",	"Создать докер контейнер с приложением",	"Запустить приложение в докер контейнере"	};

	fmt.Println("http://localhost:8080/hello")
	http.HandleFunc("/",  helloUser)
	http.HandleFunc("/show-tasks",  showTasks)
	http.ListenAndServe(":8080", nil)
	


	//showMyTodos(taskItems)
	//taskItems = addTask(taskItems, "New Task")
	//showMyTodos(taskItems)
}

func helloUser(writer http.ResponseWriter, request *http.Request){
	fmt.Fprintln(writer, "Hello")
}

func showTasks(writer http.ResponseWriter, request *http.Request){
	for index, task := range taskItems{
		fmt.Fprintf(writer, "%d. %s\n", index+1, task)
		//fmt.Printf("%d. %s\n", index+1, task)
	}
	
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
	