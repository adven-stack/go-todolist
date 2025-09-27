package main

import (
	"fmt"
	"strconv"

	"go-todolist/todo"  // import package todo
	"go-todolist/utils" // import package utils
)

func main() {
	for {
		fmt.Println("\n=== MENU TODO LIST ===")
		fmt.Println("1. Tambah Todo")
		fmt.Println("2. Lihat Todo")
		fmt.Println("3. Tandai Selesai")
		fmt.Println("4. Keluar")

		choice := utils.ReadLine("Pilih menu: ")

		switch choice {
		case "1":
			title := utils.ReadLine("Masukkan judul todo: ")
			todo.Add(title)
		case "2":
			todo.List()
		case "3":
			idStr := utils.ReadLine("Masukkan ID: ")
			id, _ := strconv.Atoi(idStr)
			todo.MarkDone(id)
		case "4":
			fmt.Println("👋 Keluar dari program...")
			return
		default:
			fmt.Println("⚠️ Menu tidak valid!")
		}
	}
}
