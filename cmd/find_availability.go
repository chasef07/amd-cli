package cmd

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"amd-cli/internal/auth"
	"amd-cli/internal/clients"
	"amd-cli/internal/config"
	"amd-cli/internal/domain"
	"amd-cli/internal/output"

	"github.com/spf13/cobra"
)

var (
	faDate     string
	faProvider string
	faOffice   string
	faRouting  string
)

var findAvailabilityCmd = &cobra.Command{
	Use:   "find-availability",
	Short: "Find available appointment slots",
	Run:   runFindAvailability,
}

func init() {
	findAvailabilityCmd.Flags().StringVar(&faDate, "date", "", "Start date in YYYY-MM-DD format (required)")
	findAvailabilityCmd.Flags().StringVar(&faProvider, "provider", "", "Filter by provider name (optional)")
	findAvailabilityCmd.Flags().StringVar(&faOffice, "office", "", "Filter by office name (optional)")
	findAvailabilityCmd.Flags().StringVar(&faRouting, "routing", "", "Insurance routing rule (optional)")
	findAvailabilityCmd.MarkFlagRequired("date")
}

var providerDisplayNames = map[string]string{
	"1135": "Dr. Austin Bach",
	"1141": "Dr. J. Licht",
	"1137": "Dr. D. Noel",
}

