package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"amd-cli/internal/domain"
)

type AdvancedMDRestClient struct {
	httpClient *http.Client
}

func NewAdvancedMDRestClient(httpClient *http.Client) *AdvancedMDRestClient {
	return &AdvancedMDRestClient{httpClient: httpClient}
}

type AMDAppointmentResponse struct {
	ID            int    `json:"id"`
	StartDateTime string `json:"startdatetime"`
	Duration      int    `json:"duration"`
	ColumnID      int    `json:"columnid"`
	ProfileID     int    `json:"profileid"`
	PatientID     int    `json:"patientid"`
}

func (c *AdvancedMDRestClient) GetAppointments(ctx context.Context, tokenData *domain.TokenData, columnID string, startDate string) ([]domain.Appointment, error) {
	url := fmt.Sprintf("https://%s/scheduler/appointments?columnId=%s&forView=day&isLegacy=true&startDate=%s",
		tokenData.RestApiBase, columnID, startDate)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", tokenData.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var amdAppts []AMDAppointmentResponse
	if err := json.Unmarshal(body, &amdAppts); err != nil {
		return nil, fmt.Errorf("failed to parse appointments: %w", err)
	}

	appointments := make([]domain.Appointment, 0, len(amdAppts))
	for _, a := range amdAppts {
		startTime, err := time.Parse("2006-01-02T15:04:05", a.StartDateTime)
		if err != nil {
			startTime, err = time.Parse("2006-01-02T15:04", a.StartDateTime)
			if err != nil {
				continue
			}
		}

		appointments = append(appointments, domain.Appointment{
			ID:            a.ID,
			StartDateTime: startTime,
			Duration:      a.Duration,
			ColumnID:      a.ColumnID,
			ProfileID:     a.ProfileID,
			PatientID:     a.PatientID,
		})
	}

	return appointments, nil
}

func (c *AdvancedMDRestClient) GetAppointmentsForColumns(ctx context.Context, tokenData *domain.TokenData, columnIDs []string, startDate string) (map[string][]domain.Appointment, error) {
	result := make(map[string][]domain.Appointment)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	for _, colID := range columnIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			appts, err := c.GetAppointments(ctx, tokenData, id, startDate)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = fmt.Errorf("failed to get appointments for column %s: %w", id, err)
				return
			}
			result[id] = appts
		}(colID)
	}

	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return result, nil
}

type AMDBlockHoldResponse struct {
	ID            int    `json:"id"`
	StartDateTime string `json:"startdatetime"`
	EndDateTime   string `json:"enddatetime"`
	Duration      int    `json:"duration"`
	ColumnID      int    `json:"columnid"`
	Note          string `json:"note"`
}

func (c *AdvancedMDRestClient) GetBlockHolds(ctx context.Context, tokenData *domain.TokenData, columnID string, startDate string) ([]domain.BlockHold, error) {
	url := fmt.Sprintf("https://%s/scheduler/blockholds?columnId=%s&forView=day&startDate=%s",
		tokenData.RestApiBase, columnID, startDate)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", tokenData.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var amdHolds []AMDBlockHoldResponse
	if err := json.Unmarshal(body, &amdHolds); err != nil {
		return nil, fmt.Errorf("failed to parse block holds: %w", err)
	}

	holds := make([]domain.BlockHold, 0, len(amdHolds))
	for _, h := range amdHolds {
		startTime, err := time.Parse("2006-01-02T15:04:05", h.StartDateTime)
		if err != nil {
			startTime, err = time.Parse("2006-01-02T15:04", h.StartDateTime)
			if err != nil {
				continue
			}
		}

		endTime, err := time.Parse("2006-01-02T15:04:05", h.EndDateTime)
		if err != nil {
			endTime, err = time.Parse("2006-01-02T15:04", h.EndDateTime)
			if err != nil {
				endTime = startTime.Add(time.Duration(h.Duration) * time.Minute)
			}
		}

		holds = append(holds, domain.BlockHold{
			ID:            h.ID,
			StartDateTime: startTime,
			EndDateTime:   endTime,
			ColumnID:      h.ColumnID,
			Note:          h.Note,
		})
	}

	return holds, nil
}

type BookAppointmentRequest struct {
	PatientID     int                    `json:"patientid"`
	ColumnID      int                    `json:"columnid"`
	ProfileID     int                    `json:"profileid"`
	StartDateTime string                 `json:"startdatetime"`
	Duration      int                    `json:"duration"`
	Type          []BookAppointmentType  `json:"type"`
	EpisodeID     int                    `json:"episodeid"`
	FacilityID    int                    `json:"facilityid"`
	Color         string                 `json:"color"`
}

type BookAppointmentType struct {
	ID int `json:"id"`
}

func (c *AdvancedMDRestClient) BookAppointment(ctx context.Context, tokenData *domain.TokenData, req BookAppointmentRequest) (*AMDAppointmentResponse, error) {
	url := fmt.Sprintf("https://%s/scheduler/Appointments", tokenData.RestApiBase)

	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", tokenData.Token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var result AMDAppointmentResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

func (c *AdvancedMDRestClient) GetBlockHoldsForColumns(ctx context.Context, tokenData *domain.TokenData, columnIDs []string, startDate string) (map[string][]domain.BlockHold, error) {
	result := make(map[string][]domain.BlockHold)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	for _, colID := range columnIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			holds, err := c.GetBlockHolds(ctx, tokenData, id, startDate)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = fmt.Errorf("failed to get block holds for column %s: %w", id, err)
				return
			}
			result[id] = holds
		}(colID)
	}

	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return result, nil
}
