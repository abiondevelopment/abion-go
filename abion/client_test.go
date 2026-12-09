// Copyright 2025 Abion AB
// Copyright (c) 2017 Ludovic Fernandez
// SPDX-License-Identifier: Apache-2.0 AND MIT
//
// Derived from lego (https://github.com/go-acme/lego), MIT License:
// https://github.com/go-acme/lego/tree/main/providers/dns/abion/internal
// See the NOTICE file for the full MIT License text.

package abion

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestGetZone(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		jsonResponse := `{
			  "meta": {
				"invocationId": "8d6bfe08-926a-4c28-82f3-f200f06ebe8d"
			  },
			  "data": {
				"type": "zone",
				"id": "abiontest.test",
				"attributes": {
				  "organisationId": "1234",
				  "organisationDescription": "Abion Sweden",
				  "dnsTypeDescription": "Unicast",
				  "slave": false,
				  "pending": false,
				  "deleted": false,
				  "settings": {
					"mname": "dns01.abiondns.test.",
					"refresh": 1800,
					"retry": 900,
					"expire": 1814400,
					"ttl": 3600
				  },
				  "records": {
					"@": {
					  "NS": [
						{
						  "rdata": "dns01.abiondns.test."
						},
						{
						  "rdata": "dns02.abiondns.se."
						},
						{
						  "rdata": "dns03.abiondns.se."
						}
					  ]
					},
					"test": {
					  "TXT": [
						{
						  "rdata": "2"
						}
					  ]
					}
				  },
				  "redirects": {},
				  "servers": []
				}
			  }
			}`

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Fatalf("method = %s, want GET", r.Method)
			}
			if r.URL.Path != "/v1/zones/abiontest.test" {
				t.Fatalf("path = %s, want /v1/zones/abiontest.test", r.URL.Path)
			}
			if got := r.Header.Get("X-API-KEY"); got != "test-key" {
				t.Fatalf("X-API-KEY = %q, want test-key", got)
			}
			wantAccept := "application/json"
			if got := r.Header.Get("Accept"); got != wantAccept {
				t.Fatalf("Accept = %q, want %s", got, wantAccept)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(jsonResponse))
		}))
		defer srv.Close()

		c := newTestClient(t, srv)

		z, err := c.GetZone(context.Background(), "abiontest.test")
		if err != nil {
			t.Fatalf("GetZone error: %v", err)
		}
		if z == nil {
			t.Fatalf("zone response is nil")
		}
		if z.Meta == nil {
			t.Fatalf("meta is nil")
		}
		wantInvocationID := "8d6bfe08-926a-4c28-82f3-f200f06ebe8d"
		if z.Meta.InvocationID != wantInvocationID {
			t.Fatalf("Meta.InvocationID: got %v, want %v", z.Meta.InvocationID, wantInvocationID)
		}
		if z.Data == nil {
			t.Fatalf("data is nil")
		}
		wantID := "abiontest.test"
		if z.Data.ID != wantID {
			t.Fatalf("Data.ID: got %v, want %v", z.Data.ID, wantID)
		}
		wantType := "zone"
		if z.Data.Type != wantType {
			t.Fatalf("Data.Type: got %v, want %v", z.Data.Type, wantType)
		}
		if z.Data.Attributes.Records == nil {
			t.Fatalf("records is nil")
		}
		if z.Data.Attributes.Records["@"] == nil {
			t.Fatalf("root records is nil")
		}
		if z.Data.Attributes.Records["@"]["NS"] == nil {
			t.Fatalf("root NS record is nil")
		}
		if z.Data.Attributes.Records["@"]["NS"] == nil {
			t.Fatalf("root NS record is nil")
		}
		wantRootNsData := []string{
			"dns01.abiondns.test.",
			"dns02.abiondns.se.",
			"dns03.abiondns.se.",
		}

		if len(z.Data.Attributes.Records["@"]["NS"]) != 3 {
			t.Fatalf("@ NS Record length not 3")
		}

		for i, rec := range z.Data.Attributes.Records["@"]["NS"] {
			if rec.Data != wantRootNsData[i] {
				t.Fatalf("@.NS.Data[%v]: got %v, want: %v", i, rec.Data, wantRootNsData[i])
			}
		}

		if z.Data.Attributes.Records["test"] == nil {
			t.Fatalf("test records is nil")
		}

		if len(z.Data.Attributes.Records["test"]["TXT"]) != 1 {
			t.Fatalf("test TXT Record length not 1")
		}

		wantTestTxtData := "2"
		if z.Data.Attributes.Records["test"]["TXT"][0].Data != "2" {
			t.Fatalf("test.TXT.Data: got %v, want: %v", z.Data.Attributes.Records["test"]["TXT"][0].Data, wantTestTxtData)
		}
	})

	t.Run("notFound", func(t *testing.T) {
		jsonErrorResponse := `{
		  "meta": {
			"invocationId": "e9fc4e18-a370-4615-b7fc-229e07dba448"
		  },
		  "error": {
			"status": 400,
			"message": "Zone not found: missing.example.test"
		  }
		}`

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(jsonErrorResponse))
		}))
		defer srv.Close()

		c := newTestClient(t, srv)

		_, err := c.GetZone(context.Background(), "missing.example.test")
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var apiErr *Error
		if !errors.As(err, &apiErr) {
			t.Fatalf("err type = %T", err)
		}
		if apiErr.Message != "Zone not found: missing.example.test" {
			t.Fatalf("message = %v", apiErr.Message)
		}

		if apiErr.Status != http.StatusBadRequest {
			t.Fatalf("status = %d", apiErr.Status)
		}
	})

	t.Run("unauthorized", func(t *testing.T) {
		jsonErrorResponse := `{
		  "meta": {
			"invocationId": "ad9726be-b952-4572-a93e-a08c1089d263"
		  },
		  "error": {
			"status": 401,
			"message": "Invalid api key"
		  }
		}`

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(jsonErrorResponse))
		}))
		defer srv.Close()

		c := newTestClient(t, srv)

		_, err := c.GetZone(context.Background(), "unauthorized.example.test")
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var apiErr *Error
		if !errors.As(err, &apiErr) {
			t.Fatalf("err type = %T", err)
		}
		if apiErr.Message != "Invalid api key" {
			t.Fatalf("message = %v", apiErr.Message)
		}
		if apiErr.Status != http.StatusUnauthorized {
			t.Fatalf("status = %d", apiErr.Status)
		}
	})

	t.Run("forbidden", func(t *testing.T) {
		jsonErrorResponse := `
			<!DOCTYPE html>
			<html>
			  <head>
				<title>403 You're not whitelisted. Your IP: 198.51.100.0</title>
			  </head>
			  <body>
				<h1>Error 403 You're not whitelisted. Your IP: 198.51.100.0</h1>
				<p>You're not whitelisted. Your IP: 198.51.100.0</p>
				<h3>Guru Meditation:</h3>
				<p>XID: 431695698</p>
				<hr>
				<p>Varnish cache server</p>
			  </body>
			</html>`

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(jsonErrorResponse))
		}))
		defer srv.Close()

		c := newTestClient(t, srv)

		_, err := c.GetZone(context.Background(), "forbidden.example.test")
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		var apiErr *Error
		if !errors.As(err, &apiErr) {
			t.Fatalf("err type = %T", err)
		}

		if apiErr.Message != "403 You're not whitelisted. Your IP: 198.51.100.0" {
			t.Fatalf("message = %v", apiErr.Message)
		}

		if apiErr.Status != http.StatusForbidden {
			t.Fatalf("status = %d", apiErr.Status)
		}
	})
}

