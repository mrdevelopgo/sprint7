package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
)

var cafeList = map[string][]string{
	"moscow": {"Мир кофе", "Сладкоежка", "Кофе и завтраки", "Сытый студент", "Ложка и вилка"},
	"tula":   {"Пир и мир", "Красиво есть не запретишь", "Поздний завтрак"},
}

func mainHandle(w http.ResponseWriter, req *http.Request) {
	// Получаем город из запроса
	city := req.FormValue("city")
	cafe, ok := cafeList[city]
	if !ok {
		http.Error(w, "unknown city", http.StatusBadRequest)
		return
	}

	// Обрабатываем параметр count
	count := 25 // значение по умолчанию
	countStr := req.FormValue("count")
	if countStr != "" {
		var err error
		count, err = strconv.Atoi(countStr)
		if err != nil {
			http.Error(w, "incorrect count", http.StatusBadRequest)
			return
		}
		// ВАЖНО: проверяем, что count не отрицательный
		if count < 0 {
			http.Error(w, "incorrect count", http.StatusBadRequest)
			return
		}
	}

	// Обрабатываем поиск, если он есть
	if search := req.FormValue("search"); search != "" {
		var found []string
		searchLower := strings.ToLower(search)

		for _, v := range cafe {
			if strings.Contains(strings.ToLower(v), searchLower) {
				found = append(found, v)
			}
		}
		cafe = found
	}

	// Ограничиваем количество возвращаемых кафе
	if count > len(cafe) {
		count = len(cafe)
	}

	// Безопасно формируем ответ (count теперь точно не отрицательный)
	answer := strings.Join(cafe[:count], ",")
	io.WriteString(w, answer)
}

func main() {
	http.HandleFunc(`/cafe`, mainHandle)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
