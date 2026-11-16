# Go: база по стандартной библиотеке для первого проекта

Цель: хватит, чтобы написать небольшой REST API. Всё остальное подтянется по ходу.

## Главная идея

Хендлер принимает запрос, читает JSON, что-то делает, пишет JSON в ответ и логирует. За это отвечают четыре пакета:

| Пакет | Зачем |
|---|---|
| `net/http` | сервер, роуты, хендлеры |
| `encoding/json` | JSON <-> структуры |
| `log/slog` | логи |
| `testing` | тесты |

Два правила, на которых всё держится:
- Ошибки это значения: всегда пиши `if err != nil { ... }`.
- Интерфейсы маленькие: `io.Reader`, `io.Writer`, `http.Handler`. Тело запроса это `io.Reader`, ответ это `io.Writer`, поэтому JSON читается и пишется прямо в них.

## 1. encoding/json

```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email,omitempty"` // пропустить, если пусто
}
```

Что нужно запомнить:
- В JSON попадают только поля с заглавной буквы. Поле `name` останется пустым.
- Тег `json:"..."` задаёт имя поля в JSON. `omitempty` скрывает пустое значение, `json:"-"` скрывает поле полностью.
- Для HTTP используй `Decoder` и `Encoder`, а не `Marshal`/`Unmarshal`:

```go
// прочитать тело запроса
var u User
if err := json.NewDecoder(r.Body).Decode(&u); err != nil { /* 400 */ }

// записать ответ
json.NewEncoder(w).Encode(u)
```

- В `Decode` и `Unmarshal` всегда передавай указатель (`&u`).
- `nil`-срез превращается в `null`, а `[]T{}` в `[]`. Если фронтенд ждёт массив, инициализируй срез.

## 2. net/http

### Хендлер

Это функция с двумя параметрами:

```go
func getUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")   // параметр из пути
    // ...
}
```

- `r` это запрос: `r.Method`, `r.URL.Query().Get("page")`, `r.Body`, `r.Context()`.
- `w` это ответ: заголовки, статус, тело.

### Порядок записи ответа (важно)

1. `w.Header().Set(...)`
2. `w.WriteHeader(status)`
3. запись тела

Если записать тело раньше, статус уйдёт как 200, а заголовки изменить уже нельзя.

### Роутинг (Go 1.22+)

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", getUser)
mux.HandleFunc("POST /users", createUser)
```

Метод и параметры пути поддерживаются прямо в стандартном роутере, сторонняя библиотека для старта не нужна.

### Запуск сервера

```go
srv := &http.Server{
    Addr:              ":8080",
    Handler:           mux,
    ReadHeaderTimeout: 5 * time.Second,
}
log.Fatal(srv.ListenAndServe())
```

Не используй голый `http.ListenAndServe` в серьёзном проекте: у него нет таймаутов.

### Middleware

Функция, которая оборачивает хендлер:

```go
func logging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        next.ServeHTTP(w, r)
        slog.Info("request", "method", r.Method, "path", r.URL.Path)
    })
}
// Handler: logging(mux)
```

### Если вызываешь чужой API (клиент)

- `http.DefaultClient` не имеет таймаута. Создай свой: `&http.Client{Timeout: 10 * time.Second}`.
- Всегда делай `defer resp.Body.Close()`.

## 3. log/slog

Структурные логи: сообщение плюс пары «ключ, значение».

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

slog.Info("user created", "id", 42)
slog.Error("db failed", "err", err)
```

- Handler определяет формат. `NewTextHandler` удобен локально, `NewJSONHandler` для продакшена.
- Уровни: `Debug`, `Info`, `Warn`, `Error`.
- Аргументы идут парами. Нечётное число даст `!BADKEY`, `go vet` это ловит.
- Не логируй пароли и токены.

## 4. testing (без сторонних библиотек)

Файл `xxx_test.go`, функция `TestXxx`:

```go
func TestSum(t *testing.T) {
    got := Sum(2, 3)
    if got != 5 {
        t.Errorf("Sum(2,3) = %d, want 5", got)
    }
}
```

- Запуск: `go test ./...`, подробнее `-v`, один тест `-run TestSum`.
- `t.Errorf` помечает тест проваленным и продолжает, `t.Fatalf` останавливает сразу.
- Для проверки хендлеров есть `net/http/httptest`:

```go
req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
rec := httptest.NewRecorder()
getUser(rec, req)
// rec.Code, rec.Body
```

- Типичный стиль: table-driven тесты (срез случаев и цикл с `t.Run`).

## 5. Минимальный рабочий пример

```go
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode", "err", err)
	}
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	u.ID = 1 // потом здесь будет запись в БД
	writeJSON(w, http.StatusCreated, u)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	slog.Info("get user", "id", r.PathValue("id"))
	writeJSON(w, http.StatusOK, User{ID: 1, Name: "Vitalik"})
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("POST /users", createUser)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
```

Проверка:

```bash
go run .
curl -X POST localhost:8080/users -d '{"name":"Test"}'
curl localhost:8080/users/1
```

## 6. Частые ошибки новичков

1. Поля структуры со строчной буквы, из-за чего JSON пустой.
2. Не передан указатель в `Decode`.
3. `WriteHeader` после записи тела.
4. Игнорирование ошибок от `Decode` и `Encode`.
5. Нет `defer resp.Body.Close()` при запросах к чужому API.
6. HTTP-клиент без таймаута.

## 7. План на первый проект

1. Повтори пример выше и запусти его.
2. Добавь свою структуру и CRUD-эндпоинты в памяти (map или срез).
3. Добавь middleware с логированием.
4. Напиши 1-2 теста через `httptest`.
5. Только потом подключай БД (`database/sql`) и изучай `context` и `errors`.
