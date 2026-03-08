package auth

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

type Credentials struct {
	Username  string
	Password  string
	OfficeKey string
	AppName   string
}

type PPMDResults struct {
	XMLName xml.Name `xml:"PPMDResults"`
	Results Results  `xml:"Results"`
	Error   Error    `xml:"Error"`
}

type Results struct {
	Success     string      `xml:"success,attr"`
	UserContext UserContext `xml:"usercontext"`
}

type UserContext struct {
	Webserver string `xml:"webserver,attr"`
	Token     string `xml:",chardata"`
}

type Error struct {
	Fault Fault `xml:"Fault"`
}

type Fault struct {
	Code        string `xml:"detail>code"`
	Description string `xml:"detail>description"`
}

type Authenticator struct {
	creds  Credentials
	client *http.Client
}

func NewAuthenticator(creds Credentials, client *http.Client) *Authenticator {
	return &Authenticator{
		creds:  creds,
		client: client,
	}
}

func (a *Authenticator) buildLoginXML() string {
	now := time.Now().Format("1/2/2006 3:04:05 PM")
	return fmt.Sprintf(
		`<ppmdmsg action="login" class="login" msgtime="%s" username="%s" psw="%s" officecode="%s" appname="%s"/>`,
		now,
		a.creds.Username,
		a.creds.Password,
		a.creds.OfficeKey,
		a.creds.AppName,
	)
}

func parseXMLResponse(body []byte) (*PPMDResults, error) {
	var result PPMDResults
	decoder := xml.NewDecoder(bytes.NewReader(body))
	decoder.CharsetReader = charset.NewReaderLabel
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}
	return &result, nil
}

func (a *Authenticator) GetWebserver() (string, error) {
	url := "https://partnerlogin.advancedmd.com/practicemanager/xmlrpc/processrequest.aspx"

	resp, err := a.client.Post(url, "application/xml", strings.NewReader(a.buildLoginXML()))
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	result, err := parseXMLResponse(body)
	if err != nil {
		return "", fmt.Errorf("failed to parse XML response: %w", err)
	}

	webserver := result.Results.UserContext.Webserver
	if webserver == "" {
		return "", fmt.Errorf("no webserver URL in response. Error: %s", result.Error.Fault.Description)
	}

	return webserver, nil
}

func (a *Authenticator) GetAuthToken(webserverURL string) (string, error) {
	url := webserverURL + "/xmlrpc/processrequest.aspx"

	resp, err := a.client.Post(url, "application/xml", strings.NewReader(a.buildLoginXML()))
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	result, err := parseXMLResponse(body)
	if err != nil {
		return "", fmt.Errorf("failed to parse XML response: %w", err)
	}

	if result.Results.Success != "1" {
		return "", fmt.Errorf("login failed: success=%s, error=%s",
			result.Results.Success, result.Error.Fault.Description)
	}

	token := strings.TrimSpace(result.Results.UserContext.Token)
	if token == "" {
		return "", fmt.Errorf("no token in response")
	}

	return token, nil
}

func (a *Authenticator) Authenticate() (token, webserverURL string, err error) {
	webserverURL, err = a.GetWebserver()
	if err != nil {
		return "", "", fmt.Errorf("step 1 (get webserver) failed: %w", err)
	}

	token, err = a.GetAuthToken(webserverURL)
	if err != nil {
		return "", "", fmt.Errorf("step 2 (get token) failed: %w", err)
	}

	return token, webserverURL, nil
}
