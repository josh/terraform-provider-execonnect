package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
)

type client struct {
	http    *http.Client
	baseURL string
}

type endpoint struct {
	Name          string `json:"name"`
	URL           string `json:"url"`
	TLSServerName string `json:"tls_server_name,omitempty"`
}

type controlResponse struct {
	Endpoints []endpoint `json:"endpoints"`
	Error     *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func newSocketClient(socket string) *client {
	return &client{
		http: &http.Client{Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "unix", socket)
			},
		}},
		baseURL: "http://unix",
	}
}

func newHTTPClient(baseURL string) *client {
	return &client{http: &http.Client{}, baseURL: strings.TrimSuffix(baseURL, "/")}
}

func (c *client) list(ctx context.Context) ([]endpoint, error) {
	return c.do(ctx, http.MethodGet, "/endpoints", nil)
}

func (c *client) mutate(ctx context.Context, op string, in any) error {
	_, err := c.do(ctx, http.MethodPost, "/endpoints/"+op, in)
	return err
}

func (c *client) do(ctx context.Context, method, path string, in any) ([]endpoint, error) {
	var body bytes.Buffer
	if in != nil {
		if err := json.NewEncoder(&body).Encode(in); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, &body)
	if err != nil {
		return nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out controlResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("%s %s: %s: %w", method, path, resp.Status, err)
	}
	if out.Error != nil {
		return nil, fmt.Errorf("%s %s: %s: %s", method, path, out.Error.Code, out.Error.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: %s", method, path, resp.Status)
	}
	return out.Endpoints, nil
}
