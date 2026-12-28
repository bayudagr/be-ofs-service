package model

import (
	"database/sql"
	"time"
)

type ListMySpecimenDTO struct {
	MySpecCode     string `db:"myspec_code"`
	SPCode         string `db:"sp_code"`
	Entity         string `db:"entity"`
	ScientificName string `db:"scientific_name"`
	CommonName     string `db:"common_name"`
	Gender         int    `db:"gender"`
	Thumbnail      string `db:"thumbnail"`
}

type MySpecimenDTO struct {
	SPCode         string `db:"sp_code"`
	SpeciesCode    string `db:"species_code"`
	ScientificName string `db:"scientific_name"`
	CommonName     string `db:"common_name"`
	Gender         int    `db:"gender"`
}

type MySpecimenGeneralDTO struct {
	Name         string         `db:"name"`
	AcquireDate  time.Time      `db:"acquire_date"`
	IsDeceased   int            `db:"is_deceased"`
	DeceasedDate sql.NullString `db:"deceased_date"`
}

type MySpecimenDataDTO struct {
	MySpecCode  string    `db:"myspec_code"`
	Morph       string    `db:"morph"`
	Dam         string    `db:"dam"`
	Sire        string    `db:"sire"`
	OriginType  string    `db:"origin_type"`
	DateOfBirth time.Time `db:"date_of_birth"`
}

type MySpecimenEventDTO struct {
	MySpecCode string `db:"myspec_code"`
	EventCode  string `db:"event_code"`
	EventType  string `db:"event_type"`
	EventDate  string `db:"event_date"`
	Notes      string `db:"notes"`
}

type MySpecimenUpcomingEventDTO struct {
	MySpecCode        string    `db:"myspec_code"`
	EventCode         string    `db:"event_code"`
	UpcomingEventCode string    `db:"upcomingevent_code"`
	EventType         string    `db:"event_type"`
	EventDate         time.Time `db:"event_date"`
	Notes             string    `db:"notes"`
}

type LabelDTO struct {
	SpeciesCode         string `db:"species_code"`
	ScientificName      string `db:"scientific_name"`
	Lifespan            string `db:"lifespan"`
	LifespanMeasurement string `db:"lifespan_measurement"`
	Size                int    `db:"size"`
	SizeMeasurement     string `db:"size_measurement"`
	IsVenomous          int    `db:"is_venomous"`
	VenomLevel          string `db:"venom_level"`
	Origin              string `db:"origin"`
	DwellingType        string `db:"dwelling_type"`
	Photo               string `db:"photo"`
	AdditionalInfo      string `db:"additional_info"`
}
