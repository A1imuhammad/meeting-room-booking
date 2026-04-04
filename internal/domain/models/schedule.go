package models

import "time"

type Schedule struct {
	ID         string        `json:"id"`
	RoomID     string        `json:"roomId"`
	DaysOfWeek []int         `json:"daysOfWeek"`
	StartTime  time.Time `json:"startTime"`
	EndTime    time.Time `json:"endTime"`
}
