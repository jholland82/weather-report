package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jeffreyholland/weather-report/internal/weather"
)

type tab int

const (
	tabCurrent tab = iota
	tabForecast
	tabHourly
	tabPrecip
	tabCount
)

func (t tab) String() string {
	switch t {
	case tabCurrent:
		return "Current"
	case tabForecast:
		return "7-Day"
	case tabHourly:
		return "Hourly"
	case tabPrecip:
		return "Precip"
	default:
		return ""
	}
}

type keyMap struct {
	Tab      key.Binding
	ShiftTab key.Binding
	Up       key.Binding
	Down     key.Binding
	Refresh  key.Binding
	Search   key.Binding
	Save     key.Binding
	Locations key.Binding
	Help     key.Binding
	About    key.Binding
	Quit     key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Tab, k.Up, k.Down, k.Search, k.Save, k.Locations, k.Refresh, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

var keys = keyMap{
	Tab:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next tab")),
	ShiftTab:  key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev tab")),
	Up:        key.NewBinding(key.WithKeys("up", "k", "ctrl+p"), key.WithHelp("↑/k/C-p", "scroll up")),
	Down:      key.NewBinding(key.WithKeys("down", "j", "ctrl+n"), key.WithHelp("↓/j/C-n", "scroll down")),
	Refresh:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
	Search:    key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
	Save:      key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "save location")),
	Locations: key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "saved locations")),
	Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	About:     key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "about")),
	Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
}

type weatherLoadedMsg struct {
	data weather.WeatherData
	err  error
}

type bellClearMsg struct{}
type autoRefreshMsg struct{}
type saveFlashClearMsg struct{}

type searchResultsMsg struct {
	results []weather.Location
	err     error
}

type weatherForLocationMsg struct {
	data weather.WeatherData
	err  error
}

type Model struct {
	data          weather.WeatherData
	loading       bool
	err           error
	activeTab     tab
	scroll        int
	width         int
	height        int
	help          help.Model
	keys          keyMap
	bell          bool
	showHelp      bool
	showAbout     bool
	searching     bool
	searchInput   textinput.Model
	searchResults []weather.Location
	searchCursor  int
	searchErr     error
	showLocations bool
	savedLocs     []weather.Location
	locCursor     int
	saveFlash     string
}

func NewModel() Model {
	ti := textinput.New()
	ti.Placeholder = "City name..."
	ti.CharLimit = 50
	ti.Width = 68

	return Model{
		loading:     true,
		help:        help.New(),
		keys:        keys,
		searchInput: ti,
	}
}

func (m Model) Init() tea.Cmd {
	return fetchWeather
}

func fetchWeather() tea.Msg {
	loc, err := weather.FetchLocation()
	if err != nil {
		return weatherLoadedMsg{err: err}
	}
	data, err := weather.FetchWeather(loc)
	if err != nil {
		return weatherLoadedMsg{err: err}
	}
	hist, err := weather.FetchHistoricalPrecip(loc)
	if err == nil {
		data.HistoricalPrecip = hist
	}
	return weatherLoadedMsg{data: data}
}

func searchLocations(query string) tea.Cmd {
	return func() tea.Msg {
		results, err := weather.SearchLocations(query)
		return searchResultsMsg{results: results, err: err}
	}
}

