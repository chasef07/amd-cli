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
	vpLastName  string
	vpDOB       string
	vpFirstName string
)

var verifyPatientCmd = &cobra.Command{
	Use:   "verify-patient",
	Short: "Verify a patient by last name and date of birth",
	Run:   runVerifyPatient,
}

func init() {
	verifyPatientCmd.Flags().StringVar(&vpLastName, "last-name", "", "Patient last name (required)")
	verifyPatientCmd.Flags().StringVar(&vpDOB, "dob", "", "Date of birth (required, flexible formats)")
	verifyPatientCmd.Flags().StringVar(&vpFirstName, "first-name", "", "First name for disambiguation (optional)")
	verifyPatientCmd.MarkFlagRequired("last-name")
	verifyPatientCmd.MarkFlagRequired("dob")
}

type VerifyPatientResponse struct {
	Status             string         `json:"status"`
	PatientID          string         `json:"patientId,omitempty"`
	Name               string         `json:"name,omitempty"`
	DOB                string         `json:"dob,omitempty"`
	Phone              string         `json:"phone,omitempty"`
	InsuranceCarrier   string         `json:"insuranceCarrier,omitempty"`
	InsuranceCarrierID string         `json:"insuranceCarrierId,omitempty"`
	Routing            string         `json:"routing,omitempty"`
	AllowedProviders   []string       `json:"allowedProviders,omitempty"`
	RoutingAmbiguous   bool           `json:"routingAmbiguous,omitempty"`
	Message            string         `json:"message,omitempty"`
	Matches            []PatientMatch `json:"matches,omitempty"`
}

type PatientMatch struct {
	FirstName string `json:"firstName"`
}

func runVerifyPatient(cmd *cobra.Command, args []string) {
	tokenPath := config.LoadTokenPathOnly()
	tokenData, err := auth.LoadToken(tokenPath)
	if err != nil {
		output.TokenExpired(err.Error())
	}

	normalizedDOB := domain.NormalizeDOB(vpDOB)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpClient := &http.Client{Timeout: 30 * time.Second}
	amdClient := clients.NewAdvancedMDClient(httpClient)

	patients, err := amdClient.LookupPatient(ctx, tokenData, vpLastName)
	if err != nil {
		output.Failf("failed to lookup patient: %v", err)
	}

	var matchingPatients []domain.Patient
	for _, p := range patients {
		if p.DOB == normalizedDOB {
			matchingPatients = append(matchingPatients, p)
		}
	}

	switch len(matchingPatients) {
	case 0:
		output.JSON(VerifyPatientResponse{
			Status:  "not_found",
			Message: "No patient found with that last name and date of birth",
		})

	case 1:
		p := matchingPatients[0]
		resp := buildVerifiedResponse(ctx, amdClient, tokenData, p)
		output.JSON(resp)

	default:
		if vpFirstName != "" {
			upperFirstName := strings.ToUpper(vpFirstName)
			for _, p := range matchingPatients {
				if strings.HasPrefix(p.FirstName, upperFirstName) {
					resp := buildVerifiedResponse(ctx, amdClient, tokenData, p)
					output.JSON(resp)
					return
				}
			}
			output.JSON(VerifyPatientResponse{
				Status:  "not_found",
				Message: "No patient found matching that first name",
			})
			return
		}

		var matches []PatientMatch
		for _, p := range matchingPatients {
			matches = append(matches, PatientMatch{FirstName: p.FirstName})
		}
		output.JSON(VerifyPatientResponse{
			Status:  "multiple_matches",
			Message: fmt.Sprintf("Found %d patients with that last name and DOB. Please provide first name.", len(matchingPatients)),
			Matches: matches,
		})
	}
}

func buildVerifiedResponse(ctx context.Context, amdClient *clients.AdvancedMDClient, tokenData *domain.TokenData, p domain.Patient) VerifyPatientResponse {
	carrierName, carrierID, _ := amdClient.GetDemographic(ctx, tokenData, p.ID)

	resp := VerifyPatientResponse{
		Status:           "verified",
		PatientID:        p.ID,
		Name:             p.FullName,
		DOB:              p.DOB,
		Phone:            p.Phone,
		InsuranceCarrier: carrierName,
	}

	if carrierID != "" {
		resp.InsuranceCarrierID = carrierID
		routing, ambiguous := domain.RoutingForCarrierID(carrierID)
		resp.Routing = string(routing)
		resp.AllowedProviders = domain.ProvidersForRouting(routing)
		resp.RoutingAmbiguous = ambiguous
	}

	if domain.IsMinor(p.DOB) && resp.Routing != "" && resp.Routing != string(domain.RoutingNotAccepted) {
		resp.Routing = string(domain.RoutingBachOnly)
		resp.AllowedProviders = domain.ProvidersForRouting(domain.RoutingBachOnly)
		resp.RoutingAmbiguous = false
	}

	return resp
}
