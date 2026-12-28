package event

import (
	"context"
	"fmt"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/event/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"

	"github.com/doug-martin/goqu/v9"
	"github.com/jmoiron/sqlx"
)

type Repository interface {
	GetEvent(ctx context.Context, myspec_code string, db *sqlx.DB) (output []model.Event, err error)
	GetUpcomingEvent(ctx context.Context, myspec_code string, event_code string, db *sqlx.DB) (output []model.UpcomingEvent, err error)
}

type repo struct {
}

func NewRepo() Repository {
	return &repo{}
}

func (r *repo) GetEvent(ctx context.Context, myspec_code string, db *sqlx.DB) (output []model.Event, err error) {
	dialect := connection.New(db).GetDialect()

	sql, args, _ := dialect.Select(
		goqu.I("myspec_code"),
		goqu.I("event_code"),
		goqu.I("event_type"),
		goqu.I("event_date"),
		goqu.I("notes"),
	).From(
		"tdmyspecimenevent",
	).Where(
		goqu.I("myspec_code").Eq(myspec_code),
	).Order(
		goqu.I("event_date").Desc(),
	).Prepared(true).ToSQL()

	err = db.Select(&output, sql, args...)
	if err != nil {
		fmt.Printf("error: %v", err)
	}

	return output, err
}

func (r *repo) GetUpcomingEvent(ctx context.Context, myspec_code string, event_code string, db *sqlx.DB) (output []model.UpcomingEvent, err error) {
	dialect := connection.New(db).GetDialect()

	sql, args, _ := dialect.Select(
		goqu.I("event_code"),
		goqu.I("upcomingevent_code"),
		goqu.I("event_type"),
		goqu.I("event_date"),
		goqu.I("notes"),
		goqu.I("status"),
	).From(
		"tdmyspecimenupcomingevent",
	).Where(
		goqu.I("myspec_code").Eq(myspec_code),
		goqu.I("event_code").Eq(event_code),
	).Prepared(true).ToSQL()

	err = db.Select(&output, sql, args...)
	if err != nil {
		fmt.Printf("error: %v", err)
	}

	return output, err
}
