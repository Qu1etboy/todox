package main

import (
	"fmt"
	"log"

	"github.com/fastwork/htmx-todo/handler"
	"github.com/fastwork/htmx-todo/repository"
	"github.com/fastwork/htmx-todo/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {
	engine := html.New("./view", ".html")
	engine.AddFunc("dict", func(values ...interface{}) (map[string]interface{}, error) {
		if len(values)%2 != 0 {
			return nil, fmt.Errorf("dict requires an even number of arguments")
		}
		d := make(map[string]interface{}, len(values)/2)
		for i := 0; i < len(values); i += 2 {
			key, ok := values[i].(string)
			if !ok {
				return nil, fmt.Errorf("dict keys must be strings")
			}
			d[key] = values[i+1]
		}
		return d, nil
	})

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	repo := repository.NewInMemoryTodoRepository()
	svc := service.NewTodoService(repo)
	h := handler.NewTodoHandler(svc)

	app.Get("/", h.Index)
	app.Post("/todos", h.CreateTodo)
	app.Get("/todos/:id", h.GetTodo)
	app.Get("/todos/:id/edit", h.EditTodo)
	app.Put("/todos/:id", h.UpdateTodo)
	app.Patch("/todos/:id/toggle", h.ToggleTodo)
	app.Delete("/todos/:id", h.DeleteTodo)

	log.Fatal(app.Listen(":3000"))
}
