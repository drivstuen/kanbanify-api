package structs

import "time"

type Issue struct {
	ID          string    `db:"id"`
	KanbanID    string    `db:"kanban_id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	Status      string    `db:"status"`  // Enum: "backlog", "inProgress", "done"
	Variant     string    `db:"variant"` // Enum: "bug", "chore", "task"
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
	IsDemo      bool      `db:"isDemo"`
}
