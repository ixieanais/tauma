package models

import "uuid"

type FolderResponse struct {
	BaseModel
	Name     string     `json:"name"`
	ParentID *uuid.UUID `json:"parent_id"`
}

type FolderRequest struct {
	Name     string     `json:"name"`
	ParentID *uuid.UUID `json:"parent_id"`
}
