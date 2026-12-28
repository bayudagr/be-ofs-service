package connection

import (
	"github.com/bayudagr/be-ofs-service/shared/utils/config"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetDBConnection(t *testing.T) {
	conn := NewConfigConn(config.GetDatabaseConfig())
	dbConfig := config.GetDatabaseConfig()
	dbConn := Connection{
		Timeout:  0,
		Host:     "localhost",
		Port:     3306,
		DBName:   "dbofs_main",
		User:     "root",
		Password: "Just4you123!",
		Name:     "",
		DBEngine: "mysql",
	}
	assert.Equal(t, conn, dbConn, dbConfig)
}
