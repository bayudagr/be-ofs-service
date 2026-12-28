package common

type ListDocNumberDTO struct {
	DocCode    string `db:"doc_code" json:"DOC_CODE"`
	DocPattern string `db:"doc_pattern" json:"DOC_PATTERN"`
	DocDesc    string `db:"doc_desc" json:"DOC_DESC"`
	Sequence   int    `db:"sequence" json:"SEQUENCE"`
}

type GetDocNoPayload struct {
	DocCode string `json:"DOC_CODE"`
}

type GetDocSetting struct {
	DocCode    string `json:"DOC_CODE"`
	DocPattern string `json:"DOC_PATTERN"`
	Sequence   int    `json:"SEQUENCE"`
}
