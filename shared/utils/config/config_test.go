package config

import (
	"fmt"
	"testing"
)

func TestGet(t *testing.T) {
	fmt.Println(NewConfig("../../../config"))
}
