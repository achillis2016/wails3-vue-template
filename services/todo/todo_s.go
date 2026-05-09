package todo

import (
	"demo01/model"
	"demo01/repository"
)

type TodoService struct{}

func (s *TodoService) List() []model.Todo {
	var todos []model.Todo
	repository.DB.Order("id desc").Find(&todos)
	return todos
}

func (s *TodoService) Add(title string) *model.Todo {
	todo := model.Todo{Title: title}
	repository.DB.Create(&todo)
	return &todo
}

func (s *TodoService) Toggle(id uint) *model.Todo {
	var todo model.Todo
	if err := repository.DB.First(&todo, id).Error; err != nil {
		return nil
	}
	todo.Done = !todo.Done
	repository.DB.Save(&todo)
	return &todo
}

func (s *TodoService) Delete(id uint) error {
	return repository.DB.Delete(&model.Todo{}, id).Error
}
