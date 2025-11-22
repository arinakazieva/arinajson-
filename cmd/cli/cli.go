package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"arinajson/library"
	"arinajson/storage"
)

// Run запускает интерактивный режим
func Run(lib *library.Library, dbFile string) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		showMenu()
		choice := getChoice(scanner)

		if choice == 0 {
			fmt.Println("Сохранение данных и выход.")
			if err := storage.SaveLibraryToJSON(dbFile, lib); err != nil {
				fmt.Println("Произошла ошибка сохранения библиотеки:", err)
			}
			return
		}

		// Обработка других пунктов меню
		switch choice {
		case 1:
			addBook(lib, scanner)
		case 2:
			listBooks(lib)
		case 3:
			addReader(lib, scanner)
		case 4:
			listReaders(lib)
		default:
			fmt.Println("Неверный выбор")
		}
	}
}

func addBook(lib *library.Library, scanner *bufio.Scanner) {
	var book library.Book

	fmt.Print("Введите ID книги: ")
	if scanner.Scan() {
		book.ID = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Введите название книги: ")
	if scanner.Scan() {
		book.Title = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Введите автора книги: ")
	if scanner.Scan() {
		book.Author = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Введите год издания: ")
	if scanner.Scan() {
		yearStr := strings.TrimSpace(scanner.Text())
		year, err := strconv.Atoi(yearStr)
		if err != nil {
			fmt.Println("Ошибка: год должен быть числом")
			return
		}
		book.Year = year
	}

	lib.Books = append(lib.Books, book)
	fmt.Println("Книга добавлена успешно!")
}

func listBooks(lib *library.Library) {
	if len(lib.Books) == 0 {
		fmt.Println("В библиотеке нет книг")
		return
	}

	fmt.Println("\nСписок книг:")
	for i, book := range lib.Books {
		fmt.Printf("%d. %s - %s (%d) [ID: %s]\n", i+1, book.Title, book.Author, book.Year, book.ID)
	}
}

func addReader(lib *library.Library, scanner *bufio.Scanner) {
	var reader library.Reader

	fmt.Print("Введите ID читателя: ")
	if scanner.Scan() {
		reader.ID = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Введите имя читателя: ")
	if scanner.Scan() {
		reader.Name = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Введите email читателя: ")
	if scanner.Scan() {
		reader.Email = strings.TrimSpace(scanner.Text())
	}

	lib.Readers = append(lib.Readers, reader)
	fmt.Println("Читатель добавлен успешно!")
}

func listReaders(lib *library.Library) {
	if len(lib.Readers) == 0 {
		fmt.Println("В библиотеке нет читателей")
		return
	}

	fmt.Println("\nСписок читателей:")
	for i, reader := range lib.Readers {
		fmt.Printf("%d. %s (%s) [ID: %s]\n", i+1, reader.Name, reader.Email, reader.ID)
	}
}

func showMenu() {
	fmt.Println("\n=== Библиотека ===")
	fmt.Println("1. Добавить книгу")
	fmt.Println("2. Показать все книги")
	fmt.Println("3. Добавить читателя")
	fmt.Println("4. Показать всех читателей")
	fmt.Println("0. Выход")
	fmt.Print("Выберите действие: ")
}

func getChoice(scanner *bufio.Scanner) int {
	if scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		choice, err := strconv.Atoi(input)
		if err != nil {
			return -1
		}
		return choice
	}
	return -1
}