func runFindAvailability(cmd *cobra.Command, args []string) {
	tokenPath := config.LoadTokenPathOnly()
	tokenData, err := auth.LoadToken(tokenPath)
	if err != nil {
		output.TokenExpired(err.Error())
	}

	startDate, err := time.Parse("2006-01-02", faDate)
	if err != nil {
		output.Failf("invalid date format %q, use YYYY-MM-DD", faDate)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        20,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}
	amdClient := clients.NewAdvancedMDClient(httpClient)
	amdRestClient := clients.NewAdvancedMDRestClient(httpClient)

	setup, err := amdClient.GetSchedulerSetup(ctx, tokenData)
	if err != nil {
		output.Failf("failed to get scheduler setup: %v", err)
	}

	profileMap := make(map[string]domain.SchedulerProfile)
	for _, p := range setup.Profiles {
		profileMap[p.ID] = p
	}

	facilityMap := make(map[string]domain.SchedulerFacility)
	for _, f := range setup.Facilities {
		facilityMap[f.ID] = f
	}

	var facilityFilter string
	if faOffice != "" {
		facilityID, ok := domain.LookupFacilityID(faOffice)
		if !ok {
			output.Failf("unknown office: %q. Valid options: %s", faOffice, strings.Join(domain.ValidOfficeNames(), ", "))
		}
		facilityFilter = facilityID
	}

	var allowedColumns []domain.SchedulerColumn
	for _, col := range setup.Columns {
		if !domain.IsAllowedColumn(col.ID) {
			continue
		}
		if facilityFilter != "" && col.FacilityID != facilityFilter {
			continue
		}
		if faProvider != "" {
			profile, ok := profileMap[col.ProfileID]
			if !ok {
				continue
			}
			normalizedProvider := strings.ToUpper(domain.NormalizeForLookup(faProvider))
			if !strings.Contains(strings.ToUpper(domain.NormalizeForLookup(profile.Name)), normalizedProvider) &&
				!strings.Contains(strings.ToUpper(domain.NormalizeForLookup(col.Name)), normalizedProvider) {
				continue
			}
		}
		allowedColumns = append(allowedColumns, col)
	}

	if faRouting != "" {
		rule := domain.ParseRoutingRule(faRouting)
		routingColumns := domain.ColumnsForRouting(rule)
		if routingColumns != nil {
			var filtered []domain.SchedulerColumn
			for _, col := range allowedColumns {
				if routingColumns[col.ID] {
					filtered = append(filtered, col)
				}
			}
			allowedColumns = filtered
		} else {
			allowedColumns = nil
		}
	}

	locationName := "All Locations"
	if facilityFilter != "" {
		for _, f := range setup.Facilities {
			if f.ID == facilityFilter {
				locationName = f.Name
				break
			}
		}
	} else if len(allowedColumns) > 0 {
		if fac, ok := facilityMap[allowedColumns[0].FacilityID]; ok {
			locationName = fac.Name
		}
	}

	if len(allowedColumns) == 0 {
		if faProvider != "" {
			output.Failf("no provider found matching %q. Valid providers: %s",
				faProvider, strings.Join(domain.ValidProviderNames(), ", "))
		}
		output.JSON(domain.AvailabilityResponse{
			SearchedDate: faDate,
			Date:         startDate.Format("Monday, January 2, 2006"),
			Location:     locationName,
			Providers:    []domain.ProviderAvailability{},
		})
		return
	}

	eastern, err := time.LoadLocation("America/New_York")
	if err != nil {
		eastern = time.FixedZone("EST", -5*3600)
	}
	nowEastern := time.Now().In(eastern)

	columnIDs := make([]string, len(allowedColumns))
	for i, col := range allowedColumns {
		columnIDs[i] = col.ID
	}

	// fetchDay fetches appointments + block holds in parallel for a single date,
	// then computes provider availability.
	type dayResult struct {
		date      time.Time
		providers []domain.ProviderAvailability
		hasSlots  bool
	}
	fetchDay := func(ctx context.Context, date time.Time) dayResult {
		dateStr := date.Format("2006-01-02")

		var appointmentsByColumn map[string][]domain.Appointment
		var blockHoldsByColumn map[string][]domain.BlockHold
		var wg sync.WaitGroup

		wg.Add(2)
		go func() {
			defer wg.Done()
			result, err := amdRestClient.GetAppointmentsForColumns(ctx, tokenData, columnIDs, dateStr)
			if err != nil {
				result = make(map[string][]domain.Appointment)
			}
			appointmentsByColumn = result
		}()
		go func() {
			defer wg.Done()
			result, err := amdRestClient.GetBlockHoldsForColumns(ctx, tokenData, columnIDs, dateStr)
			if err != nil {
				result = make(map[string][]domain.BlockHold)
			}
			blockHoldsByColumn = result
		}()
		wg.Wait()

		var provs []domain.ProviderAvailability
		hasSlots := false
		for _, col := range allowedColumns {
			profile := profileMap[col.ProfileID]
			facility := facilityMap[col.FacilityID]

			displayName := providerDisplayNames[col.ProfileID]
			if displayName == "" {
				displayName = profile.Name
			}

			allSlots := calculateAvailableSlots(col, appointmentsByColumn[col.ID], blockHoldsByColumn[col.ID], date, nowEastern)

			colID, _ := strconv.Atoi(col.ID)
			profID, _ := strconv.Atoi(col.ProfileID)

			pa := domain.ProviderAvailability{
				Name:           displayName,
				ColumnID:       colID,
				ProfileID:      profID,
				Facility:       facility.Name,
				SlotDuration:   col.Interval,
				TotalAvailable: len(allSlots),
			}

			if len(allSlots) > 0 {
				pa.FirstAvailable = allSlots[0].Time
				pa.LastAvailable = allSlots[len(allSlots)-1].Time
				if len(allSlots) > 5 {
					pa.Slots = allSlots[:5]
				} else {
					pa.Slots = allSlots
				}
				hasSlots = true
			} else {
				pa.Slots = []domain.AvailableSlot{}
			}

			provs = append(provs, pa)
		}

		return dayResult{date: date, providers: provs, hasSlots: hasSlots}
	}

	// Search in batches of 5 days at a time, up to 15 days total.
	const batchSize = 5
	const maxDays = 15
	var searchDate time.Time
	var providers []domain.ProviderAvailability

	for batchStart := 0; batchStart < maxDays; batchStart += batchSize {
		batchEnd := batchStart + batchSize
		if batchEnd > maxDays {
			batchEnd = maxDays
		}

		results := make([]dayResult, batchEnd-batchStart)
		var wg sync.WaitGroup
		for i := batchStart; i < batchEnd; i++ {
			wg.Add(1)
			go func(idx, dayOffset int) {
				defer wg.Done()
				date := startDate.AddDate(0, 0, dayOffset)
				results[idx] = fetchDay(ctx, date)
			}(i-batchStart, i)
		}
		wg.Wait()

		// Check results in chronological order — use the earliest date with availability.
		found := false
		for _, r := range results {
			if r.hasSlots {
				searchDate = r.date
				providers = r.providers
				found = true
				break
			}
		}
		if found {
			break
		}

		// If this is the last batch and nothing was found, use the last day's result.
		if batchEnd >= maxDays {
			last := results[len(results)-1]
			searchDate = last.date
			providers = last.providers
		}
	}

	hasAnyAvailability := false
	for _, p := range providers {
		if p.TotalAvailable > 0 {
			hasAnyAvailability = true
			break
		}
	}

	if !hasAnyAvailability {
		output.JSON(domain.AvailabilityResponse{
			SearchedDate: faDate,
			Date:         "",
			Location:     locationName,
			Message:      "No availability found within 14 days of requested date",
			Providers:    []domain.ProviderAvailability{},
		})
		return
	}

	output.JSON(domain.AvailabilityResponse{
		SearchedDate: faDate,
		Date:         searchDate.Format("Monday, January 2, 2006"),
		Location:     locationName,
		Providers:    providers,
	})
}

