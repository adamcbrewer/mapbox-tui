package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type favouritesUI struct {
	entries       []favourite
	pending       favourite
	expected      *favourite
	deleteButtons [2]image.Rectangle

	queryInput         textinput.Model
	searchField        int // 0 = Name, 1 = Query
	preview            string
	previewAttribution string

	lookupID     uint64
	lookupCancel context.CancelFunc
	lookupBusy   bool
	lookupName   string
	matches      []placeLocation
	matchName    string
}

func (m *viewer) favouritesDialogOpen() bool {
	switch m.ui.dialog {
	case dialogFavourites, dialogFavouriteName, dialogFavouriteSearch, dialogFavouriteMatches, dialogFavouriteDelete:
		return true
	}
	return false
}

func (m *viewer) textDialogOpen() bool {
	return m.ui.dialog == dialogSavedWorkspace || m.ui.dialog == dialogCommands || m.placeSearchOpen() ||
		m.ui.dialog == dialogFavourites || m.ui.dialog == dialogFavouriteName || m.ui.dialog == dialogFavouriteSearch
}

func (m *viewer) loadFavourites() {
	m.favourites.entries = nil
	store, err := localFavouriteStore()
	if err == nil {
		m.favourites.entries, err = store.read()
	}
	if err != nil {
		m.ui.notice = err.Error()
	}
}

func (m *viewer) matchingFavourites() []favourite {
	query := favouriteNameKey(m.ui.search.Value())
	var matches []favourite
	for _, entry := range m.favourites.entries {
		if strings.Contains(favouriteNameKey(entry.Name), query) {
			matches = append(matches, entry)
		}
	}
	return matches
}

func (m *viewer) favouriteCandidate() (placeLocation, error) {
	if m.placeSearchOpen() {
		location, matched, err := coordinateLocation(m.ui.search.Value())
		if err != nil {
			return placeLocation{}, err
		}
		if !matched {
			return placeLocation{}, fmt.Errorf("choose a search result or enter coordinates to save a favourite")
		}
		if m.ui.dialog == dialogJourneyLocation && !m.planner.addingWaypoint {
			location = m.workspace.journeyCoordinateEdit(m.planner.ref, m.planner.stopID, location)
		}
		return location, nil
	}
	if m.inspected == nil {
		return placeLocation{}, fmt.Errorf("select a location on the map first")
	}
	if m.inspected == m.searchPosition && m.searchLocation != nil {
		return *m.searchLocation, nil
	}
	return placeLocation{Lon: m.inspected.X, Lat: m.inspected.Y, Source: placeSourceMapPoint}, nil
}

func (m *viewer) saveFavouritePrompt() tea.Cmd {
	if m.placeSearchOpen() && len(m.planner.suggestions) > 0 {
		return m.openSaveSearchFavourite()
	}
	m.ui.feedback = ""
	location, err := m.favouriteCandidate()
	if err == nil && !location.userEntered() {
		err = fmt.Errorf("save the place from the search results")
	}
	if err == nil {
		err = validateFavourite(newFavourite("Favourite", location))
	}
	if err != nil {
		m.ui.notice = err.Error()
		return nil
	}
	m.favourites.pending = newFavourite("", location)
	m.favourites.expected = nil
	cmd := m.pushDialog(dialogFavouriteName)
	if _, coordinate, _ := coordinateLocation(location.Name); !coordinate {
		m.ui.search.SetValue(location.Name)
	}
	return cmd
}

func (m *viewer) focusSearchFavouriteField(field int) tea.Cmd {
	if m.favourites.searchField != field {
		m.ui.inputID = rand.Text()
	}
	m.favourites.searchField = field
	if field == 1 {
		m.ui.search.Blur()
		return m.favourites.queryInput.Focus()
	}
	m.favourites.queryInput.Blur()
	return m.ui.search.Focus()
}

