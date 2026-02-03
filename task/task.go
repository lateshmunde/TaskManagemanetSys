package task

import (
	"errors"
	"fmt"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

func NewTask(id int, title string, completed bool) (Task, error) {
	if id <= 0 || title == "" {
		return Task{}, errors.New("Invalid Type")
	}
	return Task{
		ID:        id,
		Title:     title,
		Completed: completed,
		CreatedAt: time.Now(),
	}, nil
}

func (t *Task) Complete() {
	t.Completed = true
}

func (t Task) String() string {
	return fmt.Sprintf("ID:%v , %s ,%v, Created: %s", t.ID, t.Title, t.Completed, t.CreatedAt.Format(time.RFC822))
}
