package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCafeWhenOk - проверяет успешные сценарии работы сервера
// Функция из теории прошлого урока
func TestCafeWhenOk(t *testing.T) {
	// Подготавливаем запрос для Москвы без дополнительных параметров
	req := httptest.NewRequest(http.MethodGet, "/cafe?city=moscow", nil)
	resp := httptest.NewRecorder()

	// Вызываем обработчик
	mainHandle(resp, req)

	// Проверяем, что статус ответа 200 OK
	require.Equal(t, http.StatusOK, resp.Code, "Ожидали статус 200 OK")

	// Получаем тело ответа и убираем лишние пробелы и переносы строк
	body := strings.TrimSpace(resp.Body.String())

	// Разбиваем строку на слайс кафе
	cafes := strings.Split(body, ",")

	// Проверяем, что вернулись все кафе Москвы
	expectedCount := len(cafeList["moscow"])
	assert.Len(t, cafes, expectedCount, "Должны вернуться все кафе Москвы")

	// Проверяем, что вернулись именно те кафе, которые ожидаем
	assert.Contains(t, body, "Мир кофе", "В ответе должно быть кафе 'Мир кофе'")
	assert.Contains(t, body, "Сладкоежка", "В ответе должно быть кафе 'Сладкоежка'")
}

// TestCafeNegative - проверяет негативные сценарии (ошибки)
// Функция из самостоятельной работы прошлого урока
func TestCafeNegative(t *testing.T) {
	// Таблица тестов для негативных сценариев
	tests := []struct {
		name       string
		url        string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "Неизвестный город",
			url:        "/cafe?city=spb",
			wantStatus: http.StatusBadRequest,
			wantBody:   "unknown city",
		},
		{
			name:       "Пустой параметр city",
			url:        "/cafe",
			wantStatus: http.StatusBadRequest,
			wantBody:   "unknown city",
		},
		{
			name:       "Некорректное значение count (не число)",
			url:        "/cafe?city=moscow&count=abc",
			wantStatus: http.StatusBadRequest,
			wantBody:   "incorrect count",
		},
		{
			name:       "Отрицательное значение count",
			url:        "/cafe?city=moscow&count=-5",
			wantStatus: http.StatusBadRequest,
			wantBody:   "incorrect count", // Отрицательное значение тоже должно вызывать ошибку
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем запрос
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			resp := httptest.NewRecorder()

			// Вызываем обработчик
			mainHandle(resp, req)

			// Проверяем статус код
			require.Equal(t, tt.wantStatus, resp.Code, "Неверный статус код")

			// Проверяем тело ответа
			body := strings.TrimSpace(resp.Body.String())
			assert.Contains(t, body, tt.wantBody, "Неверное сообщение об ошибке")
		})
	}
}

