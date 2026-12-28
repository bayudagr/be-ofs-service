package general

import (
	"context"
	"fmt"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/general/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"

	"github.com/doug-martin/goqu/v9"
	"github.com/jmoiron/sqlx"
)

type Repository interface {
	GetGeneralInfo(ctx context.Context, myspec_code string, db *sqlx.DB) (output model.GeneralInfo, err error)
}

type repo struct {
}

func NewRepo() Repository {
	return &repo{}
}

func (r *repo) GetGeneralInfo(ctx context.Context, myspec_code string, db *sqlx.DB) (output model.GeneralInfo, err error) {
	dialect := connection.New(db).GetDialect()

	sql, args, _ := dialect.Select(
		goqu.I("a.myspec_code"),
		goqu.I("a.name"),
		goqu.I("b.scientific_name"),
		goqu.I("b.common_name"),
		goqu.I("b.gender"),
		goqu.I("b.sp_code"),
		goqu.I("a.acquire_date"),
		goqu.I("a.is_deceased"),
		goqu.I("a.deceased_date"),
		goqu.I("b.thumbnail"),
	).From(
		goqu.T("tdmyspecimengeneral").As("a"),
	).Join(
		goqu.T("tdmyspecimen").As("b"), goqu.On(
			goqu.I("a.myspec_code").Eq(goqu.I("b.myspec_code")),
		),
	).Where(
		goqu.I("a.myspec_code").Eq(myspec_code),
	).Prepared(true).ToSQL()

	err = db.Get(&output, sql, args...)
	if err != nil {
		fmt.Printf("error: %v - %v", err, args)
	}

	return output, err
}
