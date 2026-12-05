package handler

import (
	"fmt"
	"os"
	"time"

	readcfg "github.com/Sigdriv/go-pkg/readCfg"
	"github.com/drivstuen/kanbanify-api/claude"
	"github.com/drivstuen/kanbanify-api/db"
	"github.com/drivstuen/kanbanify-api/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
	"go.yaml.in/yaml/v3"
)

const (
	contextIDKey = "contextID"
)

type Handler struct {
	Config    Config        `yaml:",inline"`
	DB        db.DB         `yaml:"db" validate:"required"`
	Claude    claude.Claude `yaml:"claude" validate:"required"`
	CronJobs  CronJobs      `yaml:"cronJobs" validate:"required"`
	Validator utils.Validator
	Log       *logrus.Logger
}

type Config struct {
	Port        string `yaml:"port" validate:"required"`
	Environment string `yaml:"environment" validate:"required,oneof=DEV DEMO PROD"`
}

type CronJobs struct {
	DisableCronJobs bool   `yaml:"disableCronJobs"`
	ResetIssues     string `yaml:"resetIssues" validate:"required"`
}

func (srv *Handler) SetupCronJobs() {
	c := cron.New()

	_, err := c.AddFunc(srv.CronJobs.ResetIssues, srv.resetIssues)
	if err != nil {
		panic(err.Error())
	}

	c.Start()
}

func CreateHandler() (srv Handler) {
	data, err := os.ReadFile("./cfg/cfg.yml")
	if err != nil {
		logrus.Fatalf("Failed reading config file >> %v", err)
	}

	err = yaml.Unmarshal(data, &srv)
	if err != nil {
		logrus.Fatalf("Failed unmarshalling config file >> %v", err)
	}

	readcfg.ResolveFileReferences(&srv)

	err = srv.Validator.VerifyStruct(&srv)
	if err != nil {
		logrus.Fatalf("Config validation failed >> %v", err)
	}

	logger := logrus.New()
	srv.Log = logger

	srv.DB.Init()

	return
}

func (srv *Handler) CreateGinGroup() {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()

		contextID, _ := c.Get(contextIDKey)

		logrus.WithFields(logrus.Fields{
			"status":    c.Writer.Status(),
			"method":    c.Request.Method,
			"path":      c.Request.URL.Path,
			"latency":   time.Since(start),
			"contextID": contextID,
		}).Info("Request handled")
	})

	router.GET("/issues", srv.getIssues)
	router.POST("/issue", srv.createIssue)
	router.PATCH("/issue", srv.updateIssue)
	router.DELETE("/issues/:id", srv.deleteIssue)

	runner := fmt.Sprintf(":%s", srv.Config.Port)
	router.Run(runner)
}

func (srv *Handler) getLog(c *gin.Context) *logrus.Entry {
	url := c.Request.URL
	contextID := uuid.New().String()
	c.Set(contextIDKey, contextID)

	return srv.Log.WithFields(logrus.Fields{
		"method":    c.Request.Method,
		"url":       url.String(),
		"contextID": contextID,
	})
}
