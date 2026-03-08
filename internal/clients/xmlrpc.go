package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"amd-cli/internal/domain"
)

type AMDLookupRequest struct {
	PPMDMsg AMDLookupMsg `json:"ppmdmsg"`
}

type AMDLookupMsg struct {
	Action string `json:"@action"`
	Class  string `json:"@class"`
	Name   string `json:"@name"`
}

type AMDLookupResponse struct {
	PPMDResults struct {
		Results struct {
			PatientList struct {
				ItemCount string       `json:"@itemcount"`
				Patients  []AMDPatient `json:"patient"`
			} `json:"patientlist"`
		} `json:"Results"`
		Error interface{} `json:"Error"`
	} `json:"PPMDResults"`
}

type AMDLookupResponseSingle struct {
	PPMDResults struct {
		Results struct {
			PatientList struct {
				ItemCount string     `json:"@itemcount"`
				Patient   AMDPatient `json:"patient"`
			} `json:"patientlist"`
		} `json:"Results"`
		Error interface{} `json:"Error"`
	} `json:"PPMDResults"`
}

type AMDPatient struct {
	ID          string `json:"@id"`
	Name        string `json:"@name"`
	DOB         string `json:"@dob"`
	Gender      string `json:"@gender"`
	Chart       string `json:"@chart"`
	RespParty   string `json:"@respparty"`
	ContactInfo struct {
		HomePhone string `json:"@homephone"`
	} `json:"contactinfo"`
}

type AdvancedMDClient struct {
	httpClient *http.Client
}

func NewAdvancedMDClient(httpClient *http.Client) *AdvancedMDClient {
	return &AdvancedMDClient{httpClient: httpClient}
}

