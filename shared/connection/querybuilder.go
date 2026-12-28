package connection

import (
	"github.com/doug-martin/goqu/v9"
	goquMySQL "github.com/doug-martin/goqu/v9/dialect/mysql"
	"github.com/jmoiron/sqlx"
)

var dialectMap map[string]goqu.DialectWrapper

var (
	SQLSERVER goqu.DialectWrapper
	MYSQL     goqu.DialectWrapper
	POSTGRES  goqu.DialectWrapper
	SQLITE3   goqu.DialectWrapper
)

const (
	sqlserver = "sqlserver"
	mssql     = "mssql"
	mysql     = "mysql"
	oracle    = "oracle"
	godror    = "godror"
	goracle   = "goracle"
	postgres  = "postgres"
	sqlite3   = "sqlite3"
	sqlMock   = "sqlmock"
)

type QueryBuilder struct {
	dialectWrapper goqu.DialectWrapper
	useDB          bool
	db             *sqlx.DB
	tx             *sqlx.Tx
}

func init() {
	mySqlDialect := goquMySQL.DialectOptions()

	mySqlDialect.SupportsWithCTERecursive = true
	mySqlDialect.SupportsWithCTE = true
	mySqlDialect.SupportsOrderByOnDelete = true
	mySqlDialect.SupportsDeleteTableHint = true
	mySqlDialect.SupportsOrderByOnUpdate = true
	mySqlDialect.SupportsLimitOnDelete = true
	mySqlDialect.SupportsLimitOnUpdate = true
	mySqlDialect.SupportsConflictUpdateWhere = false
	mySqlDialect.SupportsConflictTarget = false
	mySqlDialect.SupportsInsertIgnoreSyntax = true
	mySqlDialect.SupportsWindowFunction = true
	mySqlDialect.UseFromClauseForMultipleUpdateTables = false
	mySqlDialect.SurroundLimitWithParentheses = false
	mySqlDialect.QuoteRune = 96 // 96 == `

	goqu.RegisterDialect(mysql, mySqlDialect)
	// goqu provide this 4 dialects
	SQLSERVER = goqu.Dialect(sqlserver)
	MYSQL = goqu.Dialect(mysql)
	POSTGRES = goqu.Dialect(postgres)
	SQLITE3 = goqu.Dialect(sqlite3)

	// define registered dialect in global variable
	dialectMap = make(map[string]goqu.DialectWrapper)
	// sqlserver
	dialectMap[sqlserver] = SQLSERVER
	dialectMap[mssql] = SQLSERVER
	// mysql
	dialectMap[mysql] = MYSQL
	// oracle (kita pake dialect mysql)
	// driver name oracle di go > godror / goracle (https://blogs.oracle.com/developers/post/how-to-connect-a-go-program-to-oracle-database-using-godror)
	dialectMap[oracle] = MYSQL
	dialectMap[godror] = MYSQL
	dialectMap[goracle] = MYSQL
	// other
	dialectMap[postgres] = POSTGRES
	dialectMap[sqlite3] = SQLITE3
	dialectMap[sqlMock] = MYSQL
}

// New will define query builder based on selected db.
func New(db *sqlx.DB) *QueryBuilder {
	return &QueryBuilder{
		dialectWrapper: dialectMap[db.DriverName()],
		useDB:          true,
		db:             db,
		tx:             nil,
	}
}

func NewTx(tx *sqlx.Tx) *QueryBuilder {
	return &QueryBuilder{
		dialectWrapper: dialectMap[tx.DriverName()],
		useDB:          true,
		db:             nil,
		tx:             tx,
	}
}

func (q *QueryBuilder) GetDialect() goqu.DialectWrapper {
	return q.dialectWrapper
}
