package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func prepareFavouriteSearch(t *testing.T, m *viewer) {
	t.Helper()
	m.openDialog(dialogSearch)
	m.ui.search.SetValue("Newport, Wales")
	m.planner.sessionStarted = time.Now()
	m.planner.suggestions = []placeSuggestion{
		{ID: "other-id", Label: "Other place", Type: "place"},
		{ID: "newport-wales", Label: "Newport, Wales, United Kingdom", Type: "place"},
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
}

func TestSaveSearchFavouriteDialogAndNoLookupOnSave(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {70, 18}, {30, 12}} {
		for _, ascii := range []bool{false, true} {
			t.Run(fmt.Sprintf("%dx%d/ascii=%v", size[0], size[1], ascii), func(t *testing.T) {
				t.Setenv("XDG_CONFIG_HOME", t.TempDir())
				m := journeyViewer(t)
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				m.settings.ASCII = ascii
				m.places.token = "test-token"
				var requests int
				m.places.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
					requests++
					return locationResponse(geocodedPlaceFixture), nil
				})
				prepareFavouriteSearch(t, m)
				camera := m.camera
				m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModAlt})
				if m.ui.dialog != dialogFavouriteSearch {
					t.Fatalf("Alt-S did not open Save search dialog: got %v, notice=%q", m.ui.dialog, m.ui.notice)
				}
				if m.favourites.queryInput.Value() != "Newport, Wales" {
					t.Fatalf("query not prefilled from typed input: %q", m.favourites.queryInput.Value())
				}
				if m.favourites.preview != "Newport, Wales, United Kingdom" {
					t.Fatalf("preview did not show selected match: %q", m.favourites.preview)
				}
				m.rebuild()
				plain := ansi.Strip(m.content)
				if !strings.Contains(plain, "Save search") {
					t.Fatalf("Save search title missing:\n%s", plain)
				}
				if lipgloss.Width(m.content) > size[0] || lipgloss.Height(m.content) > size[1] {
					t.Fatalf("Save search dialog overflowed %dx%d", size[0], size[1])
				}
				m.ui.search.SetValue("Weekend trip")
				m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				if requests != 0 {
					t.Fatalf("saving search favourite made %d network requests", requests)
				}
				if m.ui.dialog != dialogSearch || m.ui.search.Value() != "Newport, Wales" || m.planner.result != 1 {
					t.Fatalf("save lost search context: dialog=%v query=%q result=%d", m.ui.dialog, m.ui.search.Value(), m.planner.result)
				}
				if m.camera != camera || len(m.workspace.documents) != 0 {
					t.Fatal("saving navigated the map or changed the workspace")
				}
				store, _ := localFavouriteStore()
				raw, err := os.ReadFile(store.path)
				if err != nil {
					t.Fatal(err)
				}
				var file struct {
					Favourites []map[string]any `json:"favourites"`
				}
				if err := json.Unmarshal(raw, &file); err != nil || len(file.Favourites) != 1 {
					t.Fatalf("unexpected saved JSON: %s (%v)", string(raw), err)
				}
				entry := file.Favourites[0]
				if entry["name"] != "Weekend trip" || entry["query"] != "Newport, Wales" || entry["source"] != "search" {
					t.Fatalf("unexpected saved search entry: %v", entry)
				}
				for _, forbidden := range []string{"longitude", "latitude", "provider_id", "attribution"} {
					if _, exists := entry[forbidden]; exists {
						t.Fatalf("saved search stored forbidden field %q: %v", forbidden, entry)
					}
				}
			})
		}
	}
}

func TestSaveSearchFavouriteDefaultsNameToQueryAndAllowsQueryEdit(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := journeyViewer(t)
	m.places.token = "test-token"
	prepareFavouriteSearch(t, m)
	m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModAlt})
	// Switch to query field with Tab and edit query.
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.favourites.searchField != 1 {
		t.Fatal("Tab did not focus query field")
	}
	m.favourites.queryInput.SetValue("Hinton Blewett, Somerset")
	// Leave Name empty so it defaults to the edited query.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	store, _ := localFavouriteStore()
	entries, err := store.read()
	if err != nil || len(entries) != 1 {
		t.Fatalf("failed to save default-named search: %v (%v)", entries, err)
	}
	if entries[0].Name != "Hinton Blewett, Somerset" || entries[0].Query != "Hinton Blewett, Somerset" {
		t.Fatalf("blank name did not default to edited query: %+v", entries[0])
	}
}

