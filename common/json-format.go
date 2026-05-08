package common

import (
	"time"
)

type JsonTime time.Time

const (
	timeFormart = "2006-01-02 15:04"
)

func (t *JsonTime) UnmarshalJSON(data []byte) (err error) {
	now, err := time.ParseInLocation(`"`+timeFormart+`"`, string(data), time.Local)
	*t = JsonTime(now)
	return
}

func (t JsonTime) MarshalJSON() ([]byte, error) {
	tt := time.Time(t).Format(timeFormart)
	b := make([]byte, 0, len(timeFormart)+2)
	if tt == "0001-01-01 00:00" {
		b = make([]byte, 0, 2)
		b = append(b, '"')
		b = append(b, '"')
	} else {
		b = append(b, '"')
		b = time.Time(t).AppendFormat(b, timeFormart)
		b = append(b, '"')
	}
	return b, nil
}

type JsonDate time.Time

const (
	dateFormart = "2006-01-02"
)

func (t *JsonDate) UnmarshalJSON(data []byte) (err error) {
	now, err := time.ParseInLocation(`"`+dateFormart+`"`, string(data), time.Local)
	*t = JsonDate(now)
	return
}

func (t JsonDate) MarshalJSON() ([]byte, error) {
	tt := time.Time(t).Format(dateFormart)
	b := make([]byte, 0, len(dateFormart)+2)
	if tt == "0001-01-01 00:00" {
		b = make([]byte, 0, 2)
		b = append(b, '"')
		b = append(b, '"')
	} else {
		b = append(b, '"')
		b = time.Time(t).AppendFormat(b, dateFormart)
		b = append(b, '"')
	}
	return b, nil
}

type JsonStatus int

func (t JsonStatus) UnmarshalJSON(data []byte) error {
	return nil
}

func (t JsonStatus) MarshalJSON() ([]byte, error) {
	val := StatusArr[int(t)]
	v := []byte(val)
	b := make([]byte, 0, len(v)+2)
	b = append(b, '"')
	for _, l := range v {
		b = append(b, l)
	}
	b = append(b, '"')
	return b, nil
}