func fetchWeatherForLocation(loc weather.Location) tea.Cmd {
	return func() tea.Msg {
		data, err := weather.FetchWeather(loc)
		if err != nil {
			return weatherLoadedMsg{err: err}
		}
		data.Location = loc
		hist, err := weather.FetchHistoricalPrecip(loc)
		if err == nil {
			data.HistoricalPrecip = hist
		}
		return weatherLoadedMsg{data: data}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width

	case autoRefreshMsg:
		m.loading = true
		return m, fetchWeather

	case weatherLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.data = msg.data
		}
		return m, tea.Tick(15*time.Minute, func(time.Time) tea.Msg { return autoRefreshMsg{} })

	case bellClearMsg:
		m.bell = false

	case saveFlashClearMsg:
		m.saveFlash = ""

	case searchResultsMsg:
		if msg.err != nil {
			m.searchErr = msg.err
		} else if len(msg.results) == 0 {
			m.searchErr = fmt.Errorf("no results found")
		} else {
			m.searchResults = msg.results
			m.searchCursor = 0
			m.searchErr = nil
		}

	case tea.KeyMsg:
		if m.showHelp || m.showAbout {
			switch {
			case msg.String() == "esc":
				m.showHelp = false
				m.showAbout = false
			case key.Matches(msg, m.keys.Quit):
				return m, tea.Quit
			}
			return m, nil
		}

		if m.searching {
			return m.updateSearch(msg)
		}

		if m.showLocations {
			return m.updateLocations(msg)
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.showHelp = true
			return m, nil
		case key.Matches(msg, m.keys.About):
			m.showAbout = true
			return m, nil
		case key.Matches(msg, m.keys.Save):
			if weather.IsLocationSaved(m.data.Location) {
				m.saveFlash = m.data.Location.City + ", " + m.data.Location.Region + " is already saved"
			} else if err := weather.SaveLocation(m.data.Location); err != nil {
				m.saveFlash = "Error saving: " + err.Error()
			} else {
				m.saveFlash = "Saved " + m.data.Location.City + ", " + m.data.Location.Region
			}
			return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg { return saveFlashClearMsg{} })
		case key.Matches(msg, m.keys.Locations):
			locs, _ := weather.LoadSavedLocations()
			m.savedLocs = locs
			m.locCursor = 0
			m.showLocations = true
			return m, nil
		case key.Matches(msg, m.keys.Search):
			m.searching = true
			m.searchResults = nil
			m.searchErr = nil
			m.searchInput.SetValue("")
			m.searchInput.Focus()
			return m, m.searchInput.Cursor.BlinkCmd()
		case key.Matches(msg, m.keys.Tab):
			m.activeTab = (m.activeTab + 1) % tabCount
			m.scroll = 0
		case key.Matches(msg, m.keys.ShiftTab):
			m.activeTab = (m.activeTab - 1 + tabCount) % tabCount
			m.scroll = 0
		case key.Matches(msg, m.keys.Down):
			if max := m.maxScroll(); m.scroll < max {
				m.scroll++
			} else if m.scrollable() {
				m.bell = true
				return m, tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg { return bellClearMsg{} })
			}
		case key.Matches(msg, m.keys.Up):
			if m.scroll > 0 {
				m.scroll--
			} else if m.scrollable() {
				m.bell = true
				return m, tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg { return bellClearMsg{} })
			}
		case key.Matches(msg, m.keys.Refresh):
			m.loading = true
			m.err = nil
			return m, fetchWeather
		}
	}

	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searching = false
		m.searchResults = nil
		m.searchErr = nil
		return m, nil
	case "enter":
		if len(m.searchResults) > 0 {
			loc := m.searchResults[m.searchCursor]
			m.searching = false
			m.searchResults = nil
			m.loading = true
			return m, fetchWeatherForLocation(loc)
		}
		query := strings.TrimSpace(m.searchInput.Value())
		if query != "" {
			return m, searchLocations(query)
		}
		return m, nil
	case "up", "ctrl+p":
		if len(m.searchResults) > 0 && m.searchCursor > 0 {
			m.searchCursor--
		}
		return m, nil
	case "down", "ctrl+n":
		if len(m.searchResults) > 0 && m.searchCursor < len(m.searchResults)-1 {
			m.searchCursor++
		}
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	return m, cmd
}

func (m Model) updateLocations(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.showLocations = false
		return m, nil
	case "enter":
		if len(m.savedLocs) > 0 {
			loc := m.savedLocs[m.locCursor]
			m.showLocations = false
			m.loading = true
			return m, fetchWeatherForLocation(loc)
		}
		return m, nil
	case "up", "k", "ctrl+p":
		if m.locCursor > 0 {
			m.locCursor--
		}
		return m, nil
	case "down", "j", "ctrl+n":
		if m.locCursor < len(m.savedLocs)-1 {
			m.locCursor++
		}
		return m, nil
	case "d", "x":
		if len(m.savedLocs) > 0 {
			_ = weather.RemoveLocation(m.locCursor)
			m.savedLocs, _ = weather.LoadSavedLocations()
			if m.locCursor >= len(m.savedLocs) && m.locCursor > 0 {
				m.locCursor--
			}
		}
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) visibleRows() int {
	v := m.height - 12
	if v < 5 {
		v = 5
	}
	return v
}

