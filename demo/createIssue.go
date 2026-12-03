package demo

import (
	"time"

	"github.com/drivstuen/kanbanify-api/model"
)

func DemoIssues(now time.Time) []model.Issue {
	return []model.Issue{
		{
			KanbanID:    "KAN-101",
			Title:       "Set up OAuth2 login flow",
			Description: "Support signing in with GitHub and Google accounts and persist session tokens securely.",
			Status:      string(model.StatusInProgress),
			Variant:     string(model.VariantTask),
			CreatedAt:   now.Add(-48 * time.Hour),
			UpdatedAt:   now.Add(-2 * time.Hour),
			IsDemo:      true,
		},
		{
			KanbanID:    "KAN-102",
			Title:       "Fix card drag-and-drop glitch on mobile",
			Description: "Dragging an issue between columns on touch screens occasionally snaps back to the backlog.",
			Status:      string(model.StatusInProgress),
			Variant:     string(model.VariantBug),
			CreatedAt:   now.Add(-30 * time.Hour),
			UpdatedAt:   now.Add(-45 * time.Minute),
			IsDemo:      true,
		},
		{
			KanbanID:    "KAN-103",
			Title:       "Add CSV export for board reports",
			Description: "Allow users to export filtered issues with status, variant, and timestamps to CSV.",
			Status:      string(model.StatusBacklog),
			Variant:     string(model.VariantTask),
			CreatedAt:   now.Add(-72 * time.Hour),
			UpdatedAt:   now.Add(-72 * time.Hour),
			IsDemo:      true,
		},
		{
			KanbanID:    "KAN-104",
			Title:       "Upgrade Go and frontend dependencies",
			Description: "Bump Go minor version, update sqlx/driver packages, and resolve deprecation warnings.",
			Status:      string(model.StatusBacklog),
			Variant:     string(model.VariantChore),
			CreatedAt:   now.Add(-96 * time.Hour),
			UpdatedAt:   now.Add(-24 * time.Hour),
			IsDemo:      true,
		},
		{
			KanbanID:    "KAN-105",
			Title:       "Prevent duplicate issue creation on double-click",
			Description: "Disable the submit button while the create request is in flight and enforce idempotency.",
			Status:      string(model.StatusDone),
			Variant:     string(model.VariantBug),
			CreatedAt:   now.Add(-120 * time.Hour),
			UpdatedAt:   now.Add(-18 * time.Hour),
			IsDemo:      true,
		},
		{
			KanbanID:    "KAN-106",
			Title:       "Configure database backup retention policy",
			Description: "Keep daily automated snapshots for 14 days and verify restore runs monthly.",
			Status:      string(model.StatusDone),
			Variant:     string(model.VariantChore),
			CreatedAt:   now.Add(-144 * time.Hour),
			UpdatedAt:   now.Add(-36 * time.Hour),
			IsDemo:      true,
		},
	}
}
