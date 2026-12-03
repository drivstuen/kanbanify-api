package model

import "time"

type Issue struct {
	KanbanID    string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Variant     string    `json:"variant"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	IsDemo      bool      `json:"isDemo"`
	IsDeleted   bool      `json:"isDeleted"`
}

type Status string

const (
	StatusBacklog    Status = "backlog"
	StatusInProgress Status = "inProgress"
	StatusDone       Status = "done"
)

type Variant string

const (
	VariantTask  Variant = "task"
	VariantBug   Variant = "bug"
	VariantChore Variant = "chore"
)
