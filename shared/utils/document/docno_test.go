package document

import (
	"testing"
)

func TestParseNumbering(t *testing.T) {
	docno, err := ParseNumbering("EVT-[YYYYMM]-[XXXXX]", 11)
	t.Log(docno)

	if err != nil {
		t.Error(err)
	}
}
