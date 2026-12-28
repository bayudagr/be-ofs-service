package global

import (
	"context"

	"github.com/bayudagr/be-ofs-service/modules/setting/sys/common"
	"github.com/bayudagr/be-ofs-service/shared/utils/document"
	"github.com/jmoiron/sqlx"
)

type Functions interface {
	GetDocNumber(ctx context.Context, docCode string, db *sqlx.DB) (docNo string, err error)
}

type DocNo struct {
	DocCode string
}

func NewGlobalFunction() Functions {
	return &DocNo{}
}

func (d *DocNo) GetDocNumber(ctx context.Context, docCode string, db *sqlx.DB) (docNo string, err error) {
	tx, err := db.BeginTxx(ctx, nil)

	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
		tx.Commit()
	}()

	docNoSetting, err := common.NewDocNumberRepo().GetSetting(ctx, docCode, tx)
	if err != nil {
		_ = tx.Rollback()
		return "", err
	}

	docNo, err = document.ParseNumbering(docNoSetting[0].DocPattern, docNoSetting[0].Sequence)
	if err != nil {
		return "", err
	}

	data := make(map[string]interface{})
	data["sequence"] = docNoSetting[0].Sequence + 1
	err = common.NewDocNumberRepo().IncSeq(ctx, docCode, data, tx)

	if err != nil {
		_ = tx.Rollback()
		return "", err
	}

	return docNo, err
}