// TestCafeCount - проверяет работу сервера при разных значениях параметра count
func TestCafeCount(t *testing.T) {
	// Получаем общее количество кафе в Москве для проверок
	totalMoscowCafes := len(cafeList["moscow"])

	// Таблица тестов с разными значениями count
	requests := []struct {
		name      string
		count     string // передаваемое значение count
		expected  int    // ожидаемое количество кафе в ответе
		checkFunc func(t *testing.T, response *httptest.ResponseRecorder, expected int)
	}{
		{
			name:     "count = 0 - не возвращается ни одного кафе",
			count:    "0",
			expected: 0,
			checkFunc: func(t *testing.T, response *httptest.ResponseRecorder, expected int) {
				body := strings.TrimSpace(response.Body.String())
				// При count=0 тело ответа должно быть пустым
				assert.Empty(t, body, "При count=0 тело ответа должно быть пустым")
			},
		},
		{
			name:     "count = 1 - возвращается одно кафе",
			count:    "1",
			expected: 1,
			checkFunc: func(t *testing.T, response *httptest.ResponseRecorder, expected int) {
				body := strings.TrimSpace(response.Body.String())
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, expected, "Должно вернуться ровно одно кафе")
			},
		},
		{
			name:     "count = 2 - возвращается два кафе",
			count:    "2",
			expected: 2,
			checkFunc: func(t *testing.T, response *httptest.ResponseRecorder, expected int) {
				body := strings.TrimSpace(response.Body.String())
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, expected, "Должно вернуться ровно два кафе")
			},
		},
		{
			name:     "count = 100 - возвращается минимум из общего количества кафе и 100",
			count:    "100",
			expected: totalMoscowCafes,
			checkFunc: func(t *testing.T, response *httptest.ResponseRecorder, expected int) {
				body := strings.TrimSpace(response.Body.String())
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, expected, "Должны вернуться все кафе, так как их меньше 100")
			},
		},
		{
			name:     "count не указан - возвращаются все кафе",
			count:    "",
			expected: totalMoscowCafes,
			checkFunc: func(t *testing.T, response *httptest.ResponseRecorder, expected int) {
				body := strings.TrimSpace(response.Body.String())
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, expected, "Должны вернуться все кафе при неуказанном count")
			},
		},
	}

	// Запускаем все тесты из таблицы
	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			// Формируем URL в зависимости от наличия count
			url := "/cafe?city=moscow"
			if tc.count != "" {
				url += "&count=" + tc.count
			}

			// Создаем запрос и получаем ответ
			req := httptest.NewRequest(http.MethodGet, url, nil)
			resp := httptest.NewRecorder()

			// Вызываем обработчик
			mainHandle(resp, req)

			// Проверяем статус код - используем require для остановки теста при ошибке
			require.Equal(t, http.StatusOK, resp.Code, "Статус код должен быть 200 OK")

			// Выполняем специфичную для теста проверку
			tc.checkFunc(t, resp, tc.expected)
		})
	}
}

// TestCafeSearch - проверяет результат поиска кафе по указанной подстроке в параметре search
func TestCafeSearch(t *testing.T) {
	// Таблица тестов с разными поисковыми запросами
	requests := []struct {
		name        string
		search      string // передаваемое значение search
		expected    int    // ожидаемое количество кафе в ответе
		checkSearch bool   // нужно ли проверять наличие подстроки в названиях
	}{
		{
			name:        "search=фасоль — не возвращается ни одного кафе",
			search:      "фасоль",
			expected:    0,
			checkSearch: false,
		},
		{
			name:        "search=кофе — возвращается два кафе",
			search:      "кофе",
			expected:    2,
			checkSearch: true,
		},
		{
			name:        "search=вилка — возвращается одно кафе",
			search:      "вилка",
			expected:    1,
			checkSearch: true,
		},
		{
			name:        "search с другим регистром (КОФЕ) — поиск без учета регистра",
			search:      "КОФЕ",
			expected:    2,
			checkSearch: true,
		},
		{
			name:        "search с разным регистром (Вилка) — поиск без учета регистра",
			search:      "Вилка",
			expected:    1,
			checkSearch: true,
		},
		{
			name:        "search пустая строка — возвращаются все кафе",
			search:      "",
			expected:    len(cafeList["moscow"]),
			checkSearch: false,
		},
	}

	// Запускаем все тесты из таблицы
	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			// Формируем URL с параметрами city=moscow и search
			url := "/cafe?city=moscow&search=" + tc.search
			req := httptest.NewRequest(http.MethodGet, url, nil)
			resp := httptest.NewRecorder()

			// Вызываем обработчик
			mainHandle(resp, req)

			// Проверяем статус код
			require.Equal(t, http.StatusOK, resp.Code, "Статус код должен быть 200 OK")

			// Получаем тело ответа и убираем лишние пробелы
			body := strings.TrimSpace(resp.Body.String())

			// Проверяем случай, когда не должно быть результатов
			if tc.expected == 0 {
				assert.Empty(t, body, "При поиске '%s' тело ответа должно быть пустым", tc.search)
				return
			}

			// Разбиваем ответ на слайс кафе
			cafes := strings.Split(body, ",")
			assert.Len(t, cafes, tc.expected, "Неверное количество кафе для поиска '%s'", tc.search)

			// Если нужно проверить наличие подстроки в названиях
			if tc.checkSearch && tc.search != "" {
				searchLower := strings.ToLower(tc.search)
				for _, cafe := range cafes {
					assert.Contains(t,
						strings.ToLower(cafe),
						searchLower,
						"Кафе '%s' должно содержать поисковую строку '%s' (без учета регистра)",
						cafe, tc.search)
				}
			}
		})
	}
}