// newTestClient creates a client pointing at the test server with a short timeout.
func newTestClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()

	url, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("failed to parse test server URL: %v", err)
	}

	return &Client{
		apiKey:  "test-key",
		baseURL: url,
		httpClient: &http.Client{
			Timeout:   2 * time.Second,
			Transport: srv.Client().Transport,
		},
	}
}

func TestGetZones(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		jsonResponse := `{
			"meta" : {
			  	"invocationId" : "224070a4-841d-4490-a407-0e6491a8a9e0",
				"offset" : 0,
				"limit" : 2,
				"total" : 10
			},			  
		  	"data" : [{
				"type" : "zone",
				"id" : "app.abion.test",
				"attributes" : {
				  	"organisationId" : "114248",
				  	"organisationDescription" : "Abion",
				  	"dnsTypeDescription" : "Unicast",
				  	"slave" : false,
				  	"pending" : false,
				  	"deleted" : false
				}
			  }, {
				"type" : "zone",
				"id" : "asdf.test",
				"attributes" : {
				  "organisationId" : "114248",
				  "organisationDescription" : "Abion",
				  "dnsTypeDescription" : "Unicast",
				  "slave" : false,
				  "pending" : false,
				  "deleted" : false
				}
			  }]
			}`

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Fatalf("method = %s, want GET", r.Method)
			}
			if r.URL.Path != "/v1/zones" {
				t.Fatalf("path = %s, want /v1/zones", r.URL.Path)
			}

			queryParams := r.URL.Query()
			if len(queryParams) != 2 {
				t.Fatalf("unexpected number of query params: got %d, want 2", len(queryParams))
			}
			wantOffset := "0"
			if got := queryParams.Get("offset"); got != wantOffset {
				t.Fatalf("offset = %q, want %q", got, wantOffset)
			}
			wantRequestLimit := "2"
			if got := queryParams.Get("limit"); got != wantRequestLimit {
				t.Fatalf("limit = %q, want %q", got, wantRequestLimit)
			}

			wantAccept := "application/json"
			if got := r.Header.Get("Accept"); got != wantAccept {
				t.Fatalf("Accept = %q, want %s", got, wantAccept)
			}
			wantAPIKey := "test-key"
			if got := r.Header.Get("X-API-KEY"); got != wantAPIKey {
				t.Fatalf("X-API-KEY = %q, want %s", got, wantAPIKey)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(jsonResponse))
		}))
		defer srv.Close()

		c := newTestClient(t, srv)

		z, err := c.GetZones(context.Background(), &PaginationRequest{
			Offset: 0,
			Limit:  2,
		})
		if err != nil {
			t.Fatalf("GetZones error: %v", err)
		}
		if z == nil {
			t.Fatalf("zones response is nil")
		}
		if z.Meta == nil {
			t.Fatalf("meta is nil")
		}
		wantInvocationID := "224070a4-841d-4490-a407-0e6491a8a9e0"
		if z.Meta.InvocationID != wantInvocationID {
			t.Fatalf("Meta.InvocationID: got %v, want %v", z.Meta.InvocationID, wantInvocationID)
		}
		wantOffset := 0
		if z.Meta.Offset != wantOffset {
			t.Fatalf("Meta.Offset: got %v, want %v", z.Meta.Offset, wantOffset)
		}
		wantLimit := 2
		if z.Meta.Limit != wantLimit {
			t.Fatalf("Meta.Limit: got %v, want %v", z.Meta.Limit, wantLimit)
		}
		wantTotal := 10
		if z.Meta.Total != wantTotal {
			t.Fatalf("Meta.Total: got %v, want %v", z.Meta.Total, wantTotal)
		}

		if z.Data == nil {
			t.Fatalf("data is nil")
		}
		wantType := "zone"
		if z.Data[0].Type != wantType {
			t.Fatalf("Data[0].Type: got %v, want %v", z.Data[0].Type, wantType)
		}
		wantID := "app.abion.test"
		if z.Data[0].ID != wantID {
			t.Fatalf("Data[0].ID: got %v, want %v", z.Data[0].ID, wantID)
		}
		wantOrgID := "114248"
		if z.Data[0].Attributes.OrganisationID != wantOrgID {
			t.Fatalf("Data[0].Attributes.OrganisationID: got %v, want %v", z.Data[0].Attributes.OrganisationID, wantOrgID)
		}
		wantOrgDesc := "Abion"
		if z.Data[0].Attributes.OrganisationDescription != wantOrgDesc {
			t.Fatalf("Data[0].Attributes.OrganisationDescription: got %v, want %v", z.Data[0].Attributes.OrganisationDescription, wantOrgDesc)
		}
		wantDNSTypeDesc := "Unicast"
		if z.Data[0].Attributes.DNSTypeDescription != wantDNSTypeDesc {
			t.Fatalf("Data[0].Attributes.DNSTypeDescription: got %v, want %v", z.Data[0].Attributes.DNSTypeDescription, wantDNSTypeDesc)
		}
	})
}

