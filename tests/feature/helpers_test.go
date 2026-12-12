package feature_test

import (
	"strconv"

	"app/brain"
)

func itoa(i int) string       { return strconv.Itoa(i) }
func hash(line string) string { return brain.HashLine(line) }