func calculateAvailableSlots(col domain.SchedulerColumn, appointments []domain.Appointment, blockHolds []domain.BlockHold, date time.Time, nowEastern time.Time) []domain.AvailableSlot {
	var slots []domain.AvailableSlot

	if !col.WorksOnDay(date.Weekday()) {
		return slots
	}

	workStart, workEnd, err := col.ParseWorkHours(date)
	if err != nil {
		return slots
	}

	today := nowEastern.Format("2006-01-02")
	isToday := date.Format("2006-01-02") == today
	cutoff := nowEastern.Add(30 * time.Minute)

	interval := time.Duration(col.Interval) * time.Minute
	if interval == 0 {
		interval = 15 * time.Minute
	}

	maxAppts := col.MaxApptsPerSlot

	for slotTime := workStart; slotTime.Before(workEnd); slotTime = slotTime.Add(interval) {
		if isToday {
			slotInEastern := time.Date(slotTime.Year(), slotTime.Month(), slotTime.Day(),
				slotTime.Hour(), slotTime.Minute(), 0, 0, nowEastern.Location())
			if slotInEastern.Before(cutoff) {
				continue
			}
		}

		if domain.IsBlockedByHold(slotTime, interval, blockHolds) {
			continue
		}

		if hasOverlappingAppointment(slotTime, appointments) {
			continue
		}

		if maxAppts > 0 {
			count := countSameStartAppointments(slotTime, appointments)
			if count >= maxAppts {
				continue
			}
		}

		slots = append(slots, domain.AvailableSlot{
			Time:     domain.FormatSlotTime(slotTime),
			DateTime: domain.FormatSlotDateTime(slotTime),
		})
	}

	return slots
}

func hasOverlappingAppointment(slotTime time.Time, appointments []domain.Appointment) bool {
	for _, appt := range appointments {
		apptEnd := appt.StartDateTime.Add(time.Duration(appt.Duration) * time.Minute)
		if !slotTime.Before(appt.StartDateTime) && slotTime.Before(apptEnd) {
			return true
		}
	}
	return false
}

func countSameStartAppointments(slotTime time.Time, appointments []domain.Appointment) int {
	count := 0
	for _, appt := range appointments {
		if appt.StartDateTime.Equal(slotTime) {
			count++
		}
	}
	return count
}
