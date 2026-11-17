package repository

import (
	"fmt"
	"myapp/internal/model"
)

type NoteRepository interface {
	GetAll() ([]model.Note, error)
	GetByID(id int) (model.Note, error)
	Create(note model.Note) (model.Note, error)
	Update(note model.Note) error
	Delete(id int) error
}

type InMemoryNoteRepo struct {
	data   map[int]model.Note
	nextID int
}

func NewInMemoryNoteRepo() *InMemoryNoteRepo {
	return &InMemoryNoteRepo{
		data:   make(map[int]model.Note),
		nextID: 1,
	}
}

func (r *InMemoryNoteRepo) GetAll() ([]model.Note, error) {
	notesSlice := make([]model.Note, 0, len(r.data))
	for _, note := range r.data {
		notesSlice = append(notesSlice, note)
	}
	return notesSlice, nil
}

func (r *InMemoryNoteRepo) GetByID(id int) (model.Note, error) {
	note, ok := r.data[id]
	if !ok {
		return model.Note{}, fmt.Errorf("get note %v: %w", id, model.ErrNotFound)
	}
	return note, nil
}

func (r *InMemoryNoteRepo) Create(note model.Note) (model.Note, error) {
	note.ID = r.nextID     // 1. Присваиваем ID через точку
	r.data[note.ID] = note // 2. Кладем в карту, используя note.ID как ключ
	r.nextID++             // 3. Увеличиваем счетчик для следующей заметки

	return note, nil
}

func (r *InMemoryNoteRepo) Update(note model.Note) error {
	if _, ok := r.data[note.ID]; !ok {
		return fmt.Errorf("update note %d: %w", note.ID, model.ErrNotFound)
	}
	r.data[note.ID] = note
	return nil
}

func (r *InMemoryNoteRepo) Delete(id int) error {
	if _, ok := r.data[id]; !ok {
		return fmt.Errorf("delete note %d: %w", id, model.ErrNotFound)
	}
	delete(r.data, id)
	return nil
}
