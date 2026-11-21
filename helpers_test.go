package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// do отправляет запрос в роутер и возвращает записанный ответ.
// Роутер строится заново в каждом тесте, значит, тесты не зависят друг от друга.
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper() // при падении ошибка будет указывать на строку теста, а не сюда
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
