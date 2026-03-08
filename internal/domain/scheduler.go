package domain

import (
	"fmt"
	"time"
)

type SchedulerColumn struct {
	ID              string
	Name            string
	ProfileID       string
	FacilityID      string
	StartTime       string
	EndTime         string
	Interval        int
	MaxApptsPerSlot int
	Workweek        int
}

type SchedulerProfile struct {
	ID   string
	Code string
	Name string
}

type SchedulerFacility struct {
	ID   string
	Code string
	Name string
}

type SchedulerSetup struct {
	Columns    []SchedulerColumn
	Profiles   []SchedulerProfile
	Facilities []SchedulerFacility
}

type Appointment struct {
	ID            int
	StartDateTime time.Time
	Duration      int
	ColumnID      int
	ProfileID     int
	PatientID     int
}

type BlockHold struct {
	ID            int
	StartDateTime time.Time
	EndDateTime   time.Time
	ColumnID      int
	Note          string
}

type AvailableSlot struct {
	Time     string `json:"time"`
	DateTime string `json:"datetime"`
}

type ProviderAvailability struct {
	Name           string          `json:"name"`
	ColumnID       int             `json:"columnId"`
	ProfileID      int             `json:"profileId"`
	Facility       string          `json:"facility"`
	SlotDuration   int             `json:"slotDuration"`
	TotalAvailable int             `json:"totalAvailable"`
	FirstAvailable string          `json:"firstAvailable,omitempty"`
	LastAvailable  string          `json:"lastAvailable,omitempty"`
	Slots          []AvailableSlot `json:"slots"`
}

type AvailabilityResponse struct {
	SearchedDate string                 `json:"searchedDate"`
	Date         string                 `json:"date"`
	Location     string                 `json:"location"`
	Message      string                 `json:"message,omitempty"`
	Providers    []ProviderAvailability `json:"providers"`
}

func (c *SchedulerColumn) WorksOnDay(weekday time.Weekday) bool {
	bit := 1 << weekday
	return c.Workweek&bit != 0
}

func (c *SchedulerColumn) ParseWorkHours(date time.Time) (start, end time.Time, err error) {
	loc := date.Location()

	startTime, err := time.ParseInLocation("15:04", c.StartTime, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid start time: %w", err)
	}

	endTime, err := time.ParseInLocation("15:04", c.EndTime, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid end time: %w", err)
	}

	start = time.Date(date.Year(), date.Month(), date.Day(),
		startTime.Hour(), startTime.Minute(), 0, 0, loc)
	end = time.Date(date.Year(), date.Month(), date.Day(),
		endTime.Hour(), endTime.Minute(), 0, 0, loc)

	return start, end, nil
}

func FormatSlotTime(t time.Time) string {
	return t.Format("3:04 PM")
}

func FormatSlotDateTime(t time.Time) string {
	return t.Format("2006-01-02T15:04")
}

var AllowedColumns = map[string]bool{
	"1716": true, // DR. BACH - BP (Spring Hill)
	"1723": true, // DR. LICHT (Spring Hill)
	"1726": true, // DR. NOEL (Spring Hill)
}

func IsAllowedColumn(columnID string) bool {
	return AllowedColumns[columnID]
}

func IsBlockedByHold(slotTime time.Time, slotDuration time.Duration, holds []BlockHold) bool {
	slotEnd := slotTime.Add(slotDuration)
	for _, hold := range holds {
		if slotTime.Before(hold.EndDateTime) && slotEnd.After(hold.StartDateTime) {
			return true
		}
	}
	return false
}

var OfficeFacilityMap = map[string]string{
	"springhill":    "1032",
	"spring hill":   "1032",
	"spring":        "1032",
	"sh":            "1032",
	"hollywood":     "4",
	"hw":            "4",
	"sweetwater":    "1031",
	"sweet water":   "1031",
	"sw":            "1031",
	"crystalriver":  "1033",
	"crystal river": "1033",
	"crystal":       "1033",
	"cr":            "1033",
	"coralsprings":  "1034",
	"coral springs": "1034",
	"coral":         "1034",
	"cs":            "1034",
}

func LookupFacilityID(office string) (string, bool) {
	id, ok := OfficeFacilityMap[NormalizeForLookup(office)]
	return id, ok
}

func ValidOfficeNames() []string {
	return []string{"Spring Hill", "Hollywood", "Sweetwater", "Crystal River", "Coral Springs"}
}

func ValidProviderNames() []string {
	return []string{"Dr. Bach", "Dr. Licht", "Dr. Noel"}
}