func (m *viewer) applyFavouriteLocation(location placeLocation) tea.Cmd {
	m.favourites.matches = nil
	m.favourites.matchName = ""
	if m.ui.dialog == dialogFavouriteMatches {
		m.backDialog()
	}
	if m.ui.dialog == dialogFavourites {
		m.backDialog()
	}
	for m.ui.dialog == dialogCommands && len(m.ui.parents) > 0 {
		m.backDialog()
	}
	if !m.placeSearchOpen() {
		m.openDialog(dialogSearch)
	}
	return m.applyPlaceLocation(location)
}

func (m *viewer) updateFavouritesDialog(msg tea.Msg) tea.Cmd {
	switch m.ui.dialog {
	case dialogFavouriteDelete:
		return m.updateFavouriteDelete(msg)
	case dialogFavouriteSearch:
		return m.updateFavouriteSearchDialog(msg)
	case dialogFavouriteMatches:
		return m.updateFavouriteMatchesDialog(msg)
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		pressed := key.String()
		if pressed == "esc" {
			m.cancelFavouriteLookup()
			return m.backDialog()
		}
		if m.ui.dialog == dialogFavouriteName {
			if pressed == "enter" {
				return m.commitFavourite()
			}
		} else {
			matches := m.matchingFavourites()
			m.ui.selected = min(m.ui.selected, max(0, len(matches)-1))
			switch pressed {
			case "up", "down":
				direction := 1
				if pressed == "up" {
					direction = -1
				}
				m.ui.selected = menuStep(m.ui.selected, direction, len(matches))
				m.ui.menuNavigated = true
				return nil
			case "enter", "ctrl+r", "delete", "backspace":
				editingFilter := m.ui.search.Value() != "" && !m.ui.menuNavigated
				if pressed == "backspace" && (editingFilter || len(matches) == 0) {
					break
				}
				if len(matches) == 0 {
					return nil
				}
				selected := matches[m.ui.selected]
				m.cancelFavouriteLookup()
				if pressed == "enter" {
					if selected.needsLookup() {
						return m.startFavouriteLookup(selected)
					}
					return m.applyFavouriteLocation(selected.location())
				}
				m.favourites.pending = selected
				m.favourites.expected = &selected
				if pressed == "delete" || pressed == "backspace" {
					return m.pushDialog(dialogFavouriteDelete)
				}
				if selected.needsLookup() {
					m.favourites.preview = ""
					m.favourites.previewAttribution = ""
					cmd := m.pushDialog(dialogFavouriteSearch)
					m.ui.search.SetValue(selected.Name)
					m.ui.search.CursorEnd()
					m.favourites.queryInput.SetValue(selected.Query)
					m.favourites.queryInput.CursorEnd()
					m.focusSearchFavouriteField(0)
					return cmd
				}
				cmd := m.pushDialog(dialogFavouriteName)
				m.ui.search.SetValue(selected.Name)
				return cmd
			}
		}
	}
	before := m.ui.search.Value()
	var cmd tea.Cmd
	m.ui.search, cmd = m.ui.search.Update(msg)
	cmd = m.clipboardCommand(msg, cmd)
	if before != m.ui.search.Value() {
		if m.ui.dialog == dialogFavourites && m.favourites.lookupBusy {
			m.cancelPendingFavouriteLookup()
		}
		m.ui.selected = 0
		m.ui.menuNavigated = false
		m.ui.feedback = ""
	}
	return cmd
}

func (m *viewer) updateFavouriteSearchDialog(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return m.backDialog()
		case "tab", "shift+tab", "up", "down":
			return m.focusSearchFavouriteField(1 - m.favourites.searchField)
		case "enter":
			return m.commitFavourite()
		}
	}
	var cmd tea.Cmd
	if m.favourites.searchField == 1 {
		m.favourites.queryInput, cmd = m.favourites.queryInput.Update(msg)
	} else {
		m.ui.search, cmd = m.ui.search.Update(msg)
	}
	return m.clipboardCommand(msg, cmd)
}

