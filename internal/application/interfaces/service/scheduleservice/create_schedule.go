package scheduleservice

type CreateScheduleRequest struct {
	RoomID     string     `json:"-"`
	DaysOfWeek []int      `json:"daysOfWeek" binding:"required"`
	StartTime  SimpleTime `json:"startTime" binding:"required"`
	EndTime    SimpleTime `json:"endTime" binding:"required"`
}

type CreateScheduleResponse struct {
	ID         string     `json:"id"`
	RoomID     string     `json:"roomId"`
	DaysOfWeek []int      `json:"daysOfWeek"`
	StartTime  SimpleTime `json:"startTime"`
	EndTime    SimpleTime `json:"endTime"`
}
