package handler

import (
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/drivstuen/kanbanify-api/demo"
	"github.com/drivstuen/kanbanify-api/model"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (srv *Handler) getIssues(c *gin.Context) {
	dbIssues, err := srv.DB.GetIssues()
	if err != nil {
		logrus.Error("Error fetching issues from database << ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch issues"})
		return
	}

	issues := make([]model.Issue, len(dbIssues))

	for i, issue := range dbIssues {
		issues[i] = model.Issue{
			KanbanID:    issue.KanbanID,
			Title:       issue.Title,
			Description: issue.Description,
			Status:      issue.Status,
			Variant:     issue.Variant,
			CreatedAt:   issue.CreatedAt,
			UpdatedAt:   issue.UpdatedAt,
			IsDemo:      issue.IsDemo,
		}
	}

	if len(issues) == 0 {
		issues = []model.Issue{}
	}

	c.JSON(http.StatusOK, issues)
}

func (srv *Handler) createIssue(c *gin.Context) {
	log := srv.getLog(c)

	var newIssue model.Issue

	err := c.BindJSON(&newIssue)
	if err != nil {
		log.Error("Error binding JSON << ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Due to costs associated with using the Claude API, we will not be classifying issues in the DEMO environment.
	// Instead, we will randomly assign a variant to the issue.
	if srv.Config.Environment != "DEMO" {
		newIssue.Variant, err = srv.Claude.ClassifyIssue(newIssue)
		if err != nil {
			log.Error("Error classifying issue << ", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to classify issue"})
			return
		}
	}

	if srv.Config.Environment == "DEMO" {
		n := rand.IntN(3)
		if n == 0 {
			newIssue.Variant = "task"
		}

		if n == 1 {
			newIssue.Variant = "bug"
		}

		if n == 2 {
			newIssue.Variant = "chore"
		}
	}

	createdIssue, err := srv.DB.CreateIssue(newIssue)
	if err != nil {
		log.Error("Error creating issue in database << ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create issue"})
		return
	}

	c.JSON(http.StatusCreated, createdIssue)
}

func (srv *Handler) updateIssue(c *gin.Context) {
	log := srv.getLog(c)

	var updatedIssue model.Issue

	err := c.BindJSON(&updatedIssue)
	if err != nil {
		log.Error("Error binding JSON << ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	err = srv.DB.UpdateIssue(updatedIssue)
	if err != nil {
		log.Error("Error updating issue in database << ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update issue"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Issue updated successfully"})
}

func (srv *Handler) deleteIssue(c *gin.Context) {
	log := srv.getLog(c)
	kanbanID := c.Param("id")

	err := srv.DB.DeleteIssue(kanbanID)
	if err != nil {
		log.Error("Error deleting issue from database << ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete issue"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Issue deleted successfully"})
}

func (srv *Handler) resetIssues() {
	logrus.Info("Resetting demo issues in database...")

	demoIssues := demo.DemoIssues(time.Now())

	err := srv.DB.ResetDemoIssues(demoIssues)
	if err != nil {
		logrus.Error("Error resetting demo issues in database << ", err)
		return
	}

	err = srv.DB.DeleteNonDemoIssues()
	if err != nil {
		logrus.Error("Error deleting non-demo issues from database << ", err)
		return
	}

	logrus.Info("Demo issues reset successfully")
}
