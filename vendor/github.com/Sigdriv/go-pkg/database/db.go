package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type DB struct {
	Config DBConfig `yaml:",inline"`
	Conn   *sqlx.DB
}

type DBConfig struct {
	Driver   string `yaml:"driver" validate:"required"` // e.g. "postgres" | "mysql"
	Host     string `yaml:"host" validate:"required"`
	Name     string `yaml:"name" validate:"required"`
	Password string `yaml:"password" validate:"required"`
	Port     int    `yaml:"port" validate:"required"`
	SSLMode  string `yaml:"sslMode" validate:"required"`
	User     string `yaml:"user" validate:"required"`
}

func (db *DB) Init() {
	db.newDB()
}

var supportedDatabases = map[string]string{
	"postgres": "postgres",
	"mysql":    "mysql",
}

func (db *DB) newDB() {
	database, isSupported := supportedDatabases[db.Config.Driver]
	if !isSupported {
		panic(fmt.Sprintf("Unsupported database type: %s", db.Config.Driver))
	}

	connectionString, err := db.generateConnectionString()
	if err != nil {
		panic(err)
	}

	newDB, err := sqlx.Open(database, connectionString)
	if err != nil {
		panic(err)
	}

	err = newDB.Ping()
	if err != nil {
		panic(err)
	}

	newDB.SetMaxOpenConns(25)
	newDB.SetMaxIdleConns(25)

	db.Conn = newDB
}

func (db *DB) generateConnectionString() (connectionString string, err error) {
	if db.Config.Driver == "postgres" {
		connectionString = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			db.Config.Host,
			db.Config.Port,
			db.Config.User,
			db.Config.Password,
			db.Config.Name,
			db.Config.SSLMode,
		)
	}

	if db.Config.Driver == "mysql" {
		tls := db.Config.SSLMode

		connectionString = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&tls=%s",
			db.Config.User,
			db.Config.Password,
			db.Config.Host,
			db.Config.Port,
			db.Config.Name,
			tls,
		)
	}

	if connectionString == "" {
		err = fmt.Errorf("Invalid Database type")
	}

	return
}
