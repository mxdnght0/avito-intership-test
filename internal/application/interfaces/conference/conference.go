package conference

type Service interface {
	CreateConference(bookingID string) (string, error)
}
