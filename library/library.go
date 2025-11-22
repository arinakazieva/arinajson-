package library

// Library представляет библиотеку с книгами и читателями
type Library struct {
	Books   []Book   `json:"books"`
	Readers []Reader `json:"readers"`
}

// New создает новую пустую библиотеку
func New() *Library {
	return &Library{
		Books:   make([]Book, 0),
		Readers: make([]Reader, 0),
	}
}

// Book представляет книгу в библиотеке
type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Year     int    `json:"year"`
	Borrower string `json:"borrower,omitempty"`
}

// Reader представляет читателя библиотеки
type Reader struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