func TestSaveSearchFavouriteRejectsNamedVenuesWithoutLookup(t *testing.T) {
	for _, kind := range []string{"poi", "category"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			m := journeyViewer(t)
			m.places.token = "test-token"
			var requests int
			m.places.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
				requests++
				return locationResponse(geocodedPlaceFixture), nil
			})
			m.openDialog(dialogSearch)
			m.ui.search.SetValue("coffee")
			m.planner.suggestions = []placeSuggestion{{ID: "poi-id", Label: "Coffee House", Type: kind}}
			m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModAlt})
			if m.ui.dialog != dialogSearch || requests != 0 || !strings.Contains(m.ui.notice, "named venues") {
				t.Fatalf("venue was not rejected before lookup: dialog=%v requests=%d notice=%q", m.ui.dialog, requests, m.ui.notice)
			}
		})
	}
}

func TestFavouritesListShowsOnlineMarkerAndOfflineSelectionLeavesStateAlone(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, _ := localFavouriteStore()
	saved := newSearchFavourite("Weekend trip", "Newport, Wales")
	coord := newFavourite("Home", placeLocation{Lon: -0.1, Lat: 51.5, Source: placeSourceCoordinates})
	for _, entry := range []favourite{saved, coord} {
		if err := store.change(nil, &entry); err != nil {
			t.Fatal(err)
		}
	}
	m := journeyViewer(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.preferences.Offline = true
	m.places.token = ""
	var requests int
	m.places.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
		requests++
		return locationResponse(geocodedPlaceFixture), nil
	})
	camera := m.camera
	m.runCommand("favourites")
	if requests != 0 {
		t.Fatalf("opening favourites made %d lookups", requests)
	}
	m.rebuild()
	plain := ansi.Strip(m.content)
	if !strings.Contains(plain, "Weekend trip") || !strings.Contains(plain, "online") {
		t.Fatalf("search favourite missing name or online marker:\n%s", plain)
	}
	if strings.Contains(m.journeyCredits(), "© Mapbox") {
		t.Fatal("offline search favourite should not display Mapbox credits before lookup")
	}
	// Selecting search favourite offline shows notice and leaves map unchanged.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if requests != 0 || m.camera != camera || m.ui.dialog != dialogFavourites || !strings.Contains(m.ui.notice, "offline") {
		t.Fatalf("offline search favourite selection behaved unexpectedly: requests=%d dialog=%v notice=%q", requests, m.ui.dialog, m.ui.notice)
	}
	// Selecting coordinate favourite offline still works without a lookup.
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if requests != 0 || m.ui.dialog != dialogNone || m.searchName != "Home" {
		t.Fatalf("coordinate favourite failed offline: requests=%d dialog=%v searchName=%q", requests, m.ui.dialog, m.searchName)
	}
}

func TestSelectSearchFavouriteClearMatchMovesMapAndDoesNotCache(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, _ := localFavouriteStore()
	saved := newSearchFavourite("Village", "Hinton Blewett")
	if err := store.change(nil, &saved); err != nil {
		t.Fatal(err)
	}
	m := journeyViewer(t)
	m.places.token = "test-token"
	var requests int
	m.places.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.Query().Get("q") != "Hinton Blewett" || r.URL.Query().Get("autocomplete") != "false" || r.URL.Query().Has("proximity") {
			t.Fatalf("unexpected lookup request: %s", r.URL.RawQuery)
		}
		return locationResponse(geocodedPlaceFixture), nil
	})
	for attempt := 1; attempt <= 2; attempt++ {
		m.runCommand("favourites")
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if !m.favourites.lookupBusy {
			t.Fatal("selecting search favourite did not enter lookup state")
		}
		deliverFavouriteSearchCommands(m, cmd)
		if requests != attempt {
			t.Fatalf("attempt %d: expected %d fresh lookup requests, got %d", attempt, attempt, requests)
		}
		if m.ui.dialog != dialogNone || m.searchPosition == nil || m.searchPosition.Y != 51.31 || m.searchPosition.X != -2.54 {
			t.Fatalf("clear match did not move map pin: dialog=%v pos=%v", m.ui.dialog, m.searchPosition)
		}
		if m.searchCredit != "© Mapbox" {
			t.Fatalf("resolved pin lost attribution: %q", m.searchCredit)
		}
	}
	entries, err := store.read()
	if err != nil || len(entries) != 1 || entries[0].Lon != 0 || entries[0].Lat != 0 || entries[0].ProviderID != "" {
		t.Fatalf("lookup mutated stored favourite: %+v (%v)", entries, err)
	}
}

