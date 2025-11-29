package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}

	handler := http.HandlerFunc(mainHandle)

	for city, cafes := range cafeList {
		totalCafes := len(cafes)
		requests := []struct {
			count int
			want  int
		}{
			{0, 0},
			{1, 1},
			{2, 2},
			{100, min(100, totalCafes)},
		}

		for _, v := range requests {
			// подтест
			t.Run(fmt.Sprintf("city=%s_count=%d", city, v.count), func(t *testing.T) {

				url := fmt.Sprintf("/cafe?city=%s&count=%d", city, v.count)

				resp := httptest.NewRecorder()
				req := httptest.NewRequest("GET", url, nil)

				handler.ServeHTTP(resp, req)

				require.Equal(t, http.StatusOK, resp.Code, "Для города %s и count=%d статус должен быть 200", city, v.count)

				// проверяем количество кафе
				if v.want == 0 {
					// проверяем пустую строку для count=0
					assert.Empty(t, resp.Body.String(), "Для города %s и count=0 должен быть пустой ответ")
				} else {
					cafes := strings.Split(resp.Body.String(), ",")
					assert.Len(t, cafes, v.want, "Для города %s и count=%d должно вернуться %d кафе", city, v.count, v.want)
				}
			})
		}
	}

}

func TestCafeSearch(t *testing.T) {

	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0}, // не возвращается ни одного кафе
		{"кофе", 2},   // возвращается два кафе
		{"вилка", 1},  // возвращается одно кафе
	}

	for _, v := range requests {

		t.Run(fmt.Sprintf("search=%s", v.search), func(t *testing.T) {

			url := fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search)

			resp := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(resp, req)

			require.Equal(t, http.StatusOK, resp.Code, "Для search='%s' статус должен быть 200", v.search)

			answer := resp.Body.String()

			if v.wantCount == 0 {
				assert.Empty(t, answer, "Для search='%s' должен быть пустой ответ", v.search)
			} else {
				cafes := strings.Split(answer, ",")
				assert.Len(t, cafes, v.wantCount,
					"Для search='%s' должно вернуться %d кафе, получено %d",
					v.search, v.wantCount, len(cafes))

				searchLower := strings.ToLower(v.search)
				for _, cafe := range cafes {
					cafeLower := strings.ToLower(cafe)
					assert.True(t, strings.Contains(cafeLower, searchLower), "Кафе '%s' должно содержать строку '%s'", cafe, v.search)
				}
			}
		})
	}

}
