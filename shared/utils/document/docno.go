package document

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func ParseNumbering(docnoPattern string, seq int) (docno string, err error) {
	docno = strings.ToUpper(docnoPattern)
	now := time.Now()

	pattern := map[string]string{
		"YYYY": fmt.Sprintf("%04d", now.Year()),
		"YY":   fmt.Sprintf("%02d", now.Year()%100),
		"MM":   fmt.Sprintf("%02d", int(now.Month())),
	}

	for ph, val := range pattern {
		docno = strings.ReplaceAll(docno, ph, val)
	}

	reSeq := regexp.MustCompile(`\[(X+|SEQ)\]`)

	docno = reSeq.ReplaceAllStringFunc(docno, func(m string) string {
		var width int
		if m == "[SEQ]" {
			width = 4
		} else {
			width = len(m) - 2
		}
		return fmt.Sprintf("%0*d", width, seq)
	})

	return docno, err
}
