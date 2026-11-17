package handler // Объявляем пакет handler, отвечающий за HTTP-интерфейс (транспортный слой)

import (
	"encoding/json"          // Импортируем пакет для работы с JSON (кодирование/декодирование)
	"errors"                 // Импортируем пакет для сравнения ошибок (errors.Is, errors.As)
	"log/slog"               // Импортируем встроенный структурированный логгер
	"myapp/internal/model"   // Импортируем структуры данных (Note, ErrNotFound) и кастомные ошибки
	"myapp/internal/service" // Импортируем сервисный слой с бизнес-логикой заметок
	"net/http"               // Импортируем пакет для работы с HTTP-протоколом
	"strconv"                // Импортируем пакет для конвертации строк в числа (string к int)
)

// NoteHandler — структура хэндлера, которая группирует методы для работы с заметками
type NoteHandler struct {
	serv *service.NoteService // Храним указатель на сервис бизнес-логики (Dependency Injection)
}

// NewNoteHandler — функция-конструктор для создания нового экземпляра NoteHandler
func NewNoteHandler(serv *service.NoteService) *NoteHandler {
	return &NoteHandler{serv: serv} // Инициализируем структуру и возвращаем её адрес в памяти
}

// RegisterRoutes регистрирует маршруты (эндпоинты) в переданном роутере mux
func (h *NoteHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /notes", h.List)             // Привязываем метод List к GET-запросу на /notes
	mux.HandleFunc("GET /notes/{id}", h.GetNoteByID) // Привязываем GetNoteByID к GET-запросу с динамическим {id}
	mux.HandleFunc("POST /notes", h.Create)          // Привязываем метод Create к POST-запросу на /notes
	mux.HandleFunc("PUT /notes", h.Update)           // Привязываем метод Update к PUT-запросу на /notes
	mux.HandleFunc("DELETE /notes/{id}", h.Delete)   // Привязываем метод Delete к DELETE-запросу с {id}
}



// List получает список всех заметок
func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	notes, err := h.serv.GetAll() // Вызываем метод сервиса для получения всех заметок из репозитория
	if err != nil {               // Проверяем, произошла ли ошибка при получении данных
		slog.Error("не удалось получить заметки из сервиса", "error", err)                      // Записываем структурированный лог с ошибкой
		RespondJSON(w, 500, map[string]string{"error": "handler: не удалось получить заметки"}) // Отдаем клиенту 500 статус
		return                                                                                  // Прерываем выполнение функции
	}

	RespondJSON(w, 200, notes) // Если всё успешно, отправляем статус 200 OK
}

// GetNoteByID получает заметку по её ID из URL
func (h *NoteHandler) GetNoteByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") // Достаем значение {id} из URL-пути

	idInt, err := strconv.Atoi(idStr) // Пытаемся конвертировать строковый ID в целочисленный (int)
	if err != nil {                   // Проверяем, успешно ли прошла конвертация
		slog.Warn("невалидный формат ID в URL", "raw_id", idStr, "error", err)                             // Логируем предупреждение
		RespondJSON(w, 400, map[string]string{"error": "handler: невалидный формат ID (ожидается число)"}) // Отдаем статус 400
		return
	}

	note, err := h.serv.GetByID(idInt) // Вызываем сервис для поиска конкретной заметки
	if err != nil {
		switch {
		case errors.Is(err, model.ErrNotFound): // Если ошибка означает, что запись не найдена
			slog.Warn("заметка не найдена", "note_id", idInt, "error", err)
			RespondJSON(w, 404, map[string]string{"error": "handler: заметки с таким id не существует"}) // Отдаем 404
		default:
			slog.Error("внутренняя ошибка сервера при получении заметки", "note_id", idInt, "error", err)
			RespondJSON(w, 500, map[string]string{"error": "handler: внутренняя ошибка сервера"}) // Отдаем 500
		}
		return
	}

	RespondJSON(w, 200, note)
}

// Create создает новую заметку из тела JSON-запроса
func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var n model.Note

	if err := json.NewDecoder(r.Body).Decode(&n); err != nil { // Декодируем JSON
		slog.Warn("невалидный JSON от клиента при создании", "error", err)
		RespondJSON(w, 400, map[string]string{"error": "handler: невалидный JSON"})
		return
	}

	newNote, err := h.serv.Create(n)
	if err != nil {
		var valErr *model.ValidationError

		switch {
		case errors.As(err, &valErr): // Ошибка валидации
			slog.Warn("ошибка валидации полей заметки", "error", err)
			RespondJSON(w, 400, map[string]string{"error": valErr.Error()})
		default:
			slog.Error("внутренняя ошибка сервера при создании заметки", "error", err)
			RespondJSON(w, 500, map[string]string{"error": "handler: внутренняя ошибка сервера"})
		}
		return
	}

	RespondJSON(w, 201, newNote)
}

// Update обновляет существующую заметку
func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	var n model.Note

	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		slog.Warn("невалидный JSON от клиента при обновлении", "error", err)
		RespondJSON(w, 400, map[string]string{"error": "handler: невалидный JSON"})
		return
	}

	err := h.serv.Update(n)
	if err != nil {
		var valErr *model.ValidationError

		switch {
		case errors.Is(err, model.ErrNotFound):
			slog.Warn("попытка обновить несуществующую заметку", "note_id", n.ID, "error", err)
			RespondJSON(w, 404, map[string]string{"error": "handler: заметки с таким id не существует"})
		case errors.As(err, &valErr):
			slog.Warn("ошибка валидации при обновлении заметки", "note_id", n.ID, "error", err)
			RespondJSON(w, 400, map[string]string{"error": valErr.Error()})
		default:
			// ВОТ ЗДЕСЬ КОД БЫЛ ИСПРАВЛЕН И ВОССТАНОВЛЕН
			slog.Error("внутренняя ошибка сервера при обновлении заметки", "note_id", n.ID, "error", err)
			RespondJSON(w, 500, map[string]string{"error": "handler: внутренняя ошибка сервера"})
		}
		return
	}

	RespondJSON(w, 200, n)
}

// Delete удаляет заметку по ID
func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		slog.Warn("невалидный формат ID при удалении", "raw_id", idStr, "error", err)
		RespondJSON(w, 400, map[string]string{"error": "handler: невалидный id, ожидается число"})
		return
	}

	err = h.serv.Delete(idInt)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrNotFound):
			slog.Warn("попытка удалить несуществующую заметку", "note_id", idInt, "error", err)
			RespondJSON(w, 404, map[string]string{"error": "handler: заметки с таким id не существует"})
		default:
			slog.Error("внутренняя ошибка сервера при удалении заметки", "note_id", idInt, "error", err)
			RespondJSON(w, 500, map[string]string{"error": "handler: внутренняя ошибка сервера"})
		}
		return
	}

	w.WriteHeader(http.StatusNoContent) // Возвращаем 204 No Content
}

// RespondJSON — хелпер для красивого вывода данных и ошибок в формате JSON
func RespondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
