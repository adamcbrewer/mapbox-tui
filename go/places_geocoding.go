package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const geocodingCredit = "© Mapbox"

type geocodeResolution struct {
	Clear   *placeLocation
	Matches []placeLocation
}

// Resolve a saved search query with one fresh Temporary Geocoding request,
// autocomplete off and no proximity bias from the current map centre.
func (p *placeClient) resolveSearchFavourite(ctx context.Context, query string) (geocodeResolution, error) {
	if p.token == "" {
		return geocodeResolution{}, fmt.Errorf("%s", mapboxTokenMissing)
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return geocodeResolution{}, fmt.Errorf("saved search query is empty")
	}
	params := url.Values{
		"q":            {trimmed},
		"access_token": {p.token},
		"autocomplete": {"false"},
		"limit":        {"5"},
	}
	var response struct {
		Attribution string `json:"attribution"`
		Features    []struct {
			ID       string `json:"id"`
			Geometry struct {
				Coordinates []*float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties struct {
				ID        string `json:"mapbox_id"`
				Type      string `json:"feature_type"`
				Name      string `json:"name"`
				Preferred string `json:"name_preferred"`
				Full      string `json:"full_address"`
				Context   string `json:"place_formatted"`
				MatchCode struct {
					Confidence string `json:"confidence"`
				} `json:"match_code"`
			} `json:"properties"`
		} `json:"features"`
	}
	endpoint := "https://api.mapbox.com/search/geocode/v6/forward?" + params.Encode()
	if err := p.getJSON(ctx, endpoint, &response); err != nil {
		if status, ok := errors.AsType[placeHTTPError](err); ok && status == http.StatusForbidden {
			return geocodeResolution{}, fmt.Errorf("saved search needs Mapbox Geocoding access (HTTP 403)")
		}
		return geocodeResolution{}, fmt.Errorf("saved search lookup failed: %w", err)
	}
	if len(response.Features) == 0 {
		return geocodeResolution{}, fmt.Errorf("no matching places found for %q", trimmed)
	}
	credit := strings.TrimSpace(cleanPlaceText(response.Attribution))
	if credit == "" {
		return geocodeResolution{}, fmt.Errorf("Mapbox returned incomplete place details")
	}
	matches := make([]placeLocation, 0, len(response.Features))
	confidences := make([]string, 0, len(response.Features))
	for _, feature := range response.Features {
		if feature.Properties.Type == "poi" || feature.Properties.Type == "category" {
			continue
		}
		coords := feature.Geometry.Coordinates
		complete := len(coords) == 2 && coords[0] != nil && coords[1] != nil
		if !complete || !validLocation(*coords[0], *coords[1]) {
			continue
		}
		name := feature.Properties.Full
		if name == "" {
			name = feature.Properties.Preferred
			if name == "" {
				name = feature.Properties.Name
			}
			if placeContext := feature.Properties.Context; placeContext != "" && placeContext != name {
				name = strings.Trim(name+", "+placeContext, ", ")
			}
		}
		name = strings.TrimSpace(cleanPlaceText(name))
		if name == "" {
			continue
		}
		id := feature.Properties.ID
		if id == "" {
			id = feature.ID
		}
		matches = append(matches, placeLocation{
			Name:        name,
			Lon:         *coords[0],
			Lat:         *coords[1],
			Source:      placeSourceMapboxTemporary,
			ProviderID:  id,
			Attribution: credit,
		})
		confidences = append(confidences, strings.ToLower(strings.TrimSpace(feature.Properties.MatchCode.Confidence)))
	}
	if len(matches) == 0 {
		return geocodeResolution{}, fmt.Errorf("no matching places found for %q", trimmed)
	}
	if len(matches) == 1 {
		clearMatch := matches[0]
		return geocodeResolution{Clear: &clearMatch, Matches: matches}, nil
	}
	if confidences[0] == "exact" && !hasExactMatch(confidences[1:]) {
		clearMatch := matches[0]
		return geocodeResolution{Clear: &clearMatch, Matches: matches}, nil
	}
	return geocodeResolution{Matches: matches}, nil
}

func hasExactMatch(confidences []string) bool {
	for _, confidence := range confidences {
		if confidence == "exact" {
			return true
		}
	}
	return false
}