func (m Model) maxScroll() int {
	var total int
	switch m.activeTab {
	case tabHourly:
		now := time.Now()
		for _, h := range m.data.Hourly {
			t, err := time.Parse("2006-01-02T15:04", h.Time)
			if err != nil || t.Before(now) {
				continue
			}
			total++
			if total >= 24 {
				break
			}
		}
	case tabPrecip:
		total = len(m.data.HistoricalPrecip)
	default:
		return 0
	}
	max := total - m.visibleRows()
	if max < 0 {
		return 0
	}
	return max
}

func (m Model) scrollable() bool {
	return m.activeTab == tabHourly || m.activeTab == tabPrecip
}

func (m Model) cardStyle() lipgloss.Style {
	if m.bell {
		return cardStyle.BorderForeground(lipgloss.Color("#FF6B6B"))
	}
	return cardStyle
}

// --- Styles ---

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 2)

	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 2).
			MarginRight(1)

	inactiveTabStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Padding(0, 2).
			MarginRight(1)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 2)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	valueStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA"))

	tempHighStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF6B6B"))

	tempLowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ECDC4"))

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4")).
			MarginBottom(1)

	subtleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))


	barLightStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#87CEEB"))

	barModerateStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4682B4"))

	barHeavyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#1B3A5C"))

	barLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Width(8).
			Align(lipgloss.Right)

	barValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA"))
)

func (m Model) View() string {
	if m.loading {
		return "\n  🌤️  Fetching weather data...\n"
	}
	if m.err != nil {
		return fmt.Sprintf("\n  ❌ Error: %v\n\n  Press 'r' to retry or 'q' to quit.\n", m.err)
	}

	width := m.width
	if width == 0 {
		width = 80
	}

	var b strings.Builder

	// Title bar
	loc := fmt.Sprintf("%s, %s", m.data.Location.City, m.data.Location.Region)
	titleBar := titleStyle.Render(fmt.Sprintf("🌤️  Weather Report — %s", loc))
	if m.saveFlash != "" {
		titleBar += "  " + lipgloss.NewStyle().Foreground(lipgloss.Color("#4ECDC4")).Bold(true).Render(m.saveFlash)
	}
	b.WriteString(titleBar)
	b.WriteString("\n\n")

	// Tabs
	var tabs []string
	for i := tab(0); i < tabCount; i++ {
		if i == m.activeTab {
			style := activeTabStyle
			if m.bell {
				style = style.Background(lipgloss.Color("#FF6B6B"))
			}
			tabs = append(tabs, style.Render(i.String()))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(i.String()))
		}
	}
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
	b.WriteString("\n\n")

	// Content
	contentWidth := width - 6
	if contentWidth < 40 {
		contentWidth = 40
	}

	switch m.activeTab {
	case tabCurrent:
		b.WriteString(m.renderCurrent(contentWidth))
	case tabForecast:
		b.WriteString(m.renderForecast(contentWidth))
	case tabHourly:
		b.WriteString(m.renderHourly(contentWidth))
	case tabPrecip:
		b.WriteString(m.renderPrecip(contentWidth))
	}

	// Help
	b.WriteString("\n")
	b.WriteString(subtleStyle.Render(m.help.View(m.keys)))
	b.WriteString("\n")

	if m.showHelp {
		return m.renderHelpModal()
	}
	if m.showAbout {
		return m.renderAboutModal()
	}
	if m.searching {
		return m.renderSearchModal()
	}
	if m.showLocations {
		return m.renderLocationsModal()
	}

	return b.String()
}

func (m Model) renderHelpModal() string {
	width := m.width
	if width == 0 {
		width = 80
	}
	height := m.height
	if height == 0 {
		height = 24
	}

	modalWidth := 54
	divider := subtleStyle.Render(strings.Repeat("─", modalWidth-6))

	body := strings.Join([]string{
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Render("Help"),
		divider,
		"",
		headerStyle.Render("Navigation"),
		"  tab / shift+tab     Switch between tabs",
		"",
		headerStyle.Render("Scrolling") + subtleStyle.Render("  (Hourly & Precip tabs)"),
		"  j / down / ctrl+n   Scroll down",
		"  k / up   / ctrl+p   Scroll up",
		"",
		headerStyle.Render("Actions"),
		"  /                   Search for a location",
		"  s                   Save current location",
		"  l                   View saved locations",
		"  r                   Refresh weather data",
		"  ?                   Toggle this help",
		"  a                   About this app",
		"  q / ctrl+c          Quit",
		"",
		divider,
		"",
		headerStyle.Render("Tabs"),
		"  " + valueStyle.Render("Current") + "   Today's conditions and details",
		"  " + valueStyle.Render("7-Day") + "     Week ahead forecast",
		"  " + valueStyle.Render("Hourly") + "    Next 24 hours breakdown",
		"  " + valueStyle.Render("Precip") + "    30-day precipitation history",
		"",
		subtleStyle.Render("  Press esc to close"),
	}, "\n")

	modal := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 2).
		Width(modalWidth).
		Render(body)

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
}