func (m *viewer) updateFavouriteMatchesDialog(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.favourites.matches = nil
			m.favourites.matchName = ""
			return m.backDialog()
		case "up", "down":
			direction := 1
			if key.String() == "up" {
				direction = -1
			}
			m.ui.selected = menuStep(m.ui.selected, direction, len(m.favourites.matches))
			return nil
		case "enter":
			if len(m.favourites.matches) == 0 {
				return nil
			}
			selected := m.favourites.matches[min(m.ui.selected, len(m.favourites.matches)-1)]
			return m.applyFavouriteLocation(selected)
		}
	}
	return nil
}

func (m *viewer) commitFavourite() tea.Cmd {
	deleting := m.ui.dialog == dialogFavouriteDelete
	store, err := localFavouriteStore()
	if err == nil {
		var replacement *favourite
		switch m.ui.dialog {
		case dialogFavouriteName:
			m.favourites.pending.Name = strings.TrimSpace(m.ui.search.Value())
			replacement = &m.favourites.pending
		case dialogFavouriteSearch:
			query := strings.TrimSpace(m.favourites.queryInput.Value())
			name := strings.TrimSpace(m.ui.search.Value())
			if name == "" {
				name = query
			}
			var entry favourite
			if m.favourites.expected != nil {
				entry = *m.favourites.expected
				entry.Name = name
				entry.Query = query
			} else {
				entry = newSearchFavourite(name, query)
			}
			replacement = &entry
		}
		err = store.change(m.favourites.expected, replacement)
	}
	if err != nil {
		m.ui.notice = err.Error()
		return nil
	}
	cmd := m.backDialog()
	m.ui.notice, m.ui.feedback = "", ""
	if m.ui.dialog == dialogFavourites {
		m.loadFavourites()
	}
	if m.ui.notice == "" {
		m.ui.feedback = "Favourite saved"
		if deleting {
			m.ui.feedback = "Favourite deleted"
		}
	}
	return cmd
}

func (m *viewer) favouritesContent(width, height int) (string, string, string) {
	m.ui.search.SetWidth(max(1, width-2))
	switch m.ui.dialog {
	case dialogFavouriteDelete:
		return m.favouriteDeleteContent(width, height)
	case dialogFavouriteSearch:
		return m.favouriteSearchContent(width, height)
	case dialogFavouriteMatches:
		return m.favouriteMatchesContent(width, height)
	case dialogFavouriteName:
		title := "Save favourite"
		if m.favourites.expected != nil {
			title = "Rename favourite"
		}
		return title, m.ui.search.View(), "enter save / esc cancel"
	}
	rows := []string{m.ui.search.View()}
	if m.favourites.lookupBusy && height > 1 {
		status := m.busyLabel("Looking up " + m.favourites.lookupName)
		rows = append(rows, m.styles.dialogAccent.Render(pad(ansi.Truncate(status, width, "…"), width)))
	}
	matches := m.matchingFavourites()
	if len(matches) == 0 && height > len(rows) {
		rows = append(rows, m.styles.dialogMuted.Render("No favourites found"))
	}
	count := max(1, height-len(rows))
	m.ui.selected = min(m.ui.selected, max(0, len(matches)-1))
	start := max(0, m.ui.selected-count+1)
	for i := start; i < min(len(matches), start+count); i++ {
		style := m.styles.dialogText
		if i == m.ui.selected {
			style = m.styles.selected
		}
		rows = append(rows, style.Render(pad(formatFavouriteRow(matches[i], width), width)))
	}
	hints := "enter use / ctrl+r rename / del/backspace delete / esc"
	if m.favourites.lookupBusy && height == 1 {
		hints = m.busyLabel("Looking up "+m.favourites.lookupName) + "\n" + hints
	}
	return "Favourites", strings.Join(rows, "\n"), hints
}

