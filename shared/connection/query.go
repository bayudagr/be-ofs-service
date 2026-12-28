package connection

import (
	"encoding/binary"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

func QueryMapScan(db *sqlx.DB, query string, values []interface{}) (result []map[string]interface{}, slices [][]interface{}, columns []string, err error) {
	rows, err := db.Queryx(query, values...)
	if err != nil {
		return nil, nil, nil, err
	}
	return mapScan(rows)
}

func mapScan(rows *sqlx.Rows) (result []map[string]interface{}, slices [][]interface{}, columns []string, err error) {
	defer CloseRow(rows)

	columns, err = rows.Columns()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed get columns: %v", err)
	}

	types := make(map[string]string)
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed get columnTypes: %v", err)
	}
	for _, v := range columnTypes {
		types[v.Name()] = v.DatabaseTypeName()
	}

	for rows.Next() {
		data := make(map[string]interface{})
		err := rowsMapScan(rows, data, types)
		if err != nil {
			return nil, nil, nil, err
		}
		newData := make(map[string]interface{})
		newSlice := make([]interface{}, len(columns))
		for k, v := range data {
			newData[strings.ToUpper(k)] = v
			newSlice[indexOf(columns, k)] = v
		}
		result = append(result, newData)
		slices = append(slices, newSlice)
	}
	return result, slices, columns, nil
}

func indexOf(slice []string, value interface{}) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1 // not found
}

func CloseRow(rows *sqlx.Rows) {
	err := rows.Close()
	if err != nil {
		log.Fatalln("failed to close row")
	}
}

func rowsMapScan(rows *sqlx.Rows, data map[string]interface{}, types map[string]string) error {
	err := rows.MapScan(data)
	if err != nil {
		return err
	}
	CleanMap(data, types)
	return nil
}

func CleanMap(data map[string]interface{}, types map[string]string) {
	if len(data) == 0 {
		return
	}
	for k, v := range data {
		switch v := v.(type) {
		case []byte:
			// check null
			if len(v) == 0 {
				data[k] = nil
				continue
			}
			vtype := strings.ToUpper(types[k])
			vstr := string(v)
			if vstr == "" {
				data[k] = vstr
				continue
			}
			// list of database types are based on https://www.w3schools.com/sql/sql_datatypes.asp
			switch vtype {
			// yang sering muncul kita tarok di atas
			case "VARCHAR":
				data[k] = vstr
			case "INT", "TINYINT":
				data[k], _ = strconv.ParseInt(vstr, 10, 64)
			case "DATETIME":
				data[k] = ConvertTime(vstr)
			case "CHAR", "BINARY", "VARBINARY", "TINYBLOB", "TINYTEXT", "TEXT", "BLOB", "MEDIUMTEXT", "MEDIUMBLOB", "LONGTEXT", "LONGBLOB", "BOOL", "BOOLEAN":
				data[k] = vstr
			case "FLOAT", "DOUBLE", "DOUBLE PRECISION", "DECIMAL", "DEC":
				data[k], _ = strconv.ParseFloat(vstr, 64)
			case "SMALLINT", "MEDIUMINT", "INTEGER", "BIGINT":
				data[k], _ = strconv.ParseInt(vstr, 10, 64)
			case "BIT":
				val, _ := binary.Uvarint(v)
				if val == 1 {
					data[k] = true
				} else {
					data[k] = false
				}
			case "DATE", "TIMESTAMP", "YEAR":
				data[k] = ConvertTime(vstr)
			case "TIME":
				data[k], _ = time.Parse("15:04:05", vstr)
			default:
				data[k] = vstr
			}
		}
	}
}

func ConvertTime(t string) time.Time {
	if t == "" {
		return time.Time{}
	}
	v, err := time.Parse("2006-01-02T15:04:05Z", t)
	if err != nil {
		v, err = time.Parse("2006-01-02 15:04:05", t)
		if err != nil {
			// di log aja tapi ttp return result
			// // commented due to import cycle
			// logger.Warn(map[string]interface{}{"value_time": t}, err)
		}
	}
	return v
}
