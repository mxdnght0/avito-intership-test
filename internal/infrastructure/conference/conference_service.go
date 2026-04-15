package conference

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

type MockConferenceService struct{}

func (m *MockConferenceService) CreateConference(bookingID string) (string, error) {
	if rand.Intn(10) == 0 {
		return "", errors.New("conference service unavailable")
	}
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)))

	link := fmt.Sprintf("https://conf.example.com/room/%s", bookingID)
	return link, nil
}
