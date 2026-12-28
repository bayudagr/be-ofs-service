package model

import (
	"time"
)

type Data struct {
	MySpecCode  string    `json:"MYSPEC_CODE" db:"myspec_code"`
	Morph       string    `json:"NAME" db:"name"`
	Dam         string    `json:"SCIENTIFIC_NAME" db:"scientific_name"`
	Sire        string    `json:"COMMON_NAME" db:"common_name"`
	Gender      int       `json:"GENDER" db:"gender"`
	OriginType  string    `json:"SPECIMEN" db:"sp_code"`
	DateOfBirth time.Time `json:"ACQUIRE_DATE" db:"acquire_date"`
}

type GetPayload struct {
	MySpecCode string `json:"MYSPEC_CODE"`
}
