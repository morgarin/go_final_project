package server

import (
	"log"
	"net/http"

	"go_final_project/pkg/api"
)

// StartServer запускает сервер с обработчиками запросов
func StartServer() {
	webDir := "./web" // Директория с файлами фронта

	// Api эндпоинты
	api.Init()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path
		if urlPath == "/" {
			urlPath = "/index.html"
		}
		pathToFile := webDir + urlPath
		// log.Println("По запросу", urlPath, "возвращен файл", pathToFile) ставил эту строку для отладки,
		// забыл убрать
		http.ServeFile(w, r, pathToFile)
	})

	// Запуск сервера
	port := "7540"
	log.Println("Запускаем сервер на порту:", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
	// Насколько я понял, логика в том, что log.Fatal дает еще os.Exit и поэтому от else смысла нет
	log.Println("Сервер запущен на порту", port)
}
