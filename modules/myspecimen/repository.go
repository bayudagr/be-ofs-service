package myspecimen

import (
	"context"
	"fmt"

	"github.com/bayudagr/be-ofs-service/modules/myspecimen/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"

	"github.com/doug-martin/goqu/v9"
	"github.com/jmoiron/sqlx"
)

type Repository interface {
	ListMySpecimen(ctx context.Context, dataBody model.GetListPayload, db *sqlx.DB) (output []model.ListMySpecimenDTO, err error)
	Update(ctx context.Context, MySpecCode string, MySpecimenDto model.MySpecimenDTO, MySpecimenGeneralDto model.MySpecimenGeneralDTO, MySpecimenDataDto model.MySpecimenDataDTO, MySpecimenEventDto []model.MySpecimenEventDTO, MySpecimenUpcomingEventDto []model.MySpecimenUpcomingEventDTO, db *sqlx.DB) error
	GetLabel(ctx context.Context, SpeciesCode string, db *sqlx.DB) (output []model.LabelDTO, err error)
}

type repo struct {
}

func NewRepo() Repository {
	return &repo{}
}

func (r *repo) ListMySpecimen(ctx context.Context, dataBody model.GetListPayload, db *sqlx.DB) (output []model.ListMySpecimenDTO, err error) {
	dialect := connection.New(db).GetDialect()

	ds := dialect.Select(
		goqu.I("a.myspec_code"),
		goqu.I("a.sp_code"),
		goqu.I("b.sp_name").As("entity"),
		goqu.I("a.scientific_name"),
		goqu.I("a.common_name"),
		goqu.I("a.gender"),
		goqu.I("a.thumbnail"),
	).From(
		goqu.T("tdmyspecimen").As("a"),
	).Join(
		goqu.T("tmspecimen").As("b"), goqu.On(
			goqu.I("b.sp_code").Eq(goqu.I("a.sp_code")),
		),
	).Join(
		goqu.T("tdmyspecimengeneral").As("c"), goqu.On(
			goqu.I("c.myspec_code").Eq(goqu.I("a.myspec_code")),
		),
	)

	if dataBody.Name != "" {
		ds = ds.Where(
			goqu.Or(
				goqu.I("a.scientific_name").ILike("%"+dataBody.Name+"%"),
				goqu.I("a.common_name").ILike("%"+dataBody.Name+"%"),
			),
		)
	}

	if dataBody.Specimen != "" {
		ds = ds.Where(
			goqu.And(
				goqu.I("a.sp_code").Eq(dataBody.Specimen),
			),
		)
	}

	if dataBody.Status != 2 {
		ds = ds.Where(
			goqu.And(
				goqu.I("c.is_deceased").Eq(dataBody.Status),
			),
		)
	}

	sql, args, err := ds.Prepared(true).ToSQL()
	fmt.Println(sql)

	if err != nil {
		return nil, err
	}

	err = db.Select(&output, sql, args...)
	if err != nil {
		return nil, err
	}

	return output, err
}

