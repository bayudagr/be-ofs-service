package model

import (
	"database/sql"
	"time"
)

type GeneralInfo struct {
	MySpecCode     string         `json:"MYSPEC_CODE" db:"myspec_code"`
	Name           string         `json:"NAME" db:"name"`
	SpeciesCode    string         `json:"SPECIES_CODE" db:"species_code"`
	ScientificName string         `json:"SCIENTIFIC_NAME" db:"scientific_name"`
	CommonName     string         `json:"COMMON_NAME" db:"common_name"`
	Gender         int            `json:"GENDER" db:"gender"`
	SPCode         string         `json:"SPECIMEN" db:"sp_code"`
	AcquireDate    time.Time      `json:"ACQUIRE_DATE" db:"acquire_date"`
	IsDeceased     int            `json:"IS_DECEASED" db:"is_deceased"`
	DeceasedDate   sql.NullString `json:"DECEASED_DATE" db:"deceased_date"`
	Thumbnail      string         `json:"THUMBNAIL" db:"thumbnail"`
}

type GetPayload struct {
	MySpecCode string `json:"MYSPEC_CODE"`
}