func (c *AdvancedMDClient) doXMLRPCRequest(ctx context.Context, tokenData *domain.TokenData, payload interface{}) ([]byte, error) {
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := "https://" + tokenData.XmlrpcURL

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Cookie", tokenData.CookieToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

func (c *AdvancedMDClient) LookupPatient(ctx context.Context, tokenData *domain.TokenData, lastName string) ([]domain.Patient, error) {
	reqBody := AMDLookupRequest{
		PPMDMsg: AMDLookupMsg{
			Action: "lookuppatient",
			Class:  "api",
			Name:   lastName,
		},
	}

	body, err := c.doXMLRPCRequest(ctx, tokenData, reqBody)
	if err != nil {
		return nil, err
	}

	var arrayResp AMDLookupResponse
	if err := json.Unmarshal(body, &arrayResp); err == nil {
		if arrayResp.PPMDResults.Results.PatientList.Patients != nil {
			return convertPatients(arrayResp.PPMDResults.Results.PatientList.Patients), nil
		}
	}

	var singleResp AMDLookupResponseSingle
	if err := json.Unmarshal(body, &singleResp); err == nil {
		if singleResp.PPMDResults.Results.PatientList.Patient.ID != "" {
			return convertPatients([]AMDPatient{singleResp.PPMDResults.Results.PatientList.Patient}), nil
		}
	}

	return []domain.Patient{}, nil
}

type AddPatientParams struct {
	FirstName string
	LastName  string
	DOB       string
	Phone     string
	Email     string
	Street    string
	AptSuite  string
	City      string
	State     string
	Zip       string
	Sex       string
}

func (c *AdvancedMDClient) AddPatient(ctx context.Context, tokenData *domain.TokenData, params AddPatientParams) (string, string, string, error) {
	name := params.LastName + "," + params.FirstName
	msgTime := time.Now().Format("01/02/2006 03:04:05 PM")

	payload := map[string]interface{}{
		"ppmdmsg": map[string]interface{}{
			"@action":   "addpatient",
			"@class":    "api",
			"@msgtime":  msgTime,
			"@nocookie": "0",
			"patientlist": map[string]interface{}{
				"patient": map[string]interface{}{
					"@respparty":         "SELF",
					"@name":              name,
					"@sex":               params.Sex,
					"@relationship":      "1",
					"@hipaarelationship": "18",
					"@dob":               params.DOB,
					"@ssn":               "",
					"@chart":             "AUTO",
					"@profile":           "1135",
					"address": map[string]interface{}{
						"@address1": params.AptSuite,
						"@address2": params.Street,
						"@city":     params.City,
						"@state":    params.State,
						"@zip":      params.Zip,
					},
					"contactinfo": map[string]interface{}{
						"@homephone": params.Phone,
						"@email":     params.Email,
					},
				},
			},
		},
	}

	body, err := c.doXMLRPCRequest(ctx, tokenData, payload)
	if err != nil {
		return "", "", "", fmt.Errorf("addpatient request failed: %w", err)
	}

	var errResp struct {
		PPMDResults struct {
			Error interface{} `json:"Error"`
		} `json:"PPMDResults"`
	}
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.PPMDResults.Error != nil {
		switch e := errResp.PPMDResults.Error.(type) {
		case string:
			if e != "" {
				return "", "", "", fmt.Errorf("addpatient error from AMD: %s", e)
			}
		case map[string]interface{}:
			if msg, ok := e["@message"]; ok {
				return "", "", "", fmt.Errorf("addpatient error from AMD: %v", msg)
			}
			return "", "", "", fmt.Errorf("addpatient error from AMD: %v", e)
		default:
			return "", "", "", fmt.Errorf("addpatient error from AMD: %v", e)
		}
	}

	var singleResp AMDLookupResponseSingle
	if err := json.Unmarshal(body, &singleResp); err == nil {
		if singleResp.PPMDResults.Results.PatientList.Patient.ID != "" {
			p := singleResp.PPMDResults.Results.PatientList.Patient
			return p.ID, p.RespParty, p.Name, nil
		}
	}

	var arrayResp AMDLookupResponse
	if err := json.Unmarshal(body, &arrayResp); err == nil {
		if len(arrayResp.PPMDResults.Results.PatientList.Patients) > 0 {
			p := arrayResp.PPMDResults.Results.PatientList.Patients[0]
			return p.ID, p.RespParty, p.Name, nil
		}
	}

	return "", "", "", fmt.Errorf("addpatient returned unexpected response: %s", string(body))
}

func (c *AdvancedMDClient) AddInsurance(ctx context.Context, tokenData *domain.TokenData, patientID, respPartyID, carrierID, subscriberNum string) error {
	msgTime := time.Now().Format("01/02/2006 03:04:05 PM")

	payload := map[string]interface{}{
		"ppmdmsg": map[string]interface{}{
			"@action":  "addinsurance",
			"@class":   "api",
			"@msgtime": msgTime,
			"patient": map[string]interface{}{
				"@id":      patientID,
				"@changed": "1",
				"insplanlist": map[string]interface{}{
					"insplan": map[string]interface{}{
						"@id":                "",
						"@carrier":           carrierID,
						"@subscriber":        respPartyID,
						"@subscribernum":     subscriberNum,
						"@hipaarelationship": "18",
						"@relationship":      "1",
						"@copay":             "0.00",
						"@coverage":          "1",
					},
				},
			},
		},
	}

	body, err := c.doXMLRPCRequest(ctx, tokenData, payload)
	if err != nil {
		return fmt.Errorf("addinsurance request failed: %w", err)
	}

	var errResp struct {
		PPMDResults struct {
			Error interface{} `json:"Error"`
		} `json:"PPMDResults"`
	}
	if err := json.Unmarshal(body, &errResp); err == nil {
		if errResp.PPMDResults.Error != nil {
			if errStr, ok := errResp.PPMDResults.Error.(string); ok && errStr != "" {
				return fmt.Errorf("addinsurance error: %s", errStr)
			}
		}
	}

	return nil
}

type AMDDemographicResponse struct {
	PPMDResults struct {
		Results struct {
			PatientList struct {
				Patient struct {
					ID          string          `json:"@id"`
					InsPlanList json.RawMessage `json:"insplanlist"`
				} `json:"patient"`
			} `json:"patientlist"`
			CarrierList json.RawMessage `json:"carrierlist"`
		} `json:"Results"`
		Error interface{} `json:"Error"`
	} `json:"PPMDResults"`
}

type AMDInsPlanList struct {
	InsPlan json.RawMessage `json:"insplan"`
}

type AMDInsPlan struct {
	Carrier string `json:"@carrier"`
}

type AMDCarrierList struct {
	Carrier json.RawMessage `json:"carrier"`
}

type AMDCarrier struct {
	ID   string `json:"@id"`
	Name string `json:"@name"`
}

func (c *AdvancedMDClient) GetDemographic(ctx context.Context, tokenData *domain.TokenData, patientID string) (carrierName string, carrierID string, err error) {
	msgTime := time.Now().Format("01/02/2006 03:04:05 PM")

	payload := map[string]interface{}{
		"ppmdmsg": map[string]interface{}{
			"@action":    "getdemographic",
			"@class":     "demographics",
			"@msgtime":   msgTime,
			"@patientid": patientID,
		},
	}

	body, err := c.doXMLRPCRequest(ctx, tokenData, payload)
	if err != nil {
		return "", "", fmt.Errorf("getdemographic request failed: %w", err)
	}

	var resp AMDDemographicResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", "", fmt.Errorf("failed to parse demographic response: %w", err)
	}

	if resp.PPMDResults.Error != nil {
		if errStr, ok := resp.PPMDResults.Error.(string); ok && errStr != "" {
			return "", "", fmt.Errorf("getdemographic error: %s", errStr)
		}
	}

	if resp.PPMDResults.Results.PatientList.Patient.InsPlanList == nil {
		return "", "", nil
	}

	var planList AMDInsPlanList
	if err := json.Unmarshal(resp.PPMDResults.Results.PatientList.Patient.InsPlanList, &planList); err != nil {
		return "", "", nil
	}
	if planList.InsPlan == nil {
		return "", "", nil
	}

	var rawCarrierID string
	var single AMDInsPlan
	if err := json.Unmarshal(planList.InsPlan, &single); err == nil && single.Carrier != "" {
		rawCarrierID = single.Carrier
	} else {
		var plans []AMDInsPlan
		if err := json.Unmarshal(planList.InsPlan, &plans); err == nil && len(plans) > 0 {
			rawCarrierID = plans[0].Carrier
		}
	}

	if rawCarrierID == "" {
		return "", "", nil
	}

	if resp.PPMDResults.Results.CarrierList == nil {
		return rawCarrierID, rawCarrierID, nil
	}

	var carrierList AMDCarrierList
	if err := json.Unmarshal(resp.PPMDResults.Results.CarrierList, &carrierList); err != nil {
		return rawCarrierID, rawCarrierID, nil
	}

	var singleCarrier AMDCarrier
	if err := json.Unmarshal(carrierList.Carrier, &singleCarrier); err == nil {
		if singleCarrier.ID == rawCarrierID {
			return singleCarrier.Name, rawCarrierID, nil
		}
	}

	var carriers []AMDCarrier
	if err := json.Unmarshal(carrierList.Carrier, &carriers); err == nil {
		for _, c := range carriers {
			if c.ID == rawCarrierID {
				return c.Name, rawCarrierID, nil
			}
		}
	}

	return rawCarrierID, rawCarrierID, nil
}

