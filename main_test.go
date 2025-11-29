package main

import (
	"fmt"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
		city  string
	}{
		{count: 0, want: 0, city: "moscow"},
		{count: 1, want: 1, city: "moscow"},
		{count: 2, want: 2, city: "moscow"},
		{count: 100, want: len(cafeList["moscow"]), city: "moscow"},
		{count: 0, want: 0, city: "tula"},
		{count: 1, want: 1, city: "tula"},
		{count: 2, want: 2, city: "tula"},
		{count: 100, want: len(cafeList["tula"]), city: "tula"},
	}

	for _, tt := range requests {
		t.Run(fmt.Sprintf("count_%d_city_%s", tt.count, tt.city), func(t *testing.T) {
			req, err := http.NewRequest("GET", "/cafe", nil)
			require.NoError(t, err)

			q := req.URL.Query()
			q.Add("count", strconv.Itoa(tt.count))
			q.Add("city", tt.city)
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)

			handler.ServeHTTP(rr, req)

			// Проверяем что запрос выполнен успешно
			require.Equal(t, http.StatusOK, rr.Code, "статус код должен быть 200 OK")

			responseBody := strings.TrimSpace(rr.Body.String())

			// Для count=0 проверяем что ответ абсолютно пустой
			if tt.count == 0 {
				require.Empty(t, responseBody, "при count=0 ответ должен быть пустым")
				return
			}

			// Для count>0 разбиваем на кафе и проверяем количество
			var cafes []string
			if responseBody != "" {
				cafes = strings.Split(responseBody, ",")
			}

			require.Equal(t, tt.want, len(cafes),
				"количество возвращенных кафе должно соответствовать ожидаемому")
		})
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tt := range requests {
		t.Run(fmt.Sprintf("search_%s", tt.search), func(t *testing.T) {
			req, err := http.NewRequest("GET", "/cafe", nil)
			require.NoError(t, err)

			q := req.URL.Query()
			q.Add("search", tt.search)
			q.Add("city", "moscow")
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)

			handler.ServeHTTP(rr, req)

			// Проверяем что запрос выполнен успешно
			require.Equal(t, http.StatusOK, rr.Code)

			responseBody := strings.TrimSpace(rr.Body.String())

			// Если ожидаем 0 кафе, проверяем что ответ пустой
			if tt.wantCount == 0 {
				require.Empty(t, responseBody)
				return
			}

			// Правильная обработка пустой строки перед Split
			var cafes []string
			if responseBody != "" {
				cafes = strings.Split(responseBody, ",")
			}

			// Проверяем количество найденных кафе
			require.Equal(t, tt.wantCount, len(cafes))

			// Проверяем что каждое кафе содержит искомую строку (без учета регистра)
			searchLower := strings.ToLower(tt.search)
			for _, cafe := range cafes {
				cafeLower := strings.ToLower(strings.TrimSpace(cafe))
				require.True(t, strings.Contains(cafeLower, searchLower))
			}
		})
	}
}