func TestSelectSearchFavouriteMultipleMatchesDisambiguatesForJourneyStop(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, _ := localFavouriteStore()
	saved := newSearchFavourite("Weekend trip", "Newport")
	if err := store.change(nil, &saved); err != nil {
		t.Fatal(err)
	}
	m := journeyViewer(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.places.token = "test-token"
	m.places.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
		return locationResponse(geocodedMultiFixture), nil
	})
	m.openJourney()
	m.editJourneyLocation(0)
	m.Update(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	deliverFavouriteSearchCommands(m, cmd)
	if m.ui.dialog != dialogFavouriteMatches || len(m.favourites.matches) != 2 {
		t.Fatalf("multiple matches did not open disambiguation picker: dialog=%v matches=%d", m.ui.dialog, len(m.favourites.matches))
	}
	if !strings.Contains(m.journeyCredits(), "© Mapbox") {
		t.Fatal("disambiguation picker missing Mapbox attribution")
	}
	// Choose the second match (Newport, Isle of Wight).
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	j, err := m.workspace.journey(m.planner.ref)
	if err != nil || m.ui.dialog != dialogJourney || j.Stops[0].Location == nil {
		t.Fatalf("picking match did not fill journey stop: dialog=%v err=%v", m.ui.dialog, err)
	}
	if j.Stops[0].Location.Lat != 50.70 || j.Stops[0].Location.Lon != -1.29 {
		t.Fatalf("wrong match applied to journey stop: %+v", j.Stops[0].Location)
	}
	if len(m.favourites.matches) != 0 {
		t.Fatal("disambiguation matches were retained in memory after selection")
	}
}

func TestSelectSearchFavouriteFailureKeepsFavouriteAndLeavesStateAlone(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, _ := localFavouriteStore()
	saved := newSearchFavourite("Nowhere", "Nonexistent Place")
	if err := store.change(nil, &saved); err != nil {
		t.Fatal(err)
	}
	m := journeyViewer(t)
	m.places.token = "test-token"
	m.places.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
		return locationResponse(`{"features":[]}`), nil
	})
	camera := m.camera
	m.runCommand("favourites")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	deliverFavouriteSearchCommands(m, cmd)
	if m.ui.dialog != dialogFavourites || m.camera != camera || m.ui.notice == "" {
		t.Fatalf("failed lookup did not leave state alone: dialog=%v notice=%q", m.ui.dialog, m.ui.notice)
	}
	entries, err := store.read()
	if err != nil || len(entries) != 1 || entries[0].ID != saved.ID {
		t.Fatalf("failed lookup altered saved favourite: %+v (%v)", entries, err)
	}
}

func TestPendingFavouriteLookupCancelsOnCloseOrChoosingAnother(t *testing.T) {
	for _, action := range []string{"close", "choose-other"} {
		t.Run(action, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			store, _ := localFavouriteStore()
			first := newSearchFavourite("Alpha", "Newport, Wales")
			second := newFavourite("Beta", placeLocation{Lon: -0.1, Lat: 51.5, Source: placeSourceCoordinates})
			for _, entry := range []favourite{first, second} {
				if err := store.change(nil, &entry); err != nil {
					t.Fatal(err)
				}
			}
			m := journeyViewer(t)
			m.places.token = "test-token"
			var requestCtx context.Context
			m.places.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
				requestCtx = r.Context()
				return locationResponse(geocodedPlaceFixture), nil
			})
			camera := m.camera
			m.runCommand("favourites")
			_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if !m.favourites.lookupBusy {
				t.Fatal("expected lookup to be in flight")
			}
			// Extract the lookup command from the batch before cancelling.
			var lookupMsg tea.Msg
			if batch, ok := cmd().(tea.BatchMsg); ok {
				for _, child := range batch {
					if child != nil {
						if msg := child(); msg != nil {
							if _, isLookup := msg.(favouriteLookupResult); isLookup {
								lookupMsg = msg
							}
						}
					}
				}
			}
			if action == "close" {
				m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			} else {
				m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
				m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			if m.favourites.lookupBusy {
				t.Fatal("lookup remained busy after cancellation")
			}
			if requestCtx != nil && requestCtx.Err() == nil {
				t.Fatal("pending lookup context was not cancelled")
			}
			// Delivering stale response must be ignored.
			if lookupMsg != nil {
				m.Update(lookupMsg)
			}
			if action == "close" && m.camera != camera {
				t.Fatal("stale lookup moved the map after closing picker")
			}
			if action == "choose-other" && m.searchName != "Beta" {
				t.Fatalf("stale lookup overwrote chosen coordinate favourite: %q", m.searchName)
			}
		})
	}
}

