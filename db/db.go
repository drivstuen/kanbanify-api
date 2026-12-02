package db

import (
	"github.com/Sigdriv/go-pkg/database"
)

type DB struct {
	database.DB `yaml:",inline"`
}
