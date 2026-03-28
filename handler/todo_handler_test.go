package handler_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fastwork/htmx-todo/handler"
	"github.com/fastwork/htmx-todo/repository"
	"github.com/fastwork/htmx-todo/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/stretchr/testify/suite"
)

// TodoHandlerSuite runs integration tests against a real Fiber app
// with a fresh in-memory repository for each test.
type TodoHandlerSuite struct {
	suite.Suite
	app *fiber.App
}

func (s *TodoHandlerSuite) SetupTest() {
	engine := html.New("../view", ".html")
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

	s.app = app
}

func TestTodoHandlerSuite(t *testing.T) {
	suite.Run(t, new(TodoHandlerSuite))
}

// --- helpers ---

func (s *TodoHandlerSuite) do(method, path, body string) *http.Response {
	var reqBody io.Reader
	req := httptest.NewRequest(method, path, nil)
	if body != "" {
		reqBody = strings.NewReader(body)
		req = httptest.NewRequest(method, path, reqBody)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := s.app.Test(req)
	s.Require().NoError(err)
	return resp
}

func (s *TodoHandlerSuite) body(resp *http.Response) string {
	b, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	return string(b)
}

// --- Index ---

func (s *TodoHandlerSuite) TestIndex_ReturnsFullPage() {
	resp := s.do("GET", "/", "")

	s.Equal(http.StatusOK, resp.StatusCode)
	body := s.body(resp)
	s.Contains(body, "<title>todos</title>")
	s.Contains(body, `id="todo-list"`)
	s.Contains(body, `hx-post="/todos"`)
}

func (s *TodoHandlerSuite) TestIndex_ShowsSeedTodos() {
	resp := s.do("GET", "/", "")
	body := s.body(resp)

	s.Contains(body, "Read the HTMX documentation")
	s.Contains(body, "Build a todo app with Go") // + is HTML-escaped as &#43; in template output
	s.Contains(body, "Ship something this week")
}

func (s *TodoHandlerSuite) TestIndex_FirstSeedTodoIsMarkedDone() {
	resp := s.do("GET", "/", "")
	body := s.body(resp)

	// The first seed todo (Done: true) should have line-through styling
	s.Contains(body, "line-through")
	s.Contains(body, "bg-black") // filled toggle checkbox
}

// --- Create ---

func (s *TodoHandlerSuite) TestCreateTodo_ReturnsUpdatedList() {
	resp := s.do("POST", "/todos", "title=Write+tests")

	s.Equal(http.StatusOK, resp.StatusCode)
	body := s.body(resp)
	s.Contains(body, "Write tests")
}

func (s *TodoHandlerSuite) TestCreateTodo_NewItemAppearsAlongsideSeedData() {
	resp := s.do("POST", "/todos", "title=New+task")
	body := s.body(resp)

	// Seed todos still present
	s.Contains(body, "Read the HTMX documentation")
	// New item present
	s.Contains(body, "New task")
}

func (s *TodoHandlerSuite) TestCreateTodo_NewItemRendersWithHTMXActions() {
	resp := s.do("POST", "/todos", "title=My+task")
	body := s.body(resp)

	s.Contains(body, `hx-patch=`)  // toggle button
	s.Contains(body, `hx-get=`)    // edit button
	s.Contains(body, `hx-delete=`) // delete button
}

func (s *TodoHandlerSuite) TestCreateTodo_RejectsEmptyTitle() {
	resp := s.do("POST", "/todos", "title=")

	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *TodoHandlerSuite) TestCreateTodo_RejectsWhitespaceOnlyTitle() {
	resp := s.do("POST", "/todos", "title=+++")

	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

// --- Edit mode ---

func (s *TodoHandlerSuite) TestEditTodo_ReturnsInlineEditForm() {
	resp := s.do("GET", "/todos/2/edit", "")

	s.Equal(http.StatusOK, resp.StatusCode)
	body := s.body(resp)
	s.Contains(body, `hx-put="/todos/2"`)
	s.Contains(body, "autofocus")
	s.Contains(body, "Build a todo app with Go") // pre-filled value (+ is HTML-escaped as &#43;)
}

func (s *TodoHandlerSuite) TestEditTodo_FormHasCancelButton() {
	resp := s.do("GET", "/todos/2/edit", "")
	body := s.body(resp)

	s.Contains(body, `hx-get="/todos/2"`) // cancel links back to view mode
	s.Contains(body, "Cancel")
}

func (s *TodoHandlerSuite) TestEditTodo_NotFound() {
	resp := s.do("GET", "/todos/999/edit", "")

	s.Equal(http.StatusNotFound, resp.StatusCode)
}

// --- Cancel edit (view mode) ---

func (s *TodoHandlerSuite) TestGetTodo_ReturnsViewMode() {
	resp := s.do("GET", "/todos/2", "")

	s.Equal(http.StatusOK, resp.StatusCode)
	body := s.body(resp)
	// View mode has toggle + edit + delete, not a form
	s.Contains(body, `hx-patch="/todos/2/toggle"`)
	s.Contains(body, `hx-get="/todos/2/edit"`)
	s.NotContains(body, "autofocus")
}

// --- Update ---

func (s *TodoHandlerSuite) TestUpdateTodo_SavesNewTitle() {
	resp := s.do("PUT", "/todos/2", "title=Updated+title")

	s.Equal(http.StatusOK, resp.StatusCode)
	body := s.body(resp)
	s.Contains(body, "Updated title")
}

func (s *TodoHandlerSuite) TestUpdateTodo_ReturnsViewModeAfterSave() {
	resp := s.do("PUT", "/todos/2", "title=Some+title")
	body := s.body(resp)

	// Back to view mode — no edit form, has the action buttons
	s.NotContains(body, "autofocus")
	s.Contains(body, `hx-patch="/todos/2/toggle"`)
}

func (s *TodoHandlerSuite) TestUpdateTodo_PreservesDoneStatus() {
	// Update while passing done=on
	resp := s.do("PUT", "/todos/2", "title=Done+task&done=on")
	body := s.body(resp)

	s.Contains(body, "line-through")
	s.Contains(body, "bg-black")
}

func (s *TodoHandlerSuite) TestUpdateTodo_RejectsEmptyTitle() {
	resp := s.do("PUT", "/todos/2", "title=")

	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *TodoHandlerSuite) TestUpdateTodo_NotFound() {
	resp := s.do("PUT", "/todos/999", "title=Ghost")

	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

// --- Toggle ---

func (s *TodoHandlerSuite) TestToggleTodo_MarksPendingAsDone() {
	// Todo 2 starts as not done
	resp := s.do("PATCH", "/todos/2/toggle", "")

	s.Equal(http.StatusOK, resp.StatusCode)
	body := s.body(resp)
	s.Contains(body, "line-through")
	s.Contains(body, "bg-black") // filled checkbox
}

func (s *TodoHandlerSuite) TestToggleTodo_MarksCompletedAsUndone() {
	// Todo 1 starts as done
	resp := s.do("PATCH", "/todos/1/toggle", "")
	body := s.body(resp)

	s.NotContains(body, "line-through")
	s.NotContains(body, "bg-black")
}

func (s *TodoHandlerSuite) TestToggleTodo_IsIdempotentWhenToggledTwice() {
	s.do("PATCH", "/todos/2/toggle", "") // now done
	resp := s.do("PATCH", "/todos/2/toggle", "")  // back to not done
	body := s.body(resp)

	s.NotContains(body, "line-through")
}

func (s *TodoHandlerSuite) TestToggleTodo_NotFound() {
	resp := s.do("PATCH", "/todos/999/toggle", "")

	s.Equal(http.StatusNotFound, resp.StatusCode)
}

// --- Delete ---

func (s *TodoHandlerSuite) TestDeleteTodo_ReturnsOK() {
	resp := s.do("DELETE", "/todos/3", "")

	s.Equal(http.StatusOK, resp.StatusCode)
}

func (s *TodoHandlerSuite) TestDeleteTodo_ResponseBodyIsEmpty() {
	resp := s.do("DELETE", "/todos/3", "")
	body := s.body(resp)

	// Empty body — HTMX uses this to remove the element via outerHTML swap
	s.Empty(body)
}

func (s *TodoHandlerSuite) TestDeleteTodo_NotFound() {
	resp := s.do("DELETE", "/todos/999", "")

	s.Equal(http.StatusNotFound, resp.StatusCode)
}

func (s *TodoHandlerSuite) TestDeleteTodo_ItemNoLongerAppearsInList() {
	s.do("DELETE", "/todos/3", "")

	// Check the main page no longer contains the deleted item's title
	resp := s.do("GET", "/", "")
	body := s.body(resp)
	s.NotContains(body, "Ship something this week")
}

// --- Input validation ---

func (s *TodoHandlerSuite) TestInvalidID_ReturnsBadRequest() {
	cases := []struct{ method, path string }{
		{"GET", "/todos/abc"},
		{"GET", "/todos/abc/edit"},
		{"PATCH", "/todos/abc/toggle"},
		{"PUT", "/todos/abc"},
		{"DELETE", "/todos/abc"},
	}
	for _, tc := range cases {
		resp := s.do(tc.method, tc.path, "title=x")
		s.Equal(http.StatusBadRequest, resp.StatusCode, "expected 400 for %s %s", tc.method, tc.path)
	}
}
