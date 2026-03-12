package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Pin описывает структуру данных, которую будет ждать твой фронтенд
type Pin struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	ImageURL string `json:"image_url"`
}

func main() {
	// Создаем ручку для получения списка пинов
	http.HandleFunc("/api/pins", func(w http.ResponseWriter, r *http.Request) {
		// Решаем проблему CORS: разрешаем Next.js (который будет на порту 3000) делать запросы сюда
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		// Хардкодим наши мок-данные для верстки
		// Используем сервис picsum для генерации картинок разной высоты, что идеально для Masonry
		pins := []Pin{
			{ID: "1", Title: "Мрачный концепт-арт в стиле Alan Wake 2", ImageURL: "https://i.pinimg.com/236x/7d/87/80/7d87805923c6d3bbbf474e145d12dc8e.jpg"},
			{ID: "2", Title: "Evangelion Unit-01", ImageURL: "https://i.pinimg.com/236x/83/85/64/8385641824b4fc71944f6b214ed7ae32.jpg"},
			{ID: "3", Title: "Vampire Hunter D - Иллюстрация", ImageURL: "https://i.pinimg.com/236x/27/0e/fa/270efab6da8896f2de7a4e763e458afb.jpg"},
			{ID: "4", Title: "Студийные Hi-Fi наушники", ImageURL: "https://i.pinimg.com/236x/98/6f/71/986f712b1aa8238d9b7591b27f93f5d6.jpg"},
			{ID: "5", Title: "Архитектура микросервисов на Go", ImageURL: "https://i.pinimg.com/236x/27/9b/58/279b58479a31b5f35a64edc223cf5b63.jpg"},
			{ID: "6", Title: "Неоновый Токио", ImageURL: "https://i.pinimg.com/236x/35/7b/a1/357ba100f99b1f1b3b6370b907135ac4.jpg"},
		}

		// Превращаем структуру Go в JSON и отправляем клиенту
		json.NewEncoder(w).Encode(pins)
	})

	log.Println("Заглушка API запущена на http://localhost:8080")
	// Запускаем сервер на порту 8080
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Ошибка при запуске сервера:", err)
	}
}
