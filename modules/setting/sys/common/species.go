package common

type GetSpeciesCodePayload struct {
	SpeciesCode string `json:"SPECIES_CODE"`
}

type ListSpeciesDTO struct {
	SpeciesCode         string `db:"species_code" json:"SPECIES_CODE"`
	ScientificName      string `db:"scientific_name" json:"SCIENTIFIC_NAME"`
	CommonName          string `db:"common_name" json:"COMMON_NAME"`
	Lifespan            string `db:"lifespan" json:"LIFESPAN"`
	LifespanMeasurement string `db:"lifespan_measurement" json:"LIFESPAN_MEASUREMENT"`
	Size                int    `db:"size" json:"SIZE"`
	SizeMeasurement     string `db:"size_measurement" json:"SIZE_MEASUREMENT"`
	IsVenomous          int    `db:"is_venomous" json:"IS_VENOMOUS"`
	VenomLevel          string `db:"venom_level" json:"VENOM_LEVEL"`
	Origin              string `db:"origin" json:"ORIGIN"`
	DwellingType        string `db:"dwelling_type" json:"DWELLING_TYPE"`
	Photo               string `db:"photo" json:"PHOTO"`
	AdditionalInfo      string `db:"additional_info" json:"ADDITIONAL_INFO"`
}