func TestEditSearchFavouriteUpdatesNameAndQuery(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, _ := localFavouriteStore()
	saved := newSearchFavourite("Weekend trip", "Newport")
	if err := store.change(nil, &saved); err != nil {
		t.Fatal(err)
	}
	m := journeyViewer(t)
	m.runCommand("favourites")
	m.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	if m.ui.dialog != dialogFavouriteSearch || m.ui.search.Value() != "Weekend trip" || m.favourites.queryInput.Value() != "Newport" {
		t.Fatalf("Ctrl-R did not open Edit search favourite with existing values: dialog=%v name=%q query=%q",
			m.ui.dialog, m.ui.search.Value(), m.favourites.queryInput.Value())
	}
	m.ui.search.SetValue("Wales trip")
	m.favourites.queryInput.SetValue("Newport, Wales")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	entries, err := store.read()
	if err != nil || len(entries) != 1 || entries[0].ID != saved.ID {
		t.Fatalf("edit lost favourite identity: %+v (%v)", entries, err)
	}
	if entries[0].Name != "Wales trip" || entries[0].Query != "Newport, Wales" {
		t.Fatalf("edit did not persist updated name/query: %+v", entries[0])
	}
}

func TestFavouriteMatchesSurviveNestedDialogAndClearOnExit(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store, _ := localFavouriteStore()
	saved := newSearchFavourite("Weekend trip", "Newport")
	if err := store.change(nil, &saved); err != nil {
		t.Fatal(err)
	}
	m := journeyViewer(t)
	m.places.token = "test-token"
	m.places.client.Transport = fakeTransport(func(*http.Request) (*http.Response, error) {
		return locationResponse(geocodedMultiFixture), nil
	})
	m.runCommand("favourites")
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	deliverFavouriteSearchCommands(m, cmd)
	if m.ui.dialog != dialogFavouriteMatches || len(m.favourites.matches) != 2 {
		t.Fatalf("match picker did not open: dialog=%v matches=%d", m.ui.dialog, len(m.favourites.matches))
	}
	// Opening Credits (Alt-V) or Commands (Ctrl-K) and returning (Esc) preserves match results.
	for _, key := range []tea.KeyPressMsg{{Code: 'v', Mod: tea.ModAlt}, {Code: 'k', Mod: tea.ModCtrl}} {
		m.Update(key)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.ui.dialog != dialogFavouriteMatches || len(m.favourites.matches) != 2 {
			t.Fatalf("returning from nested dialog lost match results: dialog=%v matches=%d", m.ui.dialog, len(m.favourites.matches))
		}
	}
	// Exiting match picker clears matches so no cache is retained.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.ui.dialog != dialogFavourites || len(m.favourites.matches) != 0 {
		t.Fatalf("exiting match picker retained matches: dialog=%v matches=%d", m.ui.dialog, len(m.favourites.matches))
	}
}

func TestSaveSearchRetainsPreviewAttributionAndIsolatesClipboardByField(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := journeyViewer(t)
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 12})
	prepareFavouriteSearch(t, m)
	m.planner.suggestions[1].Attribution = "© Mapbox preview credit"
	m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModAlt})
	if m.ui.dialog != dialogFavouriteSearch {
		t.Fatalf("Save search did not open: %v", m.ui.dialog)
	}
	if !strings.Contains(m.journeyCredits(), "© Mapbox preview credit") {
		t.Fatalf("Save search preview lost Mapbox attribution: %q", m.journeyCredits())
	}
	// Capture owner while Name field is focused, then switch to Query with Tab.
	nameOwner := m.ui.inputID
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.favourites.searchField != 1 || m.ui.inputID == nameOwner {
		t.Fatal("switching fields did not rotate clipboard owner")
	}
	// Stale clipboard paste from Name field must not alter Query.
	m.Update(searchClipboardResult{
		owner:  nameOwner,
		dialog: dialogFavouriteSearch,
		msg:    tea.PasteMsg{Content: "Wrong query"},
	})
	if m.favourites.queryInput.Value() != "Newport, Wales" {
		t.Fatalf("stale clipboard paste modified query field: %q", m.favourites.queryInput.Value())
	}
	// At minimum terminal size with a validation notice, the focused Query field remains visible.
	m.favourites.queryInput.SetValue("EditMe")
	m.ui.notice = "a favourite with that name already exists"
	m.rebuild()
	plain := ansi.Strip(m.content)
	if !strings.Contains(plain, "EditMe") {
		t.Fatalf("focused query field was clipped by validation notice at 30x12:\n%s", plain)
	}
}