func convertPatients(amdPatients []AMDPatient) []domain.Patient {
	patients := make([]domain.Patient, len(amdPatients))
	for i, p := range amdPatients {
		patients[i] = domain.Patient{
			ID:        domain.StripPatientPrefix(p.ID),
			FullName:  p.Name,
			FirstName: domain.ParseFirstName(p.Name),
			DOB:       p.DOB,
			Phone:     p.ContactInfo.HomePhone,
		}
	}
	return patients
}

// Scheduler setup types and parsing

type AMDSchedulerSetupResponse struct {
	PPMDResults struct {
		Results struct {
			ColumnList   AMDColumnList   `json:"columnlist"`
			ProfileList  AMDProfileList  `json:"profilelist"`
			FacilityList AMDFacilityList `json:"facilitylist"`
		} `json:"Results"`
		Error interface{} `json:"Error"`
	} `json:"PPMDResults"`
}

type AMDColumnList struct {
	Columns interface{} `json:"column"`
}

type AMDColumn struct {
	ID              string `json:"@id"`
	Name            string `json:"@name"`
	Profile         string `json:"@profile"`
	Facility        string `json:"@facility"`
	StartTime       string `json:"@starttime"`
	EndTime         string `json:"@endtime"`
	Interval        string `json:"@interval"`
	MaxApptsPerSlot string `json:"@maxapptsperslot"`
	Workweek        string `json:"@workweek"`
}

type AMDProfileList struct {
	Profiles interface{} `json:"profile"`
}

type AMDProfile struct {
	ID   string `json:"@id"`
	Code string `json:"@code"`
	Name string `json:"@name"`
}

type AMDFacilityList struct {
	Facilities interface{} `json:"facility"`
}

type AMDFacility struct {
	ID   string `json:"@id"`
	Code string `json:"@code"`
	Name string `json:"@name"`
}