func (r *repo) Update(ctx context.Context, MySpecCode string, MySpecimenDto model.MySpecimenDTO, MySpecimenGeneralDto model.MySpecimenGeneralDTO, MySpecimenDataDto model.MySpecimenDataDTO, MySpecimenEventDto []model.MySpecimenEventDTO, MySpecimenUpcomingEventDto []model.MySpecimenUpcomingEventDTO, db *sqlx.DB) (err error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
		tx.Commit()
	}()

	dialect := connection.NewTx(tx).GetDialect()

	// My Specimen
	sql, args, err := dialect.Update("tdmyspecimen").Set(
		MySpecimenDto,
	).Where(
		goqu.I("myspec_code").Eq(MySpecCode),
	).Prepared(true).ToSQL()

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// My Specimen General Info
	err = r.UpdateGeneralInfo(ctx, MySpecCode, MySpecimenGeneralDto, tx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// My Specimen Data
	err = r.UpdateData(ctx, MySpecCode, MySpecimenDataDto, tx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// My Specimen Event
	err = r.UpdateEvent(ctx, MySpecCode, MySpecimenEventDto, tx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// My Specimen Upcoming Event
	err = r.UpdateUpcomingEvent(ctx, MySpecCode, MySpecimenUpcomingEventDto, tx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	return nil
}

func (r *repo) UpdateGeneralInfo(ctx context.Context, MySpecCode string, MySpecimenGeneralDto model.MySpecimenGeneralDTO, tx *sqlx.Tx) (err error) {
	dialect := connection.NewTx(tx).GetDialect()

	sql, args, err := dialect.Update("tdmyspecimengeneral").Set(
		MySpecimenGeneralDto,
	).Where(
		goqu.I("myspec_code").Eq(MySpecCode),
	).Prepared(true).ToSQL()

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *repo) UpdateData(ctx context.Context, MySpecCode string, MySpecimenDataDto model.MySpecimenDataDTO, tx *sqlx.Tx) (err error) {
	dialect := connection.NewTx(tx).GetDialect()

	sql, args, err := dialect.Update("tdmyspecimendata").Set(
		MySpecimenDataDto,
	).Where(
		goqu.I("myspec_code").Eq(MySpecCode),
	).Prepared(true).ToSQL()

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *repo) UpdateEvent(ctx context.Context, MySpecCode string, MySpecimenEventDto []model.MySpecimenEventDTO, tx *sqlx.Tx) (err error) {
	dialect := connection.NewTx(tx).GetDialect()

	// Delete event
	sql, args, err := dialect.Delete(goqu.T("tdmyspecimenevent")).Where(
		goqu.I("myspec_code").Eq(MySpecCode),
	).Prepared(true).ToSQL()

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}

	// Re-insert event
	sql, args, err = dialect.Insert(goqu.T("tdmyspecimenevent")).Rows(MySpecimenEventDto).Prepared(true).ToSQL()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}
	// for _, event := range MySpecimenEventDto {

	// }

	return nil
}

func (r *repo) UpdateUpcomingEvent(ctx context.Context, MySpecCode string, MySpecimenUpcomingEventDto []model.MySpecimenUpcomingEventDTO, tx *sqlx.Tx) (err error) {
	dialect := connection.NewTx(tx).GetDialect()

	// Delete upcoming event
	sql, args, err := dialect.Delete(goqu.T("tdmyspecimenupcomingevent")).Where(
		goqu.I("myspec_code").Eq(MySpecCode),
	).Prepared(true).ToSQL()

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}

	// Re-insert upcoming event
	// for _, event := range MySpecimenUpcomingEventDto {
	sql, args, err = dialect.Insert(goqu.T("tdmyspecimenupcomingevent")).Rows(MySpecimenUpcomingEventDto).Prepared(true).ToSQL()
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}
	// }

	return nil
}

func (r *repo) GetLabel(ctx context.Context, SpeciesCode string, db *sqlx.DB) (output []model.LabelDTO, err error) {
	dialect := connection.New(db).GetDialect()

	sql, _, err := dialect.Select(
		goqu.I("a.species_code"),
		goqu.I("a.scientific_name"),
		goqu.I("a.lifespan"),
		goqu.I("a.lifespan_measurement"),
		goqu.I("a.size"),
		goqu.I("a.size_measurement"),
		goqu.I("a.is_venomous"),
		goqu.I("a.venom_level"),
		goqu.I("a.origin"),
		goqu.I("a.dwelling_type"),
		goqu.I("a.photo"),
		goqu.I("a.additional_info"),
	).From(
		goqu.T("tmspecies").As("a"),
	).Prepared(true).ToSQL()

	if err != nil {
		return nil, err
	}

	err = db.Select(&output, sql)
	if err != nil {
		return nil, err
	}

	return output, err
}
