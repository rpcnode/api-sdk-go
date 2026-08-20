// Package rpcnode is the official Go client for the RpcNode Public API:
// dedicated fullnode RPC endpoints (Ethereum, Solana, Bitcoin, Tron, BNB Chain,
// Polygon, Arbitrum, Optimism, Base, and more), HMAC-signed merchant HTTP,
// address watch webhooks, and crypto payments.
package rpcnode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const Version = "0.1.0"

var defaultHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type Client struct {
	BaseURL    string
	APIKey     string
	Secret     string
	HTTPClient *http.Client
}

type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("rpcnode api %d: %s", e.Status, e.Message)
}

func NewClient(baseURL, apiKey, secret string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		APIKey:     apiKey,
		Secret:     secret,
		HTTPClient: defaultHTTPClient,
	}
}

func (c *Client) query(params map[string]any) string {
	if len(params) == 0 {
		return ""
	}

	v := url.Values{}

	for key, val := range params {
		if val == nil {
			continue
		}

		if b, ok := val.(bool); ok {
			if b {
				v.Set(key, "1")
			} else {
				v.Set(key, "0")
			}

			continue
		}

		v.Set(key, fmt.Sprint(val))
	}

	enc := v.Encode()

	if enc == "" {
		return ""
	}

	return "?" + enc
}

func (c *Client) Request(method, path string, bodyObj any) (map[string]any, error) {
	body := ""

	if bodyObj != nil {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)

		if err := enc.Encode(bodyObj); err != nil {
			return nil, err
		}

		body = strings.TrimSuffix(buf.String(), "\n")
	}

	signed := SignRequest(c.APIKey, c.Secret, method, path, body, 0)
	req, err := http.NewRequest(strings.ToUpper(method), c.BaseURL+signed.RequestPath, bytes.NewBufferString(body))
	if err != nil {
		return nil, err
	}

	for k, v := range signed.Headers {
		req.Header.Set(k, v)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "rpcnode-sdk-go/"+Version)

	if body == "" {
		req.Body = http.NoBody
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = defaultHTTPClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return nil, &APIError{Status: resp.StatusCode, Message: "Redirects are not followed", Body: nil}
	}

	var parsed map[string]any

	if len(raw) == 0 {
		parsed = map[string]any{"ok": true}
	} else if err := json.Unmarshal(raw, &parsed); err != nil {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, &APIError{Status: resp.StatusCode, Message: resp.Status, Body: string(raw)}
		}

		return nil, &APIError{Status: resp.StatusCode, Message: "Invalid JSON response", Body: string(raw)}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := resp.Status

		if e, ok := parsed["error"].(string); ok && e != "" {
			msg = e
		}

		return nil, &APIError{Status: resp.StatusCode, Message: msg, Body: parsed}
	}

	return parsed, nil
}

func (c *Client) GetAccount() (map[string]any, error) {
	return c.Request("GET", "/v1/account", nil)
}

func (c *Client) GetAccountUsage(days int) (map[string]any, error) {
	return c.Request("GET", "/v1/account/usage"+c.query(map[string]any{"days": days}), nil)
}

func (c *Client) ListEndpoints() (map[string]any, error) {
	return c.Request("GET", "/v1/endpoints", nil)
}

func (c *Client) ListAvailableNetworks() (map[string]any, error) {
	return c.Request("GET", "/v1/endpoints/available-networks", nil)
}

func (c *Client) GetWorkspaceUsage(days *int) (map[string]any, error) {
	params := map[string]any{}

	if days != nil {
		params["days"] = *days
	}

	return c.Request("GET", "/v1/endpoints/usage"+c.query(params), nil)
}

func (c *Client) CreateEndpoint(body map[string]any) (map[string]any, error) {
	return c.Request("POST", "/v1/endpoints", body)
}

func (c *Client) GetEndpointUsage(id int, days *int) (map[string]any, error) {
	params := map[string]any{}

	if days != nil {
		params["days"] = *days
	}

	return c.Request("GET", fmt.Sprintf("/v1/endpoints/%d/usage%s", id, c.query(params)), nil)
}

func (c *Client) UpdateEndpointStatus(id int, status string) (map[string]any, error) {
	return c.Request("PATCH", fmt.Sprintf("/v1/endpoints/%d/status", id), map[string]any{"status": status})
}

func (c *Client) UpdateEndpointAllowedIPs(id int, allowedIPs []string) (map[string]any, error) {
	return c.Request("PATCH", fmt.Sprintf("/v1/endpoints/%d/allowed-ips", id), map[string]any{"allowed_ips": allowedIPs})
}

func (c *Client) GetAddressWatchAccount() (map[string]any, error) {
	return c.Request("GET", "/v1/address-watch/account", nil)
}

func (c *Client) ListAddresses(params map[string]any) (map[string]any, error) {
	return c.Request("GET", "/v1/address-watch/addresses"+c.query(params), nil)
}

func (c *Client) AddAddress(networkSlug, address string) (map[string]any, error) {
	return c.Request("POST", "/v1/address-watch/addresses", map[string]any{
		"network_slug": networkSlug,
		"address":      address,
	})
}

func (c *Client) DeleteAddress(watchID string) (map[string]any, error) {
	return c.Request("DELETE", "/v1/address-watch/addresses", map[string]any{"watch_id": watchID})
}

func (c *Client) ListEvents(params map[string]any) (map[string]any, error) {
	return c.Request("GET", "/v1/address-watch/events"+c.query(params), nil)
}

func (c *Client) GetWebhook() (map[string]any, error) {
	return c.Request("GET", "/v1/address-watch/webhook", nil)
}

func (c *Client) SetWebhook(body map[string]any) (map[string]any, error) {
	return c.Request("PUT", "/v1/address-watch/webhook", body)
}

func (c *Client) ListPayments(params map[string]any) (map[string]any, error) {
	return c.Request("GET", "/v1/payments"+c.query(params), nil)
}

func (c *Client) CreatePayment(body map[string]any) (map[string]any, error) {
	return c.Request("POST", "/v1/payments", body)
}

func (c *Client) GetPayment(paymentID string) (map[string]any, error) {
	return c.Request("GET", "/v1/payments/"+url.PathEscape(paymentID), nil)
}

// GetPaymentByOrderID returns payment status by merchant order_id (same shape as GetPayment).
func (c *Client) GetPaymentByOrderID(orderID string) (map[string]any, error) {
	return c.Request("GET", "/v1/payments/orders/"+url.PathEscape(orderID), nil)
}

func (c *Client) ListNetworkTokens(networkSlug string, includeNative bool) (map[string]any, error) {
	return c.Request("GET", "/v1/network-tokens"+c.query(map[string]any{
		"network_slug":   networkSlug,
		"include_native": includeNative,
	}), nil)
}
