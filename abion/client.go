// Copyright 2025 Abion AB
// Copyright (c) 2017 Ludovic Fernandez
// SPDX-License-Identifier: Apache-2.0 AND MIT
//
// Derived from lego (https://github.com/go-acme/lego), MIT License:
// https://github.com/go-acme/lego/tree/main/providers/dns/abion/internal
// See the NOTICE file for the full MIT License text.

// Package abion provides a client for interacting with the Abion Core API.
// It includes types for zones, records, redirects, and a client to query and update DNS data.
package abion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/net/html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	querystring "github.com/google/go-querystring/query"
)

const apiKeyHeader = "X-API-KEY"

// Client is the Abion API client.
type Client struct {
	apiKey     string
	baseURL    *url.URL
	httpClient *http.Client
}

// NewAbionClient Creates a new Client.
func NewAbionClient(host string, apiKey string, timeout int) (*Client, error) {
	baseURL, err := url.Parse(host)

	if err != nil {
		return nil, err
	}

	return &Client{
		apiKey:     apiKey,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: time.Duration(timeout) * time.Second},
	}, nil
}

// GetZones Lists all the zones your session can access.
func (c *Client) GetZones(ctx context.Context, page *PaginationRequest) (*APIResponse[[]Zone], error) {
	endpoint := c.baseURL.JoinPath("v1", "zones")

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return nil, err
	}

	if page != nil {
		v, errQ := querystring.Values(page)
		if errQ != nil {
			return nil, errQ
		}

		req.URL.RawQuery = v.Encode()
	}

	results := &APIResponse[[]Zone]{}

	if err := c.do(req, results); err != nil {
		return nil, err
	}

	return results, nil
}

// GetZone Returns the full information on a single zone.
func (c *Client) GetZone(ctx context.Context, name string) (*APIResponse[*Zone], error) {
	endpoint := c.baseURL.JoinPath("v1", "zones", name)

	req, err := newJSONRequest(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return nil, err
	}

	results := &APIResponse[*Zone]{}

	if err := c.do(req, results); err != nil {
		return nil, fmt.Errorf("could not get zone %s: %w", name, err)
	}

	return results, nil
}

// PatchZone Updates a zone by patching it according to JSON Merge Patch format (RFC 7396).
func (c *Client) PatchZone(ctx context.Context, name string, requestBody ZoneRequest) (*APIResponse[*Zone], error) {

	endpoint := c.baseURL.JoinPath("v1", "zones", name)

	req, err := newJSONRequest(ctx, http.MethodPatch, endpoint, requestBody)
	if err != nil {
		return nil, err
	}

	results := &APIResponse[*Zone]{}

	if err := c.do(req, results); err != nil {
		return nil, fmt.Errorf("could not update zone %s: %w", name, err)
	}

	return results, nil
}

func (c *Client) do(req *http.Request, result any) error {
	req.Header.Set(apiKeyHeader, c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return parseError(resp)
	}

	if result == nil {
		return nil
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body %w", err)
	}

	err = json.Unmarshal(raw, result)
	if err != nil {
		return fmt.Errorf("error unmarshalling response %w", err)
	}

	return nil
}

func newJSONRequest(ctx context.Context, method string, endpoint *url.URL, payload any) (*http.Request, error) {
	buf := new(bytes.Buffer)

	if payload != nil {
		err := json.NewEncoder(buf).Encode(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to create request json body: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), buf)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req, nil
}

func parseError(resp *http.Response) error {
	raw, _ := io.ReadAll(resp.Body)

	zResp := &APIResponse[any]{}
	err := json.Unmarshal(raw, zResp)
	if err != nil {

		err2 := tryParseHTMLError(resp, raw)
		if err2 != nil {
			return &Error{
				Status:  403,
				Message: err2.Error(),
			}
		}

		return err
	}

	return zResp.Error
}

func tryParseHTMLError(resp *http.Response, raw []byte) error {

	// Handle special whitelist error
	if strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		// Parse the HTML response to extract the title
		doc, err2 := html.Parse(strings.NewReader(string(raw)))
		if err2 != nil {
			return err2
		}

		// Traverse the HTML tree to find the <title> tag
		var title string
		var traverseTitle func(*html.Node)
		traverseTitle = func(n *html.Node) {
			if n.Type == html.ElementNode && n.Data == "title" {
				// Extract the title content
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.TextNode {
						title = c.Data
						break
					}
				}
			}
			// Continue traversing the child nodes
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				traverseTitle(c)
			}
		}

		// Start traversing from the root node
		traverseTitle(doc)

		if title != "" {
			// Return the error message with the title
			return fmt.Errorf("%s", title)
		}
	}
	return nil
}
