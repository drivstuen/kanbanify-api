package db

import (
	"fmt"

	"github.com/Sigdriv/go-pkg/database"
	"github.com/drivstuen/kanbanify-api/db/structs"
	"github.com/drivstuen/kanbanify-api/model"
)

func (db *DB) GetIssueByKanbanID(kanbanID string) (issue structs.Issue, err error) {
	query := `
		SELECT id, kanban_id, title, description, status, variant, created_at, updated_at, isDemo
		FROM issues
		WHERE kanban_id = :kanbanId
	`

	args := map[string]interface{}{
		"kanbanId": kanbanID,
	}

	dbIssues, err := database.Query[structs.Issue](&db.DB, query, args)
	if err != nil {
		err = fmt.Errorf("failed to fetch issue >> %w", err)
		return
	}

	if len(dbIssues) == 0 {
		err = fmt.Errorf("issue not found")
		return
	}

	issue = dbIssues[0]

	return
}

func (db *DB) GetIssues() (issues []structs.Issue, err error) {
	query := `
		SELECT kanban_id, title, description, status, variant, created_at, updated_at, isDemo
		FROM issues
	`

	issues, err = database.Query[structs.Issue](&db.DB, query, nil)
	if err != nil {
		err = fmt.Errorf("failed to fetch issues >> %w", err)
		return
	}

	return
}

func (db *DB) CreateIssue(issue model.Issue) (newIssue model.Issue, err error) {
	query := `
		INSERT INTO issues (title, kanban_id, description, status, variant)
		VALUES (:title, :kanbanId, :description, :status, :variant)
	`

	args := map[string]interface{}{
		"title":       issue.Title,
		"kanbanId":    issue.KanbanID,
		"description": issue.Description,
		"status":      issue.Status,
		"variant":     issue.Variant,
	}

	id, err := database.Exec(&db.DB, query, args)
	if err != nil {
		err = fmt.Errorf("failed to create issue >> %w", err)
		return
	}

	newIssue = issue
	newIssue.KanbanID = fmt.Sprintf("KAN-%s", id)

	query = `
		UPDATE issues
		SET kanban_id = :kanbanId
		WHERE id = :id
	`

	args = map[string]interface{}{
		"kanbanId": newIssue.KanbanID,
		"id":       id,
	}

	_, err = database.Exec(&db.DB, query, args)
	if err != nil {
		err = fmt.Errorf("failed to update issue ID >> %w", err)
		return
	}

	return
}

func (db *DB) UpdateIssue(issue model.Issue) (err error) {
	dbIssue, err := db.GetIssueByKanbanID(issue.KanbanID)
	if err != nil {
		err = fmt.Errorf("failed to fetch issue for update >> %w", err)
		return
	}

	query := `
		UPDATE issues
		SET title = :title, description = :description, status = :status, variant = :variant
		WHERE id = :id 
	`

	args := map[string]interface{}{
		"title":       issue.Title,
		"description": issue.Description,
		"status":      issue.Status,
		"variant":     issue.Variant,
		"id":          dbIssue.ID,
	}

	_, err = database.Exec(&db.DB, query, args)
	if err != nil {
		err = fmt.Errorf("failed to update issue >> %w", err)
		return
	}

	return
}

func (db *DB) DeleteIssue(kanbanID string) (err error) {
	dbIssue, err := db.GetIssueByKanbanID(kanbanID)
	if err != nil {
		err = fmt.Errorf("failed to fetch issue for deletion >> %w", err)
		return
	}

	query := `
		DELETE FROM issues
		WHERE id = :id
	`

	args := map[string]interface{}{
		"id": dbIssue.ID,
	}

	_, err = database.Exec(&db.DB, query, args)
	if err != nil {
		err = fmt.Errorf("failed to delete issue >> %w", err)
		return
	}

	return
}
