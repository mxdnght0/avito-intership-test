package scheduleservice

import (
	"fmt"
	"strings"
	"time"
)

type SimpleTime struct {
	time.Time
}

func (s SimpleTime) MarshalJSON() ([]byte, error) {
	str := fmt.Sprintf("\"%02d:%02d\"", s.Hour(), s.Minute())
	return []byte(str), nil
}

func (s *SimpleTime) UnmarshalJSON(data []byte) error {
	str := strings.Trim(string(data), `"`)
	t, err := time.Parse("15:04", str)
	if err != nil {
		t, err = time.Parse("15:04:05", str)
		if err != nil {
			return err
		}
	}
	s.Time = t
	return nil
}
