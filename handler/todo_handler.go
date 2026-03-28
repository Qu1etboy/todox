package handler

import (
	"strconv"

	"github.com/fastwork/htmx-todo/model"
	"github.com/fastwork/htmx-todo/service"
	"github.com/gofiber/fiber/v2"
)

type TodoItemData struct {
	Todo    model.Todo
	Editing bool
}

type TodoHandler struct {
	svc service.TodoService
}

func NewTodoHandler(svc service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

func (h *TodoHandler) Index(c *fiber.Ctx) error {
	todos, err := h.svc.GetAll(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return c.Render("index", fiber.Map{"Todos": todos})
}

func (h *TodoHandler) CreateTodo(c *fiber.Ctx) error {
	ctx := c.UserContext()
	title := c.FormValue("title")
	if _, err := h.svc.Create(ctx, title); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	todos, err := h.svc.GetAll(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return c.Render("partials/todo_list", fiber.Map{"Todos": todos})
}

func (h *TodoHandler) GetTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("invalid id")
	}
	todo, err := h.svc.GetByID(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString(err.Error())
	}
	return c.Render("partials/todo_item", TodoItemData{Todo: todo, Editing: false})
}

func (h *TodoHandler) EditTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("invalid id")
	}
	todo, err := h.svc.GetByID(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString(err.Error())
	}
	return c.Render("partials/todo_item", TodoItemData{Todo: todo, Editing: true})
}

func (h *TodoHandler) UpdateTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("invalid id")
	}
	title := c.FormValue("title")
	done := c.FormValue("done") == "on"
	todo, err := h.svc.Update(c.UserContext(), id, title, done)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	return c.Render("partials/todo_item", TodoItemData{Todo: todo, Editing: false})
}

func (h *TodoHandler) ToggleTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("invalid id")
	}
	todo, err := h.svc.ToggleDone(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString(err.Error())
	}
	return c.Render("partials/todo_item", TodoItemData{Todo: todo, Editing: false})
}

func (h *TodoHandler) DeleteTodo(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("invalid id")
	}
	if err := h.svc.Delete(c.UserContext(), id); err != nil {
		return c.Status(fiber.StatusNotFound).SendString(err.Error())
	}
	return c.Status(fiber.StatusOK).SendString("")
}