func (m Model) renderAboutModal() string {
	width := m.width
	if width == 0 {
		width = 80
	}
	height := m.height
	if height == 0 {
		height = 24
	}

	modalWidth := 54
	divider := subtleStyle.Render(strings.Repeat("─", modalWidth-6))

	body := strings.Join([]string{
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Render("About Weather Report"),
		divider,
		"",
		"  A terminal weather app built in Go.",
		"",
		headerStyle.Render("Features"),
		"  Current conditions, 7-day forecast,",
		"  hourly details, and 30-day precipitation",
		"  history with color-coded bar charts.",
		"",
		headerStyle.Render("Data Sources"),
		"  " + valueStyle.Render("Weather") + "      Open-Meteo API",
		"  " + valueStyle.Render("Historical") + "   Open-Meteo Archive API",
		"  " + valueStyle.Render("Location") + "     ip-api.com (auto-detect)",
		"",
		headerStyle.Render("Built With"),
		"  " + valueStyle.Render("bubbletea") + "    TUI framework",
		"  " + valueStyle.Render("lipgloss") + "     Terminal styling",
		"  " + valueStyle.Render("bubbles") + "      TUI components",
		"",
		divider,
		"",
		valueStyle.Render("  © 2026 Jeffrey Holland"),
		"",
		subtleStyle.Render("  Press esc to close"),
	}, "\n")

	modal := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 2).
		Width(modalWidth).
		Render(body)

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
}

func (m Model) renderSearchModal() string {
	width := m.width
	if width == 0 {
		width = 80
	}
	height := m.height
	if height == 0 {
		height = 24
	}

	modalWidth := 80
	divider := subtleStyle.Render(strings.Repeat("─", modalWidth-6))

	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Render("Search Location"),
		divider,
		"",
		"  " + m.searchInput.View(),
		"",
	}

	if m.searchErr != nil {
		lines = append(lines, "  "+lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render(m.searchErr.Error()), "")
	}

	if len(m.searchResults) > 0 {
		lines = append(lines, headerStyle.Render("Results")+" "+subtleStyle.Render("(↑/↓ to select, enter to confirm)"))
		for i, loc := range m.searchResults {
			label := fmt.Sprintf("%s, %s, %s", loc.City, loc.Region, loc.Country)
			if i == m.searchCursor {
				lines = append(lines, "  "+activeTabStyle.Render(" > "+label+" "))
			} else {
				lines = append(lines, "    "+subtleStyle.Render(label))
			}
		}
		lines = append(lines, "")
	} else if m.searchErr == nil {
		lines = append(lines, subtleStyle.Render("  Type a city name and press enter to search"), "")
	}

	lines = append(lines, subtleStyle.Render("  Press esc to cancel"))

	body := strings.Join(lines, "\n")

	modal := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 2).
		Width(modalWidth).
		Render(body)

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
}

func (m Model) renderLocationsModal() string {
	width := m.width
	if width == 0 {
		width = 80
	}
	height := m.height
	if height == 0 {
		height = 24
	}

	modalWidth := 80
	divider := subtleStyle.Render(strings.Repeat("─", modalWidth-6))

	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Render("Saved Locations"),
		divider,
		"",
	}

	if len(m.savedLocs) == 0 {
		lines = append(lines,
			subtleStyle.Render("  No saved locations yet."),
			"",
			subtleStyle.Render("  Press s from the main view to save the current location."),
			subtleStyle.Render("  Press / to search for a location first."),
		)
	} else {
		lines = append(lines, headerStyle.Render("Select a location")+" "+subtleStyle.Render("(↑/↓ select, enter load, d delete)"))
		for i, loc := range m.savedLocs {
			label := fmt.Sprintf("%s, %s, %s", loc.City, loc.Region, loc.Country)
			if i == m.locCursor {
				lines = append(lines, "  "+activeTabStyle.Render(" > "+label+" "))
			} else {
				lines = append(lines, "    "+subtleStyle.Render(label))
			}
		}
	}

	lines = append(lines, "", subtleStyle.Render("  Press esc to close"))

	body := strings.Join(lines, "\n")

	modal := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 2).
		Width(modalWidth).
		Render(body)

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
}

