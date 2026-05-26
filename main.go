go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    http.HandleFunc("/", homePage)
    http.HandleFunc("/about", aboutPage)
    http.HandleFunc("/hash", hashHandler)
    
    fmt.Println("Сервер запущен на порту 8080")
    http.ListenAndServe(":8080", nil)
}

func homePage(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, `<h1>Добро пожаловать!</h1><p>Главная страница</p>`)
}

func aboutPage(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, `<h1>О нас</h1><p>Веб-приложение на Go</p>`)
}

func hashHandler(w http.ResponseWriter, r *http.Request) {
    password := "secret123"
    hashed, _ := HashPassword(password)
    fmt.Fprintf(w, "Пароль: %s\nХеш: %s\nПроверка: %v", 
        password, hashed, CheckPassword(hashed, password))
}

