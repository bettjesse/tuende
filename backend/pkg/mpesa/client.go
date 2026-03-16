package mpesa

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is the M-Pesa Daraja API client
type Client struct {
	ConsumerKey    string
	ConsumerSecret string
	Shortcode      string
	Passkey        string
	CallbackURL    string
	Environment    string // "sandbox" or "production"
	accessToken    string
	tokenExpiry    time.Time
	httpClient     *http.Client
}

// NewClient creates a new M-Pesa client
func NewClient(consumerKey, consumerSecret, shortcode, passkey, callbackURL, environment string) *Client {
	return &Client{
		ConsumerKey:    consumerKey,
		ConsumerSecret: consumerSecret,
		Shortcode:      shortcode,
		Passkey:        passkey,
		CallbackURL:    callbackURL,
		Environment:    environment,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) baseURL() string {
	if c.Environment == "production" {
		return "https://api.safaricom.co.ke"
	}
	return "https://sandbox.safaricom.co.ke"
}

// getAccessToken fetches or returns cached OAuth token
func (c *Client) getAccessToken() (string, error) {
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry) {
		return c.accessToken, nil
	}

	url := c.baseURL() + "/oauth/v1/generate?grant_type=client_credentials"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	auth := base64.StdEncoding.EncodeToString([]byte(c.ConsumerKey + ":" + c.ConsumerSecret))
	req.Header.Set("Authorization", "Basic "+auth)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   string `json:"expires_in"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	c.accessToken = tokenResp.AccessToken
	c.tokenExpiry = time.Now().Add(50 * time.Minute) // Token valid for 1 hour, refresh early

	return c.accessToken, nil
}

// STKPushRequest is the request for initiating an STK push
type STKPushRequest struct {
	Phone       string  // Format: 254XXXXXXXXX
	Amount      float64
	Reference   string // Account reference
	Description string // Transaction description
}

// STKPushResponse is the response from STK push initiation
type STKPushResponse struct {
	MerchantRequestID   string `json:"MerchantRequestID"`
	CheckoutRequestID   string `json:"CheckoutRequestID"`
	ResponseCode        string `json:"ResponseCode"`
	ResponseDescription string `json:"ResponseDescription"`
	CustomerMessage     string `json:"CustomerMessage"`
}

// STKPush initiates an M-Pesa STK push payment
func (c *Client) STKPush(req STKPushRequest) (*STKPushResponse, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	timestamp := time.Now().Format("20060102150405")
	password := base64.StdEncoding.EncodeToString([]byte(c.Shortcode + c.Passkey + timestamp))

	payload := map[string]interface{}{
		"BusinessShortCode": c.Shortcode,
		"Password":          password,
		"Timestamp":         timestamp,
		"TransactionType":   "CustomerPayBillOnline",
		"Amount":            int(req.Amount),
		"PartyA":            req.Phone,
		"PartyB":            c.Shortcode,
		"PhoneNumber":       req.Phone,
		"CallBackURL":       c.CallbackURL,
		"AccountReference":  req.Reference,
		"TransactionDesc":   req.Description,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := c.baseURL() + "/mpesa/stkpush/v1/processrequest"
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var stkResp STKPushResponse
	if err := json.Unmarshal(body, &stkResp); err != nil {
		return nil, err
	}

	if stkResp.ResponseCode != "0" {
		return nil, fmt.Errorf("STK push failed: %s", stkResp.ResponseDescription)
	}

	return &stkResp, nil
}

// CallbackData represents the M-Pesa callback payload
type CallbackData struct {
	MerchantRequestID   string
	CheckoutRequestID   string
	ResultCode          int
	ResultDesc          string
	MpesaReceiptNumber  string
	TransactionDate     string
	PhoneNumber         string
	Amount              float64
}

// ParseCallback parses the M-Pesa callback JSON
func ParseCallback(body []byte) (*CallbackData, error) {
	var callback struct {
		Body struct {
			StkCallback struct {
				MerchantRequestID string `json:"MerchantRequestID"`
				CheckoutRequestID string `json:"CheckoutRequestID"`
				ResultCode        int    `json:"ResultCode"`
				ResultDesc        string `json:"ResultDesc"`
				CallbackMetadata  struct {
					Item []struct {
						Name  string      `json:"Name"`
						Value interface{} `json:"Value"`
					} `json:"Item"`
				} `json:"CallbackMetadata"`
			} `json:"stkCallback"`
		} `json:"Body"`
	}

	if err := json.Unmarshal(body, &callback); err != nil {
		return nil, err
	}

	data := &CallbackData{
		MerchantRequestID: callback.Body.StkCallback.MerchantRequestID,
		CheckoutRequestID: callback.Body.StkCallback.CheckoutRequestID,
		ResultCode:        callback.Body.StkCallback.ResultCode,
		ResultDesc:        callback.Body.StkCallback.ResultDesc,
	}

	// Extract metadata items
	for _, item := range callback.Body.StkCallback.CallbackMetadata.Item {
		switch item.Name {
		case "MpesaReceiptNumber":
			if v, ok := item.Value.(string); ok {
				data.MpesaReceiptNumber = v
			}
		case "TransactionDate":
			if v, ok := item.Value.(float64); ok {
				data.TransactionDate = fmt.Sprintf("%.0f", v)
			}
		case "PhoneNumber":
			if v, ok := item.Value.(float64); ok {
				data.PhoneNumber = fmt.Sprintf("%.0f", v)
			}
		case "Amount":
			if v, ok := item.Value.(float64); ok {
				data.Amount = v
			}
		}
	}

	return data, nil
}

// QuerySTKStatusResponse is the response from STK query
type QuerySTKStatusResponse struct {
	ResponseCode       string `json:"ResponseCode"`
	ResponseDescription string `json:"ResponseDescription"`
	MerchantRequestID  string `json:"MerchantRequestID"`
	CheckoutRequestID  string `json:"CheckoutRequestID"`
	ResultCode         int    `json:"ResultCode"`
	ResultDesc         string `json:"ResultDesc"`
	MpesaReceiptNumber string
}

// QuerySTKStatus queries the status of an STK push transaction
func (c *Client) QuerySTKStatus(checkoutRequestID string) (*QuerySTKStatusResponse, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	timestamp := time.Now().Format("20060102150405")
	password := base64.StdEncoding.EncodeToString([]byte(c.Shortcode + c.Passkey + timestamp))

	payload := map[string]string{
		"BusinessShortCode": c.Shortcode,
		"Password":          password,
		"Timestamp":         timestamp,
		"CheckoutRequestID": checkoutRequestID,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := c.baseURL() + "/mpesa/stkpushquery/v1/query"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var queryResp QuerySTKStatusResponse
	if err := json.Unmarshal(body, &queryResp); err != nil {
		return nil, err
	}

	return &queryResp, nil
}
