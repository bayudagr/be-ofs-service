package connection

import (
	"context"
	"fmt"
	"github.com/bayudagr/be-ofs-service/shared/utils/config"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

type Connection struct {
	Timeout  int         `mapstructure:"TIMEOUT" json:"TIMEOUT"`
	Host     string      `mapstructure:"HOST" json:"HOST"`
	Port     interface{} `mapstructure:"PORT" json:"PORT"`
	DBName   string      `mapstructure:"DBNAME" json:"DBNAME"`
	User     string      `mapstructure:"USR" json:"USR"`
	Password string      `mapstructure:"PWD" json:"PWD"`
	Name     string      `mapstructure:"NAME" json:"NAME"`
	DBEngine string      `mapstructure:"DBENGINE" json:"DBENGINE"`
}

var (
	// accountSqlx = make(map[string]*sqlx.DB)
	DataSources = make(map[string]*sqlx.DB)
	DbPortal    *sqlx.DB
	DbSession   *sqlx.DB
	// mu          = &sync.RWMutex{}
)

func NewConfigConn(dbconfig config.DatabaseConfig) Connection {
	return Connection{
		Timeout:  dbconfig.ConnMaxLifetime,
		Host:     dbconfig.Portal.Host,
		Port:     dbconfig.Portal.Port,
		DBName:   dbconfig.Portal.DBName,
		User:     dbconfig.Portal.User,
		Password: dbconfig.Portal.Password,
		DBEngine: dbconfig.Portal.DBEngine,
	}
}

func InitDBPortal(ctx context.Context) {
	conn := NewConfigConn(config.GetDatabaseConfig())

	DbPortal, _ = ConnMySQL(ctx, conn)

	if DbPortal == nil {
		log.Fatalln("Failed to connect to database")
		os.Exit(-1)
	}
}

func GetDBConnection(ctx context.Context) (db *sqlx.DB, err error) {
	conn := NewConfigConn(config.GetDatabaseConfig())

	db, err = ConnMySQL(ctx, conn)

	return db, err
}

func ConnMySQL(ctx context.Context, conn Connection) (*sqlx.DB, error) {
	var err error
	var db *sqlx.DB
	{
		var (
			dbHost = conn.Host
			dbPass = conn.Password
			dbName = conn.DBName
			dbUser = conn.User
			dbPort = conn.Port
		)

		dbDsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", dbUser, dbPass, dbHost, dbPort, dbName)

		db, err = sqlx.Open("mysql", dbDsn)

		if err != nil {
			log.Fatalln("DB not connected")
			return nil, err
		}

		maxDbLifeTime := time.Duration(config.GetDatabaseConfig().ConnMaxLifetime)
		db.SetConnMaxLifetime(maxDbLifeTime * time.Second)
	}

	errPing := db.Ping()
	if errPing != nil {
		log.Fatalf("Cant ping DB: %v", errPing)
		return nil, errPing
	}

	return db, nil
}