func TestPatchZone(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		jsonResponse := `{
  "meta" : {
    "invocationId" : "4fe2483a-7c72-4016-b3ad-87f17f2ab4f9"
  },
  "data" : {
    "type" : "zone",
    "id" : "testabion.test",
    "attributes" : {
      "organisationId" : "113882",
      "organisationDescription" : "Abion",
      "dnsTypeDescription" : "Unicast",
      "slave" : false,
      "pending" : false,
      "deleted" : false,
      "settings" : {
        "mname" : "dns01.dipcon.com.",
        "refresh" : 14400,
        "retry" : 3600,
        "expire" : 1814400,
        "ttl" : 3600
      },
      "records" : {
        "@" : {
          "NS" : [ {
            "rdata" : "dns01.abion.test."
          }, {
            "rdata" : "dns02.abion.test."
          } ]
        },
        "_acme-challenge" : {
          "TXT" : [ {
            "rdata" : "_dizk6hsE4SkyANhdNl4eSZOHiDdodU1zxcIw7oALMc"
          } ]
        }
      },
      "redirects" : { },
      "servers" : [ ]
    }
  }
}`

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPatch {
				t.Fatalf("method = %s, want PATCH", r.Method)
			}
			if r.URL.Path != "/v1/zones/testabion.test" {
				t.Fatalf("path = %s, want /v1/zones/testabion.test", r.URL.Path)
			}

			wantAPIKey := "test-key"
			if got := r.Header.Get("X-API-KEY"); got != wantAPIKey {
				t.Fatalf("X-API-KEY = %q, want %s", got, wantAPIKey)
			}
			wantAccept := "application/json"
			if got := r.Header.Get("Accept"); got != wantAccept {
				t.Fatalf("Accept = %q, want %s", got, wantAccept)
			}
			wantContentType := "application/json"
			if got := r.Header.Get("Content-Type"); got != wantContentType {
				t.Fatalf("Content-Type = %q, want %s", got, wantContentType)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(jsonResponse))
		}))
		defer srv.Close()

		ttl := 300
		zoneReq := ZoneRequest{
			Data: Zone{
				Type: "zone",
				ID:   "testabion.test.",
				Attributes: Attributes{
					Records: map[string]map[string][]Record{
						"_acme-challenge": {
							"TXT": []Record{
								{TTL: &ttl, Data: "_dizk6hsE4SkyANhdNl4eSZOHiDdodU1zxcIw7oALMc"},
							},
						},
					},
				},
			},
		}

		c := newTestClient(t, srv)

		z, err := c.PatchZone(context.Background(), "testabion.test", zoneReq)
		if err != nil {
			t.Fatalf("Patch zone error: %v", err)
		}

		if z.Data.Attributes.Records["_acme-challenge"]["TXT"][0].Data != "_dizk6hsE4SkyANhdNl4eSZOHiDdodU1zxcIw7oALMc" {
			t.Fatalf("test.TXT.Data: got %v, want: %v", z.Data.Attributes.Records["_acme-challenge"]["TXT"][0].Data, "_dizk6hsE4SkyANhdNl4eSZOHiDdodU1zxcIw7oALMc")
		}
	})
}