func (c *AdvancedMDClient) GetSchedulerSetup(ctx context.Context, tokenData *domain.TokenData) (*domain.SchedulerSetup, error) {
	msgTime := time.Now().Format("01/02/2006 03:04:05 PM")

	payload := map[string]interface{}{
		"ppmdmsg": map[string]interface{}{
			"@action":   "getschedulersetup",
			"@class":    "masterfiles",
			"@msgtime":  msgTime,
			"@nocookie": "0",
		},
	}

	body, err := c.doXMLRPCRequest(ctx, tokenData, payload)
	if err != nil {
		return nil, fmt.Errorf("getschedulersetup request failed: %w", err)
	}

	var resp AMDSchedulerSetupResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse scheduler setup response: %w", err)
	}

	setup := &domain.SchedulerSetup{
		Columns:    parseColumns(resp.PPMDResults.Results.ColumnList.Columns),
		Profiles:   parseProfiles(resp.PPMDResults.Results.ProfileList.Profiles),
		Facilities: parseFacilities(resp.PPMDResults.Results.FacilityList.Facilities),
	}

	return setup, nil
}

func parseColumns(data interface{}) []domain.SchedulerColumn {
	if data == nil {
		return nil
	}

	var columns []domain.SchedulerColumn

	switch v := data.(type) {
	case map[string]interface{}:
		col := parseColumnFromMap(v)
		if col != nil {
			columns = append(columns, *col)
		}
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				col := parseColumnFromMap(m)
				if col != nil {
					columns = append(columns, *col)
				}
			}
		}
	}

	return columns
}

func parseColumnFromMap(m map[string]interface{}) *domain.SchedulerColumn {
	col := &domain.SchedulerColumn{
		ID:         stripPrefix(getString(m, "@id"), "col"),
		Name:       getString(m, "@name"),
		ProfileID:  stripPrefix(getString(m, "@profile"), "prof"),
		FacilityID: stripPrefix(getString(m, "@facility"), "fac"),
	}

	if settings, ok := m["columnsetting"].(map[string]interface{}); ok {
		col.StartTime = normalizeTime(getString(settings, "@start"))
		col.EndTime = normalizeTime(getString(settings, "@end"))
		col.Interval = getInt(settings, "@interval")
		col.MaxApptsPerSlot = getInt(settings, "@maxapptsperslot")
		col.Workweek = parseWorkweek(getString(settings, "@workweek"))
	}

	return col
}

func stripPrefix(s, prefix string) string {
	if len(s) > len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):]
	}
	return s
}

func parseWorkweek(ww string) int {
	if len(ww) != 7 {
		return 0
	}
	bitmask := 0
	amdToBit := []int{1, 2, 3, 4, 5, 6, 0}
	for i, ch := range ww {
		if ch == '1' {
			bitmask |= (1 << amdToBit[i])
		}
	}
	return bitmask
}

func parseProfiles(data interface{}) []domain.SchedulerProfile {
	if data == nil {
		return nil
	}

	var profiles []domain.SchedulerProfile

	switch v := data.(type) {
	case map[string]interface{}:
		profiles = append(profiles, domain.SchedulerProfile{
			ID:   stripPrefix(getString(v, "@id"), "prof"),
			Code: getString(v, "@code"),
			Name: getString(v, "@name"),
		})
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				profiles = append(profiles, domain.SchedulerProfile{
					ID:   stripPrefix(getString(m, "@id"), "prof"),
					Code: getString(m, "@code"),
					Name: getString(m, "@name"),
				})
			}
		}
	}

	return profiles
}

func parseFacilities(data interface{}) []domain.SchedulerFacility {
	if data == nil {
		return nil
	}

	var facilities []domain.SchedulerFacility

	switch v := data.(type) {
	case map[string]interface{}:
		facilities = append(facilities, domain.SchedulerFacility{
			ID:   stripPrefix(getString(v, "@id"), "fac"),
			Code: getString(v, "@code"),
			Name: getString(v, "@name"),
		})
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				facilities = append(facilities, domain.SchedulerFacility{
					ID:   stripPrefix(getString(m, "@id"), "fac"),
					Code: getString(m, "@code"),
					Name: getString(m, "@name"),
				})
			}
		}
	}

	return facilities
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getInt(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case string:
			var i int
			fmt.Sscanf(n, "%d", &i)
			return i
		}
	}
	return 0
}

func normalizeTime(t string) string {
	if t == "" {
		return ""
	}

	if len(t) == 5 && t[2] == ':' {
		return t
	}

	if len(t) == 4 && t[1] != ':' {
		return t[:2] + ":" + t[2:]
	}

	if len(t) == 4 && t[1] == ':' {
		return "0" + t
	}

	return t
}
