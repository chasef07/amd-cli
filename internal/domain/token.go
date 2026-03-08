package domain

import (
	"strings"
	"time"
)

type TokenData struct {
	Token        string `json:"token"`
	CookieToken  string `json:"cookieToken"`
	WebserverURL string `json:"webserverUrl"`
	XmlrpcURL    string `json:"xmlrpcUrl"`
	RestApiBase  string `json:"restApiBase"`
	EhrApiBase   string `json:"ehrApiBase"`
	CreatedAt    string `json:"createdAt"`
	ExpiresAt    string `json:"expiresAt"`
}

func stripProtocol(url string) string {
	return strings.TrimPrefix(url, "https://")
}

func buildXmlrpcURL(webserverURL string) string {
	return stripProtocol(webserverURL + "/xmlrpc/processrequest.aspx")
}

func buildRestApiBase(webserverURL string) string {
	return stripProtocol(strings.Replace(webserverURL, "/processrequest/", "/api/", 1))
}

func buildEhrApiBase(webserverURL string) string {
	return stripProtocol(strings.Replace(webserverURL, "/processrequest/", "/ehr-api/", 1))
}

func BuildTokenData(token, webserverURL string) *TokenData {
	now := time.Now().UTC()
	return &TokenData{
		Token:        "Bearer " + token,
		CookieToken:  "token=" + token,
		WebserverURL: stripProtocol(webserverURL),
		XmlrpcURL:    buildXmlrpcURL(webserverURL),
		RestApiBase:  buildRestApiBase(webserverURL),
		EhrApiBase:   buildEhrApiBase(webserverURL),
		CreatedAt:    now.Format(time.RFC3339),
		ExpiresAt:    now.Add(23 * time.Hour).Format(time.RFC3339),
	}
}

func (d *TokenData) RawToken() string {
	return strings.TrimPrefix(d.Token, "Bearer ")
}

func (d *TokenData) IsExpired() bool {
	expires, err := time.Parse(time.RFC3339, d.ExpiresAt)
	if err != nil {
		return true
	}
	return time.Now().UTC().After(expires)
}
