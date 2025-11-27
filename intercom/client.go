package intercom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	BaseURL    = "https://api.intercom.io"
	APIVersion = "2.14"
)

type Client struct {
	Token      string
	HTTPClient *http.Client
	BaseURL    string
}

func NewClient(token string) *Client {
	return &Client{
		Token: token,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		BaseURL: BaseURL,
	}
}

type ErrorResponse struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
	Errors    []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

func (e *ErrorResponse) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("Intercom Error: %s - %s", e.Errors[0].Code, e.Errors[0].Message)
	}
	return "Unknown Intercom Error"
}

func (c *Client) do(req *http.Request, v interface{}) error {
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Intercom-Version", APIVersion)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Handle Rate Limiting (Simple Retry)
	if resp.StatusCode == 429 {
		// Check Retry-After header?
		time.Sleep(2 * time.Second)
		return c.do(req, v)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err == nil && len(errResp.Errors) > 0 {
			return &errResp
		}
		return fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	if v != nil {
		if err := json.Unmarshal(body, v); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

func (c *Client) Get(path string, query map[string]string, v interface{}) error {
	req, err := http.NewRequest("GET", c.BaseURL+path, nil)
	if err != nil {
		return err
	}

	q := req.URL.Query()
	for k, val := range query {
		q.Add(k, val)
	}
	req.URL.RawQuery = q.Encode()

	return c.do(req, v)
}

func (c *Client) Post(path string, body interface{}, v interface{}) error {
	var buf io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return err
		}
		buf = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest("POST", c.BaseURL+path, buf)
	if err != nil {
		return err
	}

	return c.do(req, v)
}

func (c *Client) Put(path string, body interface{}, v interface{}) error {
	var buf io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return err
		}
		buf = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest("PUT", c.BaseURL+path, buf)
	if err != nil {
		return err
	}

	return c.do(req, v)
}

func (c *Client) Delete(path string) error {
	req, err := http.NewRequest("DELETE", c.BaseURL+path, nil)
	if err != nil {
		return err
	}
	return c.do(req, nil)
}
