package model

type ListDTO struct {
	SPCode  string `db:"sp_code"`
	SPName  string `db:"sp_name"`
	SPDesc  string `db:"sp_desc"`
	OrderNo int    `db:"order_no"`
}
