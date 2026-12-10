package main

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type favouriteLookupResult struct {
	id         uint64
	owner      string
	resolution geocodeResolution
	err        error
}

func (m *viewer) cancelPendingFavouriteLookup() {
	m.favourites.lookupID++
	if m.favourites.lookupCancel != nil {
		m.favourites.lookupCancel()
		m.favourites.lookupCancel = nil
	}
	m.favourites.lookupBusy = false
	m.favourites.lookupName = ""
}

func (m *viewer) cancelFavouriteLookup() {
	m.cancelPendingFavouriteLookup()
	m.favourites.matches = nil
	m.favourites.matchName = ""
}

func (m *viewer) openSaveSearchFavourite() tea.Cmd {
	if m.planner.searchBusy {
		return nil
	}
	suggestion := m.planner.suggestions[m.planner.result]
	if suggestion.Type == "poi" || suggestion.Type == "category" {
		m.ui.notice = "Mapbox cannot save named venues; choose an address or town"
		return nil
	}
	typedQuery := strings.TrimSpace(m.ui.search.Value())
	m.ui.notice = ""
	m.ui.feedback = ""
	m.favourites.expected = nil
	m.favourites.preview = suggestion.Label
	m.favourites.previewAttribution = suggestion.Attribution
	m.favourites.searchField = 0
	cmd := m.pushDialog(dialogFavouriteSearch)
	m.favourites.queryInput.SetValue(typedQuery)
	m.favourites.queryInput.CursorEnd()
	m.ui.search.SetValue("")
	m.focusSearchFavouriteField(0)
	return cmd
}

func (m *viewer) startFavouriteLookup(entry favourite) tea.Cmd {
	m.cancelFavouriteLookup()
	if m.places.token == "" {
		access := m.preferences.productAccess(m.credential.token)
		switch access {
		case mapboxOffline:
			m.ui.notice = "Saved search unavailable while offline; go online in Mapbox settings"
		case mapboxNeedsConsent:
			m.ui.notice = "Saved search paused; review billing risks in Mapbox settings"
		default:
			m.ui.notice = "Saved search unavailable; connect in Mapbox settings"
		}
		return nil
	}
	m.favourites.lookupID++
	ctx, cancel := context.WithCancel(m.ctx)
	m.favourites.lookupCancel = cancel
	m.favourites.lookupBusy = true
	m.favourites.lookupName = entry.Name
	m.ui.notice = ""
	m.ui.feedback = ""
	m.dirty = true
	id, owner, client, query := m.favourites.lookupID, m.ui.inputID, m.places, entry.Query
	return tea.Batch(m.startSpinner(), func() tea.Msg {
		resolution, err := client.resolveSearchFavourite(ctx, query)
		return favouriteLookupResult{id: id, owner: owner, resolution: resolution, err: err}
	})
}

func (m *viewer) acceptFavouriteLookup(result favouriteLookupResult) tea.Cmd {
	current := result.id == m.favourites.lookupID &&
		result.owner == m.ui.inputID &&
		m.ui.dialog == dialogFavourites &&
		m.favourites.lookupBusy
	if !current {
		return nil
	}
	if m.favourites.lookupCancel != nil {
		m.favourites.lookupCancel()
		m.favourites.lookupCancel = nil
	}
	m.favourites.lookupBusy = false
	name := m.favourites.lookupName
	m.favourites.lookupName = ""
	m.dirty = true
	if result.err != nil {
		m.ui.notice = result.err.Error()
		return nil
	}
	m.ui.notice = ""
	if result.resolution.Clear != nil {
		return m.applyFavouriteLocation(*result.resolution.Clear)
	}
	m.favourites.matches = result.resolution.Matches
	m.favourites.matchName = name
	return m.pushDialog(dialogFavouriteMatches)
}
