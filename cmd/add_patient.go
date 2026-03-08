package cmd

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"amd-cli/internal/auth"
	"amd-cli/internal/clients"
	"amd-cli/internal/config"
	"amd-cli/internal/domain"
	"amd-cli/internal/output"

	"github.com/spf13/cobra"
)

var (
	apFirstName      string
	apLastName       string
	apDOB            string
	apPhone          string
	apEmail          string
	apStreet         string
	apAptSuite       string
	apCity           string
	apState          string
	apZip            string
	apSex            string
	apInsurance      string
	apSubscriberName string
	apSubscriberNum  string
)

var addPatientCmd = &cobra.Command{
	Use:   "add-patient",
	Short: "Create a new patient in AdvancedMD with insurance",
	Run:   runAddPatient,
}

func init() {
	addPatientCmd.Flags().StringVar(&apFirstName, "first-name", "", "Patient first name (required)")
	addPatientCmd.Flags().StringVar(&apLastName, "last-name", "", "Patient last name (required)")
	addPatientCmd.Flags().StringVar(&apDOB, "dob", "", "Date of birth (required)")
	addPatientCmd.Flags().StringVar(&apPhone, "phone", "", "Phone number, 10 digits (required)")
	addPatientCmd.Flags().StringVar(&apEmail, "email", "", "Email address (required)")
	addPatientCmd.Flags().StringVar(&apStreet, "street", "", "Street address (required)")
	addPatientCmd.Flags().StringVar(&apAptSuite, "apt-suite", "", "Apartment/suite (optional)")
	addPatientCmd.Flags().StringVar(&apCity, "city", "", "City (required)")
	addPatientCmd.Flags().StringVar(&apState, "state", "", "2-letter state code (required)")
	addPatientCmd.Flags().StringVar(&apZip, "zip", "", "ZIP code (required)")
	addPatientCmd.Flags().StringVar(&apSex, "sex", "", "male or female (required)")
	addPatientCmd.Flags().StringVar(&apInsurance, "insurance", "", "Insurance plan name (required)")
	addPatientCmd.Flags().StringVar(&apSubscriberName, "subscriber-name", "", "Name on insurance policy (required)")
	addPatientCmd.Flags().StringVar(&apSubscriberNum, "subscriber-num", "", "Policy/member ID number (required)")

	addPatientCmd.MarkFlagRequired("first-name")
	addPatientCmd.MarkFlagRequired("last-name")
	addPatientCmd.MarkFlagRequired("dob")
	addPatientCmd.MarkFlagRequired("phone")
	addPatientCmd.MarkFlagRequired("email")
	addPatientCmd.MarkFlagRequired("street")
	addPatientCmd.MarkFlagRequired("city")
	addPatientCmd.MarkFlagRequired("state")
	addPatientCmd.MarkFlagRequired("zip")
	addPatientCmd.MarkFlagRequired("sex")
	addPatientCmd.MarkFlagRequired("insurance")
	addPatientCmd.MarkFlagRequired("subscriber-name")
	addPatientCmd.MarkFlagRequired("subscriber-num")
}

type AddPatientResponse struct {
	Status           string   `json:"status"`
	PatientID        string   `json:"patientId,omitempty"`
	Name             string   `json:"name,omitempty"`
	DOB              string   `json:"dob,omitempty"`
	Routing          string   `json:"routing,omitempty"`
	AllowedProviders []string `json:"allowedProviders,omitempty"`
	Message          string   `json:"message,omitempty"`
}

func runAddPatient(cmd *cobra.Command, args []string) {
	tokenPath := config.LoadTokenPathOnly()
	tokenData, err := auth.LoadToken(tokenPath)
	if err != nil {
		output.TokenExpired(err.Error())
	}

	normalizedDOB := domain.NormalizeDOB(apDOB)
	formattedPhone := domain.FormatPhone(apPhone)
	normalizedSex := domain.NormalizeSex(apSex)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpClient := &http.Client{Timeout: 30 * time.Second}
	amdClient := clients.NewAdvancedMDClient(httpClient)

	rawPatientID, respPartyID, patientName, err := amdClient.AddPatient(ctx, tokenData, clients.AddPatientParams{
		FirstName: apFirstName,
		LastName:  apLastName,
		DOB:       normalizedDOB,
		Phone:     formattedPhone,
		Email:     apEmail,
		Street:    apStreet,
		AptSuite:  apAptSuite,
		City:      apCity,
		State:     strings.ToUpper(apState),
		Zip:       apZip,
		Sex:       normalizedSex,
	})
	if err != nil {
		output.Failf("failed to create patient: %v", err)
	}

	strippedID := domain.StripPatientPrefix(rawPatientID)

	insEntry, ok := domain.LookupInsurance(apInsurance)
	if !ok {
		output.JSON(AddPatientResponse{
			Status:    "partial",
			PatientID: strippedID,
			Name:      patientName,
			DOB:       normalizedDOB,
			Message:   fmt.Sprintf("Patient created but insurance not recognized: %q. Please use an insurance name from the accepted list.", apInsurance),
		})
		return
	}

	if insEntry.Routing == domain.RoutingNotAccepted {
		output.JSON(AddPatientResponse{
			Status:    "partial",
			PatientID: strippedID,
			Name:      patientName,
			DOB:       normalizedDOB,
			Message:   fmt.Sprintf("%s is not accepted at Spring Hill. The patient may self-pay or contact the office for options.", apInsurance),
		})
		return
	}

	if err := amdClient.AddInsurance(ctx, tokenData, rawPatientID, respPartyID, insEntry.CarrierID, apSubscriberNum); err != nil {
		output.JSON(AddPatientResponse{
			Status:    "partial",
			PatientID: strippedID,
			Name:      patientName,
			DOB:       normalizedDOB,
			Message:   "Patient created but insurance failed: " + err.Error(),
		})
		return
	}

	routing := insEntry.Routing
	if domain.IsMinor(normalizedDOB) && routing != domain.RoutingNotAccepted {
		routing = domain.RoutingBachOnly
	}

	output.JSON(AddPatientResponse{
		Status:           "created",
		PatientID:        strippedID,
		Name:             patientName,
		DOB:              normalizedDOB,
		Routing:          string(routing),
		AllowedProviders: domain.ProvidersForRouting(routing),
		Message:          "Patient created and insurance attached successfully",
	})
}