func formatFavouriteRow(entry favourite, width int) string {
	if !entry.needsLookup() {
		return ansi.Truncate(entry.Name, width, "…")
	}
	const badge = "online"
	badgeWidth := ansi.StringWidth(badge)
	if width <= badgeWidth+3 {
		return ansi.Truncate(entry.Name, width, "…")
	}
	nameRoom := width - badgeWidth - 2
	name := ansi.Truncate(entry.Name, nameRoom, "…")
	gap := max(2, width-ansi.StringWidth(name)-badgeWidth)
	return name + strings.Repeat(" ", gap) + badge
}

func (m *viewer) favouriteSearchContent(width, height int) (string, string, string) {
	title := "Save search"
	if m.favourites.expected != nil {
		title = "Edit search favourite"
	}
	m.ui.search.SetWidth(max(1, width-2))
	m.favourites.queryInput.SetWidth(max(1, width-2))
	var rows []string
	if m.favourites.preview != "" && height >= 5 {
		preview := "Preview: " + m.favourites.preview
		rows = append(rows, m.styles.dialogMuted.Render(pad(ansi.Truncate(preview, width, "…"), width)))
	}
	nameLabel := "Name (optional, uses query)"
	queryLabel := "Search query"
	nameStyle, queryStyle := m.styles.dialogMuted, m.styles.dialogMuted
	if m.favourites.searchField == 0 {
		nameStyle = m.styles.dialogAccent
	} else {
		queryStyle = m.styles.dialogAccent
	}
	if height >= 4 {
		rows = append(rows,
			nameStyle.Render(pad(ansi.Truncate(nameLabel, width, "…"), width)),
			m.ui.search.View(),
			queryStyle.Render(pad(ansi.Truncate(queryLabel, width, "…"), width)),
			m.favourites.queryInput.View(),
		)
	} else if height <= 1 {
		if m.favourites.searchField == 1 {
			rows = append(rows, m.favourites.queryInput.View())
		} else {
			rows = append(rows, m.ui.search.View())
		}
	} else {
		rows = append(rows, m.ui.search.View(), m.favourites.queryInput.View())
	}
	return title, strings.Join(rows, "\n"), "tab switch field / enter save / esc cancel"
}

func (m *viewer) favouriteMatchesContent(width, height int) (string, string, string) {
	title := "Choose match"
	if m.favourites.matchName != "" {
		title = m.favourites.matchName
	}
	labels := make([]string, len(m.favourites.matches))
	for i, match := range m.favourites.matches {
		labels[i] = match.Name
	}
	m.ui.selected = min(m.ui.selected, max(0, len(labels)-1))
	body := m.styles.choiceList("Multiple places matched this saved search", labels, m.ui.selected, width, height)
	return title, body, "↑/↓ choose / enter use / esc back"
}

func (m *viewer) updateFavouriteDelete(msg tea.Msg) tea.Cmd {
	if click, ok := msg.(tea.MouseClickMsg); ok && click.Button == tea.MouseLeft {
		for i, bounds := range m.favourites.deleteButtons {
			if image.Pt(click.X, click.Y).In(bounds) {
				if i == 0 {
					return m.backDialog()
				}
				m.ui.selected = i
				return m.commitFavourite()
			}
		}
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return m.backDialog()
		case "tab", "shift+tab", "left", "right":
			m.ui.selected = 1 - m.ui.selected
		case "enter", "space":
			if m.ui.selected == 0 {
				return m.backDialog()
			}
			return m.commitFavourite()
		}
	}
	return nil
}

func (m *viewer) favouriteDeleteContent(width, height int) (string, string, string) {
	message := ansi.Wrap("Remove "+m.favourites.pending.Name+"?", width, "")
	lines := strings.Split(message, "\n")
	limit := max(1, height-2)
	if len(lines) > limit {
		lines = lines[:limit]
		lines[limit-1] = ansi.Truncate(lines[limit-1]+"…", width, "…")
	}
	lines = append(lines, "")
	buttons := m.confirmationButtons(
		[]string{"Cancel", "Delete"}, m.favourites.deleteButtons[:], width, len(lines), m.ui.selected, 1,
	)
	lines = append(lines, buttons)
	return "Delete favourite?", strings.Join(lines, "\n"), confirmationHints(width)
}
