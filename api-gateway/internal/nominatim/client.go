package nominatim

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Reverse proxies a reverse geocode request to Nominatim with all parameters
func (c *Client) Reverse(params url.Values) (map[string]interface{}, error) {
	u, _ := url.Parse(c.BaseURL + "/reverse")
	q := u.Query()
	for k, vs := range params {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	// Ensure format is json for our proxy
	if q.Get("format") == "" {
		q.Set("format", "json")
	}
	u.RawQuery = q.Encode()

	body, err := c.doRequest(u.String())
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Search proxies a search request to Nominatim with all parameters
func (c *Client) Search(params url.Values) ([]map[string]interface{}, error) {
	u, _ := url.Parse(c.BaseURL + "/search")
	q := u.Query()
	for k, vs := range params {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	// Ensure format is json for our proxy
	if q.Get("format") == "" {
		q.Set("format", "json")
	}
	u.RawQuery = q.Encode()

	body, err := c.doRequest(u.String())
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Lookup proxies a lookup request to Nominatim
func (c *Client) Lookup(params url.Values) ([]map[string]interface{}, error) {
	u, _ := url.Parse(c.BaseURL + "/lookup")
	q := u.Query()
	for k, vs := range params {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	if q.Get("format") == "" {
		q.Set("format", "json")
	}
	u.RawQuery = q.Encode()

	body, err := c.doRequest(u.String())
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) doRequest(rawURL string) ([]byte, error) {
	resp, err := c.HTTPClient.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("nominatim returned %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}