func (m Model) renderCurrent(width int) string {
	c := m.data.Current
	icon := weather.WeatherIcon(c.WeatherCode, c.IsDay)
	desc := weather.WeatherDescription(c.WeatherCode)
	windDir := weather.WindDirectionStr(c.WindDirection)

	temp := fmt.Sprintf("%s %s  %.0f°F", icon, desc, c.Temperature)
	feelsLike := fmt.Sprintf("Feels like %.0f°F", c.FeelsLike)

	var details []string
	details = append(details,
		row("💧 Humidity", fmt.Sprintf("%d%%", c.Humidity)),
		row("💨 Wind", fmt.Sprintf("%.0f mph %s", c.WindSpeed, windDir)),
		row("🌧️  Precip", fmt.Sprintf("%.2f in", c.Precipitation)),
		row("☁️  Clouds", fmt.Sprintf("%d%%", c.CloudCover)),
		row("📊 Pressure", fmt.Sprintf("%.0f hPa", c.Pressure)),
	)

	// Today's daily info if available
	if len(m.data.Daily) > 0 {
		d := m.data.Daily[0]
		details = append(details,
			"",
			row("🌡️  High / Low", fmt.Sprintf("%.0f°F / %.0f°F", d.TempMax, d.TempMin)),
			row("🌅 Sunrise", formatTime(d.Sunrise)),
			row("🌇 Sunset", formatTime(d.Sunset)),
			row("☔ Rain Chance", fmt.Sprintf("%d%%", d.PrecipProb)),
			row("🔆 UV Index", fmt.Sprintf("%.1f", d.UVIndexMax)),
		)
	}

	content := headerStyle.Render(temp) + "\n" +
		subtleStyle.Render(feelsLike) + "\n\n" +
		strings.Join(details, "\n")

	return m.cardStyle().Width(width).Render(content)
}

func (m Model) renderForecast(width int) string {
	var rows []string
	for _, d := range m.data.Daily {
		icon := weather.WeatherIcon(d.WeatherCode, true)
		desc := weather.WeatherDescription(d.WeatherCode)
		dayName := formatDayName(d.Date)

		line := fmt.Sprintf("%-10s %s %-20s  %s / %s  ☔ %d%%  💨 %.0f mph",
			dayName,
			icon,
			desc,
			tempHighStyle.Render(fmt.Sprintf("%.0f°F", d.TempMax)),
			tempLowStyle.Render(fmt.Sprintf("%.0f°F", d.TempMin)),
			d.PrecipProb,
			d.WindSpeedMax,
		)
		rows = append(rows, line)
	}

	content := headerStyle.Render("7-Day Forecast") + "\n" +
		strings.Join(rows, "\n")

	return m.cardStyle().Width(width).Render(content)
}

func (m Model) renderHourly(width int) string {
	// Show next 24 hours from current time
	now := time.Now()

	var rows []string
	count := 0
	for _, h := range m.data.Hourly {
		t, err := time.Parse("2006-01-02T15:04", h.Time)
		if err != nil {
			continue
		}
		if t.Before(now) {
			continue
		}
		if count >= 24 {
			break
		}

		icon := weather.WeatherIcon(h.WeatherCode, t.Hour() >= 6 && t.Hour() < 20)
		timeStr := t.Format("3:04 PM")

		line := fmt.Sprintf("%-10s %s %.0f°F  💧%d%%  🌧️ %.2f in  💨 %.0f mph %s",
			timeStr,
			icon,
			h.Temperature,
			h.Humidity,
			h.Precipitation,
			h.WindSpeed,
			weather.WindDirectionStr(h.WindDirection),
		)
		rows = append(rows, line)
		count++
	}

	visible := m.visibleRows()
	start := m.scroll
	end := start + visible
	if end > len(rows) {
		end = len(rows)
	}

	scrollInfo := ""
	if len(rows) > visible {
		scrollInfo = subtleStyle.Render(fmt.Sprintf(" (showing %d-%d of %d — scroll with ↑/↓)", start+1, end, len(rows)))
	}

	hStyle := headerStyle
	if m.bell {
		hStyle = hStyle.Foreground(lipgloss.Color("#FF6B6B"))
	}
	content := hStyle.Render("Hourly Forecast — Next 24h") + scrollInfo + "\n" +
		strings.Join(rows[start:end], "\n")

	return m.cardStyle().Width(width).Render(content)
}

