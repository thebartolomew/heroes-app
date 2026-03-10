package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

// Наша анкета (как Player, только для галереи)
type Character struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Powerstats struct {
		Intelligence int `json:"intelligence"`
		Strength     int `json:"strength"`
		Speed        int `json:"speed"`
	} `json:"powerstats"`
	Images struct {
		Sm string `json:"sm"` // Маленькая картинка
		Lg string `json:"lg"` // Большая картинка
	} `json:"images"`
}

func getHero(id string) (*Character, error) {
	// Новый URL (без токена, напрямую к базе на GitHub)
	url := fmt.Sprintf("https://cdn.jsdelivr.net/gh/akabab/superhero-api@0.3.0/api/id/%s.json", id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Герой не найден")
	}

	var hero Character
	if err := json.NewDecoder(resp.Body).Decode(&hero); err != nil {
		return nil, err
	}
	return &hero, nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	ids := []string{"644", "70", "720", "263", "491", "564"}

	var league []Character

	for _, id := range ids {
		hero, err := getHero(id)
		if err == nil {
			league = append(league, *hero)
		}
		fmt.Println("Ссылка на картинку:", hero.Images.Lg)
	}

	// 1. Пытаемся прочитать шаблон
	tmpl, err := template.ParseFiles("./anime gallery/index.html")
	if err != nil {
		// Если файла нет, мы не паникуем, а пишем ошибку в браузере
		http.Error(w, "Не удалось найти шаблон index.html: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Пытаемся заполнить шаблон данными
	err = tmpl.Execute(w, league)
	if err != nil {
		http.Error(w, "Ошибка при заполнении шаблона: "+err.Error(), http.StatusInternalServerError)
	}
}
func main() {
	// Раздача статики
	fs := http.FileServer(http.Dir("./anime gallery"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Главная страница со списком всех героев
	http.HandleFunc("/", handler)

	// НОВАЯ СТРАНИЦА: Детальная информация о герое
	http.HandleFunc("/hero/", func(w http.ResponseWriter, r *http.Request) {

		// r.URL.Path — это строка типа "/hero/644"
		// Нам нужно отрезать "/hero/" (это 6 символов), чтобы получить "644"
		id := r.URL.Path[len("/hero/"):]

		if id == "" {
			http.Error(w, "ID героя не указан", http.StatusBadRequest)
			return
		}

		// Вызываем твою функцию получения героя
		hero, err := getHero(id)
		if err != nil {
			http.Error(w, "Герой не найден", http.StatusNotFound)
			return
		}

		// Парсим новый шаблон для деталей
		tmpl, err := template.ParseFiles("./anime gallery/details.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Отправляем данные одного героя в шаблон
		tmpl.Execute(w, hero)
	})

	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
