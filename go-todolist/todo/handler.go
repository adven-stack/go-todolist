package todo

import "fmt"

var todos []Todo
var counter int

func Add(title string) {
	counter++
	newTodo := Todo{ID: counter, Title: title, Done: false}
	todos = append(todos, newTodo)
	fmt.Println("✅ Todo berhasil ditambahkan!")
}

func List() {
	fmt.Println("📋 Daftar Todo:")
	for _, t := range todos {
		status := "❌"
		if t.Done {
			status = "✅"
		}
		fmt.Printf("%d. %s [%s]\n", t.ID, t.Title, status)
	}
}

func MarkDone(id int) {
	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = true
			fmt.Println("👍 Todo selesai!")
			return
		}
	}
	fmt.Println("⚠️ ID tidak ditemukan")
}
