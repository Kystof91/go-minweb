# go-minweb

**Minimal web layer for Go** — routing, middleware, request context, JSON validation. Built on `net/http` only, no extra dependencies.  
**Минимальный веб-слой для Go** — роутинг, middleware, контекст запроса, валидация JSON. Только `net/http`, без сторонних зависимостей.

Search: `golang minimal web`, `go minweb`, `go-minweb`.

---

- [English](#english)
- [Русский](#русский)

---

## English

### What this is

go-minweb is a small library to run an HTTP server in Go without a full framework. You get: routes by method and path, path params like `/users/:id`, middleware chains (logging, timeouts, recovery), a shared request context (request ID, user, custom values), and validation of JSON bodies via struct tags. Everything sits on top of the standard library.

### Install

```bash
go get github.com/Kystof91/go-minweb
```

Go 1.21 or later.

### Use it in 4 steps

**1. Create a project**

```bash
mkdir myapi && cd myapi
go mod init myapi
```

**2. Add the dependency**

```bash
go get github.com/Kystof91/go-minweb
```

**3. Add `main.go`**

```go
package main

import (
	"net/http"
	"github.com/Kystof91/go-minweb"
)

func main() {
	r := web.NewRouter()
	r.Use(web.RequestIDMiddleware, web.Logger, web.Recoverer)

	r.GetFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK. Request ID: " + web.RequestID(r.Context())))
	})

	http.ListenAndServe(":8080", r)
}
```

**4. Run**

```bash
go run .
```

Then open http://localhost:8080/ or run `curl http://localhost:8080/`.

### Routing

- `r.GetFunc("/path", handler)`, `r.PostFunc("/path", handler)` — same idea for Put, Delete, Patch. Handler is `func(w http.ResponseWriter, r *http.Request)`.
- Path params: put `:name` in the path, read with `web.Param(r, "name")`.

Example:

```go
r.GetFunc("/users/:id", func(w http.ResponseWriter, r *http.Request) {
	id := web.Param(r, "id")
	w.Write([]byte("User " + id))
})
```

For a common prefix, use `Route`:

```go
r.Route("/api", func(r *web.Router) {
	r.GetFunc("/ping", ...)
	r.GetFunc("/users/:id", getUser)
})
```

So `/api/ping` and `/api/users/1` are handled there.

Routes are matched in the order you register them. Put fixed paths (e.g. `/users/me`) before parametric ones (e.g. `/users/:id`), or the param route will take the request.

### Middleware

Call `r.Use(middleware1, middleware2)`. Order is the order they run before your handler.

Included: `RequestIDMiddleware` (adds request ID to context and header), `Logger`, `Recoverer` (catch panic, return 500), `Timeout(d)` (cancel after d). For no timeout use `Timeout(0)`.

Your own middleware: `func(next http.Handler) http.Handler`; call `next.ServeHTTP(w, r)` when you want to run the rest of the chain.

### Request context

- Request ID: `web.RequestID(r.Context())` (set by `RequestIDMiddleware`).
- User: `web.SetUser(ctx, user)` in your auth middleware, `web.UserFromContext(r.Context())` in handlers. Your user type must have `ID() string`.
- Custom data: `web.SetValues(ctx, web.Values{"key": value})`, then `web.GetValue(ctx, "key")`.

### Validation

Define a struct with a `web` tag and use `BindJSON`:

```go
type CreateUserInput struct {
	Name  string `json:"name" web:"required,maxlen=100"`
	Email string `json:"email" web:"required,maxlen=255"`
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var in CreateUserInput
	if err := web.BindJSON(r, &in); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	// in is filled and validated
}
```

Rules in `web` tag: `required`, `min=N`, `max=N`, `minlen=N`, `maxlen=N`.

### Run the example

From the repo root:

```bash
go run ./cmd/example
```

Then try:

```bash
curl http://localhost:8080/
curl http://localhost:8080/users
curl http://localhost:8080/users/1
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice","email":"alice@example.com"}'
```

Example code: [cmd/example/main.go](cmd/example/main.go).

### Tests

From the repo root: `go test ./...`

### Repo layout

```
go-minweb/
├── go.mod
├── doc.go
├── context.go
├── middleware.go
├── router.go
├── router_test.go
├── validate.go
├── validate_test.go
└── cmd/example/
    └── main.go
```

The router implements `http.Handler`. Any `net/http`-compatible middleware works.

### License

MIT. See [LICENSE](LICENSE). You can remove the file if you prefer no license (then default is all rights reserved).

---

## Русский

### Что это

go-minweb — небольшая библиотека для запуска HTTP-сервера на Go без полноценного фреймворка. Есть: маршруты по методу и пути, параметры в пути вида `/users/:id`, цепочки middleware (логи, таймауты, recovery), общий контекст запроса (request ID, пользователь, свои значения) и проверка JSON по тегам структур. Всё поверх стандартной библиотеки.

### Установка

```bash
go get github.com/Kystof91/go-minweb
```

Нужен Go 1.21 или новее.

### Как использовать за 4 шага

**1. Создать проект**

```bash
mkdir myapi && cd myapi
go mod init myapi
```

**2. Подключить библиотеку**

```bash
go get github.com/Kystof91/go-minweb
```

**3. Создать `main.go`**

```go
package main

import (
	"net/http"
	"github.com/Kystof91/go-minweb"
)

func main() {
	r := web.NewRouter()
	r.Use(web.RequestIDMiddleware, web.Logger, web.Recoverer)

	r.GetFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK. Request ID: " + web.RequestID(r.Context())))
	})

	http.ListenAndServe(":8080", r)
}
```

**4. Запустить**

```bash
go run .
```

Дальше открыть http://localhost:8080/ или выполнить `curl http://localhost:8080/`.

### Роутинг

- `r.GetFunc("/path", handler)`, `r.PostFunc("/path", handler)` — по тому же принципу Put, Delete, Patch. Обработчик — функция `func(w http.ResponseWriter, r *http.Request)`.
- Параметры в пути: в пути пишете `:имя`, в коде читаете `web.Param(r, "имя")`.

Пример:

```go
r.GetFunc("/users/:id", func(w http.ResponseWriter, r *http.Request) {
	id := web.Param(r, "id")
	w.Write([]byte("User " + id))
})
```

Общий префикс — через `Route`:

```go
r.Route("/api", func(r *web.Router) {
	r.GetFunc("/ping", ...)
	r.GetFunc("/users/:id", getUser)
})
```

Обрабатываются `/api/ping` и `/api/users/1`.

Маршруты проверяются в порядке регистрации. Фиксированные пути (например `/users/me`) регистрируйте выше параметрических (`/users/:id`), иначе запрос заберёт параметрический маршрут.

### Middleware

Пишете `r.Use(middleware1, middleware2)`. Порядок вызова — как перечислено, до вашего обработчика.

Есть готовые: `RequestIDMiddleware` (добавляет ID запроса в контекст и заголовок), `Logger`, `Recoverer` (ловит panic, отдаёт 500), `Timeout(d)` (отмена после d). Чтобы таймаут не ставить — `Timeout(0)`.

Свой middleware — функция `func(next http.Handler) http.Handler`; когда нужно продолжить цепочку, вызываете `next.ServeHTTP(w, r)`.

### Контекст запроса

- Request ID: `web.RequestID(r.Context())` (заполняется `RequestIDMiddleware`).
- Пользователь: в своём auth-middleware делаете `web.SetUser(ctx, user)`, в обработчике — `web.UserFromContext(r.Context())`. Тип пользователя должен иметь метод `ID() string`.
- Свои данные: `web.SetValues(ctx, web.Values{"key": value})`, потом `web.GetValue(ctx, "key")`.

### Валидация

Описываете структуру с тегом `web` и вызываете `BindJSON`:

```go
type CreateUserInput struct {
	Name  string `json:"name" web:"required,maxlen=100"`
	Email string `json:"email" web:"required,maxlen=255"`
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var in CreateUserInput
	if err := web.BindJSON(r, &in); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	// in заполнен и провалидирован
}
```

Правила в теге `web`: `required`, `min=N`, `max=N`, `minlen=N`, `maxlen=N`.

### Запуск примера

Из корня репозитория:

```bash
go run ./cmd/example
```

Проверка:

```bash
curl http://localhost:8080/
curl http://localhost:8080/users
curl http://localhost:8080/users/1
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice","email":"alice@example.com"}'
```

Код примера: [cmd/example/main.go](cmd/example/main.go).

### Тесты

Из корня репозитория: `go test ./...`

### Структура репозитория

```
go-minweb/
├── go.mod
├── doc.go
├── context.go
├── middleware.go
├── router.go
├── router_test.go
├── validate.go
├── validate_test.go
└── cmd/example/
    └── main.go
```

Роутер реализует `http.Handler`. Подойдёт любой middleware, совместимый с `net/http`.

### Лицензия

MIT. Текст в [LICENSE](LICENSE). Файл можно удалить — тогда по умолчанию все права остаются у автора.
