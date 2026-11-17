package model

type Note struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"content"`
}
