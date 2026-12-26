package booking

import "time"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	layout := "1/02/2006 15:04:05"
	newDate, _ := time.Parse(layout, date)
	return newDate
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	layout := "January 2, 2006 15:04:05"
	newDate, _ := time.Parse(layout, date)

	return newDate.Before(time.Now())
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	layout := "Monday, January 2, 2006 15:04:05"
	newDate, _ := time.Parse(layout, date)
	hour := newDate.Hour()
	return hour >= 12 && hour < 18
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	layout := "1/2/2006 15:04:05"
	formattedLayout := "Monday, January 2, 2006, at 15:04."
	newDate, _ := time.Parse(layout, date)
	return "You have an appointment on " + newDate.Format(formattedLayout)
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	layout := "2006-1-2 15:04:05"
	date := time.Date(time.Now().Year(), 9, 15, 00, 0, 0, 0, time.Now().UTC().Location())
	result, _ := time.Parse(layout, date.Format(layout))
	return result
}
