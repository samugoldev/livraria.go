package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Estrutura do livro
type Book struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Author string  `json:"author"`
	Price  float64 `json:"price"`
}

// Lista de livros
var bookList []Book

// Próximo ID
var nextID = 1

func main() {

	http.HandleFunc("/books", booksHandler)
	http.HandleFunc("/books/", bookHandler)

	fmt.Println("Servidor rodando em http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println(err)
	}
}

// GET /books
// POST /books
func booksHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(bookList)
		return
	}

	if r.Method == "POST" {

		var newBook Book

		err := json.NewDecoder(r.Body).Decode(&newBook)

		if err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}

		newBook.ID = nextID
		nextID++

		bookList = append(bookList, newBook)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(newBook)

		return
	}

	http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
}

// GET /books/1
// PUT /books/1
// DELETE /books/1
func bookHandler(w http.ResponseWriter, r *http.Request) {

	idTexto := strings.TrimPrefix(r.URL.Path, "/books/")

	id, err := strconv.Atoi(idTexto)

	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	// Buscar livro
	if r.Method == "GET" {

		for _, book := range bookList {

			if book.ID == id {

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(book)
				return
			}
		}

		http.Error(w, "Livro não encontrado", http.StatusNotFound)
		return
	}

	// Atualizar livro
	if r.Method == "PUT" {

		var updatedBook Book

		err := json.NewDecoder(r.Body).Decode(&updatedBook)

		if err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}

		for i := 0; i < len(bookList); i++ {

			if bookList[i].ID == id {

				updatedBook.ID = id
				bookList[i] = updatedBook

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(updatedBook)

				return
			}
		}

		http.Error(w, "Livro não encontrado", http.StatusNotFound)
		return
	}

	// Excluir livro
	if r.Method == "DELETE" {

		for i := 0; i < len(bookList); i++ {

			if bookList[i].ID == id {

				bookList = append(bookList[:i], bookList[i+1:]...)

				fmt.Fprintln(w, "Livro removido com sucesso")
				return
			}
		}

		http.Error(w, "Livro não encontrado", http.StatusNotFound)
		return
	}

	http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
}
