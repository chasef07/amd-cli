package cmd

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"amd-cli/internal/auth"
	"amd-cli/internal/clients"
	"amd-cli/internal/config"
	"amd-cli/internal/output"

	"github.com/spf13/cobra"
)

var (
	baPatientID int
	baColumnID  int
	baProfileID int
	baDatetime  string
	baDuration  int
	baApptType  string
)

var bookApptCmd = &cobra.Command{
	Use:   "book-appt",
	Short: "Book an appointment in AdvancedMD",
	Run:   runBookAppt,
}

func init() {
	bookApptCmd.Flags().IntVar(&baPatientID, "patient-id", 0, "Patient ID (required)")
	bookApptCmd.Flags().IntVar(&baColumnID, "column-id", 0, "Column ID from find-availability (required)")
	bookApptCmd.Flags().IntVar(&baProfileID, "profile-id", 0, "Profile ID from find-availability (required)")
	bookApptCmd.Flags().StringVar(&baDatetime, "datetime", "", "Slot datetime YYYY-MM-DDTHH:MM from find-availability (required)")
	bookApptCmd.Flags().IntVar(&baDuration, "duration", 0, "Slot duration in minutes (15 or 30) from find-availability (required)")
	bookApptCmd.Flags().StringVar(&baApptType, "appt-type", "", "Appointment type: new-adult, new-pediatric, established-adult, established-pediatric, post-op (required)")

	bookApptCmd.MarkFlagRequired("patient-id")
	bookApptCmd.MarkFlagRequired("column-id")
	bookApptCmd.MarkFlagRequired("profile-id")
	bookApptCmd.MarkFlagRequired("datetime")
	bookApptCmd.MarkFlagRequired("duration")
	bookApptCmd.MarkFlagRequired("appt-type")
}

type apptTypeInfo struct {
	typeID int
	color  string
}

var apptTypes = map[string]apptTypeInfo{
	"new-adult":           {typeID: 1006, color: "RED"},
	"new-pediatric":       {typeID: 1004, color: "GREEN"},
	"established-adult":   {typeID: 1007, color: "ORANGE"},
	"established-pediatric": {typeID: 1005, color: "PINK"},
	"post-op":             {typeID: 1008, color: "BLUE"},
}

func runBookAppt(cmd *cobra.Command, args []string) {
	tokenPath := config.LoadTokenPathOnly()
	tokenData, err := auth.LoadToken(tokenPath)
	if err != nil {
		output.TokenExpired(err.Error())
	}

	info, ok := apptTypes[baApptType]
	if !ok {
		output.Failf("invalid --appt-type %q. Valid options: new-adult, new-pediatric, established-adult, established-pediatric, post-op", baApptType)
	}

	if _, err := time.Parse("2006-01-02T15:04", baDatetime); err != nil {
		output.Failf("invalid --datetime %q, use YYYY-MM-DDTHH:MM", baDatetime)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	httpClient := &http.Client{Timeout: 20 * time.Second}
	restClient := clients.NewAdvancedMDRestClient(httpClient)

	req := clients.BookAppointmentRequest{
		PatientID:     baPatientID,
		ColumnID:      baColumnID,
		ProfileID:     baProfileID,
		StartDateTime: baDatetime,
		Duration:      baDuration,
		Type:          []clients.BookAppointmentType{{ID: info.typeID}},
		EpisodeID:     1,
		FacilityID:    1568,
		Color:         info.color,
	}

	result, err := restClient.BookAppointment(ctx, tokenData, req)
	if err != nil {
		output.Failf("failed to book appointment: %v", err)
	}

	output.JSON(map[string]interface{}{
		"status":        "booked",
		"appointmentId": result.ID,
		"patientId":     result.PatientID,
		"startDatetime": result.StartDateTime,
		"duration":      result.Duration,
		"columnId":      result.ColumnID,
		"profileId":     result.ProfileID,
		"message":       fmt.Sprintf("Appointment booked successfully (ID: %d)", result.ID),
	})
}
