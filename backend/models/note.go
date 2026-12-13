package models

import "uuid"

type NoteResponse struct {
	BaseModel
	Name     string     `json:"name"`
	Content  *string    `json:"content"`
	FolderID *uuid.UUID `json:"parent_id"`
}

type NoteRequest struct {
	Name     string     `json:"name"`
	Content  *string    `json:"content"`
	FolderID *uuid.UUID `json:"parent_id"`
}