func (m Model) renderPrecip(width int) string {
	var b strings.Builder

	legendWidth := 18
	barWidth := width - 22 - legendWidth
	if barWidth < 10 {
		barWidth = 10
	}

	if len(m.data.HistoricalPrecip) == 0 {
		b.WriteString(headerStyle.Render("Past 30 Days Precipitation (Daily)"))
		b.WriteString("\n")
		b.WriteString(subtleStyle.Render("  Historical data unavailable"))
	} else {
		var dayLabels []string
		var dayValues []float64
		var monthTotal float64
		for _, hp := range m.data.HistoricalPrecip {
			t, err := time.Parse("2006-01-02", hp.Date)
			if err != nil {
				dayLabels = append(dayLabels, hp.Date)
			} else {
				dayLabels = append(dayLabels, t.Format("1/2"))
			}
			dayValues = append(dayValues, hp.Precipitation)
			monthTotal += hp.Precipitation
		}

		visible := m.visibleRows()
		start := m.scroll
		end := start + visible
		if end > len(dayLabels) {
			end = len(dayLabels)
		}

		headerInfo := fmt.Sprintf("Past 30 Days Precipitation — %.2f in total", monthTotal)
		hStyle := headerStyle
		if m.bell {
			hStyle = hStyle.Foreground(lipgloss.Color("#FF6B6B"))
		}
		scrollInfo := ""
		if len(dayLabels) > visible {
			scrollInfo = subtleStyle.Render(fmt.Sprintf(" (%d-%d of %d)", start+1, end, len(dayLabels)))
		}
		b.WriteString(hStyle.Render(headerInfo) + scrollInfo + "\n")
		b.WriteString(renderBarChart(dayLabels[start:end], dayValues[start:end], barWidth, "in"))
	}

	chartContent := m.cardStyle().Render(strings.TrimRight(b.String(), "\n"))

	legendBorderColor := lipgloss.Color("#7D56F4")
	if m.bell {
		legendBorderColor = lipgloss.Color("#FF6B6B")
	}
	legend := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(legendBorderColor).
		Padding(1, 1).
		Render(
			subtleStyle.Render("Legend") + "\n\n" +
				barHeavyStyle.Render("██") + " Heavy\n" +
				barModerateStyle.Render("██") + " Moderate\n" +
				barLightStyle.Render("██") + " Light",
		)

	return lipgloss.JoinHorizontal(lipgloss.Top, chartContent, " ", legend)
}

func renderBarChart(labels []string, values []float64, barWidth int, unit string) string {
	if len(labels) == 0 {
		return ""
	}

	maxVal := 0.0
	for _, v := range values {
		if v > maxVal {
			maxVal = v
		}
	}
	if maxVal == 0 {
		maxVal = 0.1 // avoid division by zero; all bars will be empty
	}

	var b strings.Builder
	for i, v := range values {
		label := labels[i]
		filled := int(math.Round((v / maxVal) * float64(barWidth)))
		empty := barWidth - filled

		barStyle := barLightStyle
		if v > maxVal*0.66 {
			barStyle = barHeavyStyle
		} else if v > maxVal*0.33 {
			barStyle = barModerateStyle
		}

		bar := barStyle.Render(strings.Repeat("█", filled)) + subtleStyle.Render(strings.Repeat("░", empty))
		valStr := barValueStyle.Render(fmt.Sprintf(" %.2f %s", v, unit))

		b.WriteString(fmt.Sprintf("%s  %s%s\n",
			barLabelStyle.Render(label),
			bar,
			valStr,
		))
	}
	return b.String()
}

func row(label, value string) string {
	return fmt.Sprintf("%s  %s", labelStyle.Render(fmt.Sprintf("%-14s", label)), valueStyle.Render(value))
}

func formatTime(isoTime string) string {
	t, err := time.Parse("2006-01-02T15:04", isoTime)
	if err != nil {
		return isoTime
	}
	return t.Format("3:04 PM")
}

func formatDayName(dateStr string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	if t.Format("2006-01-02") == time.Now().Format("2006-01-02") {
		return "Today"
	}
	if t.Format("2006-01-02") == time.Now().AddDate(0, 0, 1).Format("2006-01-02") {
		return "Tomorrow"
	}
	return t.Format("Mon 1/2")
}
