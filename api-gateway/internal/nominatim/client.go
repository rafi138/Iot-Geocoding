package nominatim

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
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

// Reverse proxies a reverse geocode request to Nominatim
func (c *Client) Reverse(lat, lon float64) (map[string]interface{}, error) {
	u, _ := url.Parse(c.BaseURL + "/reverse")
	q := u.Query()
	q.Set("format", "json")
	q.Set("lat", strconv.FormatFloat(lat, 'f', -1, 64))
	q.Set("lon", strconv.FormatFloat(lon, 'f', -1, 64))
	q.Set("zoom", "18")
	q.Set("addressdetails", "1")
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

// Search proxies a search request to Nominatim
func (c *Client) Search(query string) ([]map[string]interface{}, error) {
	u, _ := url.Parse(c.BaseURL + "/search")
	q := u.Query()
	q.Set("format", "json")
	q.Set("q", query)
	q.Set("polygon", "0")
	q.Set("addressdetails", "1")
	q.Set("limit", "10")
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
