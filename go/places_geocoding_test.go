package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

const (
	geocodedPlaceFixture = `{"attribution":"© Mapbox","features":[{"id":"village-id","geometry":{"coordinates":[-2.54,51.31]},"properties":{"mapbox_id":"village-id","feature_type":"place","name":"Hinton Blewett","place_formatted":"Somerset, England, United Kingdom","match_code":{"confidence":"exact"}}}]}`
	geocodedMultiFixture = `{"attribution":"© Mapbox","features":[{"id":"newport-wales","geometry":{"coordinates":[-2.99,51.58]},"properties":{"mapbox_id":"newport-wales","feature_type":"place","name":"Newport","place_formatted":"Wales, United Kingdom","match_code":{"confidence":"high"}}},{"id":"newport-iow","geometry":{"coordinates":[-1.29,50.70]},"properties":{"mapbox_id":"newport-iow","feature_type":"place","name":"Newport","place_formatted":"Isle of Wight, England, United Kingdom","match_code":{"confidence":"high"}}}]}`
	geocodedExactFixture = `{"attribution":"© Mapbox","features":[{"id":"newport-wales","geometry":{"coordinates":[-2.99,51.58]},"properties":{"mapbox_id":"newport-wales","feature_type":"place","name":"Newport","place_formatted":"Wales, United Kingdom","match_code":{"confidence":"exact"}}},{"id":"newport-iow","geometry":{"coordinates":[-1.29,50.70]},"properties":{"mapbox_id":"newport-iow","feature_type":"place","name":"Newport","place_formatted":"Isle of Wight, England, United Kingdom","match_code":{"confidence":"medium"}}}]}`
	geocodedTwoExacts    = `{"attribution":"© Mapbox","features":[{"id":"newport-wales","geometry":{"coordinates":[-2.99,51.58]},"properties":{"mapbox_id":"newport-wales","feature_type":"place","name":"Newport","place_formatted":"Wales, United Kingdom","match_code":{"confidence":"exact"}}},{"id":"newport-ri","geometry":{"coordinates":[-71.31,41.49]},"properties":{"mapbox_id":"newport-ri","feature_type":"place","name":"Newport","place_formatted":"Rhode Island, United States","match_code":{"confidence":"exact"}}}]}`
)

func TestResolveSearchFavouriteRequestParametersAndClearMatch(t *testing.T) {
	t.Parallel()
	p := newPlaceClient("secret-token")
	p.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		query := r.URL.Query()
		if r.URL.Host != "api.mapbox.com" || r.URL.Path != "/search/geocode/v6/forward" {
			t.Fatal("wrong geocoding lookup endpoint", r.URL.Path)
		}
		if query.Get("q") != "Hinton Blewett" || query.Get("autocomplete") != "false" || query.Get("limit") != "5" {
			t.Fatal("unexpected geocoding query parameters", query)
		}
		if query.Has("proximity") || query.Has("permanent") || query.Has("session_token") {
			t.Fatal("saved search lookup must not send proximity, permanent or session_token", query)
		}
		if query.Get("access_token") != p.token {
			t.Fatal("lookup lost its credential")
		}
		return locationResponse(geocodedPlaceFixture), nil
	})
	resolution, err := p.resolveSearchFavourite(t.Context(), " Hinton Blewett ")
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Clear == nil || len(resolution.Matches) != 1 {
		t.Fatalf("expected single clear match, got %+v", resolution)
	}
	loc := *resolution.Clear
	if loc.Name != "Hinton Blewett, Somerset, England, United Kingdom" || loc.Source != placeSourceMapboxTemporary {
		t.Fatalf("unexpected resolved location: %+v", loc)
	}
	if loc.Attribution != "© Mapbox" || loc.Lat != 51.31 || loc.Lon != -2.54 || loc.ProviderID != "village-id" {
		t.Fatalf("resolved location lost details: %+v", loc)
	}
}

func TestResolveSearchFavouriteDisambiguation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		body        string
		wantClear   bool
		wantMatches int
	}{
		{name: "single result is clear", body: geocodedPlaceFixture, wantClear: true, wantMatches: 1},
		{name: "unique exact top match is clear", body: geocodedExactFixture, wantClear: true, wantMatches: 2},
		{name: "multiple high matches require choice", body: geocodedMultiFixture, wantClear: false, wantMatches: 2},
		{name: "two exact matches require choice", body: geocodedTwoExacts, wantClear: false, wantMatches: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newPlaceClient("secret-token")
			p.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
				return locationResponse(tt.body), nil
			})
			resolution, err := p.resolveSearchFavourite(t.Context(), "Newport")
			if err != nil {
				t.Fatal(err)
			}
			if (resolution.Clear != nil) != tt.wantClear {
				t.Fatalf("Clear = %v, wantClear = %v", resolution.Clear, tt.wantClear)
			}
			if len(resolution.Matches) != tt.wantMatches {
				t.Fatalf("len(Matches) = %d, want %d", len(resolution.Matches), tt.wantMatches)
			}
		})
	}
}

func TestResolveSearchFavouriteErrorsAndFiltering(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		query  string
		body   string
		status int
	}{
		{name: "empty query", query: "   ", body: geocodedPlaceFixture},
		{name: "no features", query: "Nowhere", body: `{"features":[]}`},
		{name: "only venue", query: "Cafe", body: strings.ReplaceAll(geocodedPlaceFixture, `"feature_type":"place"`, `"feature_type":"poi"`)},
		{name: "only category", query: "Food", body: strings.ReplaceAll(geocodedPlaceFixture, `"feature_type":"place"`, `"feature_type":"category"`)},
		{name: "invalid coordinates", query: "Bad", body: strings.ReplaceAll(geocodedPlaceFixture, "51.31", "91")},
		{name: "missing coordinates", query: "Null", body: strings.ReplaceAll(geocodedPlaceFixture, "[-2.54,51.31]", "[null,null]")},
		{name: "missing credits", query: "NoCredit", body: strings.ReplaceAll(geocodedPlaceFixture, "© Mapbox", "")},
		{name: "account denied", query: "Newport", status: http.StatusForbidden},
		{name: "rate limited", query: "Newport", status: http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newPlaceClient("secret-token")
			var requests int
			p.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
				requests++
				response := locationResponse(tt.body)
				if tt.status != 0 {
					response.StatusCode = tt.status
				}
				return response, nil
			})
			_, err := p.resolveSearchFavourite(t.Context(), tt.query)
			if err == nil || strings.Contains(err.Error(), "secret-token") {
				t.Fatalf("invalid lookup accepted or token exposed: %v", err)
			}
			if strings.TrimSpace(tt.query) == "" && requests != 0 {
				t.Fatal("empty query made a network request")
			}
		})
	}
}

func TestResolveSearchFavouriteCancellation(t *testing.T) {
	t.Parallel()
	p := newPlaceClient("secret-token")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		return nil, r.Context().Err()
	})
	_, err := p.resolveSearchFavourite(ctx, "Newport, Wales")
	if err == nil {
		t.Fatal("cancelled lookup should fail")
	}
}
