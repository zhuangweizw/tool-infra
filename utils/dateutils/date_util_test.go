package utils

import (
	"fmt"
	"testing"
	"time"
)

func TestGetMonthStartEnd(t *testing.T) {
	t1 := time.Now()
	start, end := GetMonthStartEnd(t1, 0)
	fmt.Println(start, end)
}
