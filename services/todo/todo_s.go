package todo

import (
	"log/slog"

	apperr "demo01/errors"
	"demo01/model"
	"demo01/repository"
)

type TodoService struct{}

func (s *TodoService) List() []model.Todo {
	var todos []model.Todo
	repository.DB.Order("id desc").Find(&todos)
	return todos
}

func (s *TodoService) Add(title string) (*model.Todo, error) {
	if title == "" {
		return nil, apperr.New(apperr.CodeValidation, "title is required")
	}
	todo := model.Todo{Title: title}
	if err := repository.DB.Create(&todo).Error; err != nil {
		slog.Error("add todo failed", "title", title, "error", err)
		return nil, apperr.New(apperr.CodeDBError, "failed to create todo")
	}
	slog.Info("todo created", "id", todo.ID, "title", title)
	return &todo, nil
}

func (s *TodoService) Toggle(id uint) (*model.Todo, error) {
	var todo model.Todo
	if err := repository.DB.First(&todo, id).Error; err != nil {
		slog.Warn("todo not found for toggle", "id", id)
		return nil, apperr.New(apperr.CodeNotFound, "todo not found")
	}
	todo.Done = !todo.Done
	if err := repository.DB.Save(&todo).Error; err != nil {
		slog.Error("toggle todo failed", "id", id, "error", err)
		return nil, apperr.New(apperr.CodeDBError, "failed to toggle todo")
	}
	slog.Info("todo toggled", "id", id, "done", todo.Done)
	return &todo, nil
}

func (s *TodoService) Delete(id uint) error {
	if err := repository.DB.Delete(&model.Todo{}, id).Error; err != nil {
		slog.Error("delete todo failed", "id", id, "error", err)
		return apperr.New(apperr.CodeDBError, "failed to delete todo")
	}
	slog.Info("todo deleted", "id", id)
	return nil
}
