package pages

import "errors"

type Todo struct {
	Id        int    `param:"id"`
	Title     string `form:"title"`
	Completed bool   `form:"completed"`
}

type TodoRepository struct {
	todos []Todo
}

func (t *TodoRepository) List() ([]Todo, error) {
	return t.todos, nil
}

func (t *TodoRepository) Get(id int) (*Todo, error) {
	for _, todo := range t.todos {
		if id == todo.Id {
			return &todo, nil
		}
	}

	return nil, errors.New("todo not found")
}

func (t *TodoRepository) Create(todo Todo) error {
	todo.Id = len(t.todos) + 1
	todo.Completed = false

	t.todos = append(t.todos, todo)

	return nil
}

func (t *TodoRepository) Update(id int, todo Todo) error {
	for idx, _todo := range t.todos {
		if id == _todo.Id {
			t.todos[idx].Completed = todo.Completed

			return nil
		}
	}

	return errors.New("todo not found")
}

func (t *TodoRepository) Delete(id int) error {
	newTodos := []Todo{}

	if len(t.todos) == 0 {
		return nil
	}

	for _, todo := range t.todos {
		if id != todo.Id {
			newTodos = append(newTodos, todo)
		}
	}

	t.todos = newTodos

	return errors.New("todo not found")
}

func NewTodoRepository() *TodoRepository {
	return &TodoRepository{todos: []Todo{
		{
			Id:        1,
			Title:     "Go on a fishing trip",
			Completed: false,
		},
		{
			Id:        2,
			Title:     "Open a github account",
			Completed: true,
		},
	}}
}
