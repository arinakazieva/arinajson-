package main

import (
	"fmt"
	"log"
	"os"

	"arinajson/cmd/cli"
	"arinajson/library"
	"arinajson/storage"
)

func main() {
	const dbFile = "books.json"

	myLibrary, err := storage.LoadLibraryFromJSON(dbFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Файл данных не найден, создана новая библиотека.")
			myLibrary = library.New()
		} else {
			log.Fatalf("Ошибка при загрузке библиотеки: %v", err)
		}
	} else {
		fmt.Println("Библиотека успешно загружена из файла.")
	}

	cli.Run(myLibrary, dbFile)
}
