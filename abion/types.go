// Copyright 2025 Abion AB
// Copyright (c) 2017 Ludovic Fernandez
// SPDX-License-Identifier: Apache-2.0 AND MIT
//
// Derived from lego (https://github.com/go-acme/lego), MIT License:
// https://github.com/go-acme/lego/tree/main/providers/dns/abion/internal
// See the NOTICE file for the full MIT License text.

package abion

import "fmt"

// ZoneRequest wraps a Zone in the JSON:API request format.
type ZoneRequest struct {
	Data Zone `json:"data,omitempty"`
}

// Pagination contains pagination response metadata for list endpoints.
type Pagination struct {
	Offset int `json:"offset,omitempty" url:"offset"`
	Limit  int `json:"limit,omitempty" url:"limit"`
	Total  int `json:"total,omitempty" url:"total"`
}

// PaginationRequest contains pagination metadata for list requests.
type PaginationRequest struct {
	Offset int `json:"offset,omitempty" url:"offset"`
	Limit  int `json:"limit,omitempty" url:"limit"`
}

// APIResponse represents a generic Abion API response envelope.
type APIResponse[T any] struct {
	Meta  *Metadata `json:"meta,omitempty"`
	Data  T         `json:"data,omitempty"`
	Error *Error    `json:"error,omitempty"`
}

// Metadata contains request metadata returned by the API.
type Metadata struct {
	InvocationID string `json:"invocationId,omitempty"`
	*Pagination
}

// Zone represents a DNS zone resource in the Abion API.
type Zone struct {
	Type       string     `json:"type,omitempty"`
	ID         string     `json:"id,omitempty"`
	Attributes Attributes `json:"attributes,omitempty"`
}

// Attributes holds the detailed properties of a Zone.
type Attributes struct {
	OrganisationID          string                         `json:"organisationId,omitempty"`
	OrganisationDescription string                         `json:"organisationDescription,omitempty"`
	DNSTypeDescription      string                         `json:"dnsTypeDescription,omitempty"`
	Slave                   bool                           `json:"slave,omitempty"`
	Pending                 bool                           `json:"pending,omitempty"`
	Deleted                 bool                           `json:"deleted,omitempty"`
	Settings                *Settings                      `json:"settings,omitempty"`
	Records                 map[string]map[string][]Record `json:"records,omitempty"`
	Redirects               map[string][]Redirect          `json:"redirects,omitempty"`
}

// Settings contains SOA and TTL configuration for a Zone.
type Settings struct {
	MName   string `json:"mname,omitempty"`
	Refresh int    `json:"refresh,omitempty"`
	Expire  int    `json:"expire,omitempty"`
	TTL     int    `json:"ttl,omitempty"`
}

// Record represents a single DNS record in a Zone.
type Record struct {
	TTL      *int    `json:"ttl,omitempty"`
	Data     string  `json:"rdata,omitempty"`
	Comments *string `json:"comments,omitempty"`
}

// Redirect represents an HTTP redirect configuration for a Zone.
type Redirect struct {
	Path        string `json:"path"`
	Destination string `json:"destination"`
	Status      int    `json:"status"`
	Slugs       bool   `json:"slugs"`
	Certificate bool   `json:"certificate"`
}

// Error represents an error returned by the Abion API.
type Error struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("api error: status=%d, message=%s", e.Status, e.Message)
}
