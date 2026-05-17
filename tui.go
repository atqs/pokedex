package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type appState int

const (
	stateSearch  appState = iota
	stateLoading
	statePokemon
	stateError
)

var typeColors = map[string]string{
	"normal":   "#A8A878",
	"fire":     "#F08030",
	"water":    "#6890F0",
	"electric": "#F8D030",
	"grass":    "#78C850",
	"ice":      "#98D8D8",
	"fighting": "#C03028",
	"poison":   "#A040A0",
	"ground":   "#E0C068",
	"flying":   "#A890F0",
	"psychic":  "#F85888",
	"bug":      "#A8B820",
	"rock":     "#B8A038",
	"ghost":    "#705898",
	"dragon":   "#7038F8",
	"dark":     "#705848",
	"steel":    "#B8B8D0",
	"fairy":    "#EE99AC",
}

var statNames = map[string]string{
	"hp":              "HP",
	"attack":          "Attack",
	"defense":         "Defense",
	"special-attack":  "Sp. Atk",
	"special-defense": "Sp. Def",
	"speed":           "Speed",
}

var (
	logoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF4444")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#CC0000")).
			Padding(0, 3).
			MarginBottom(1)

	genusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true)

	pokeNameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF"))

	pokeIDStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Bold(true)

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFDD44"))

	flavorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC")).
			Italic(true).
			Width(56)

	statLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA")).
			Width(9)

	statValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EEEEEE")).
			Width(4).
			Align(lipgloss.Right)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4444")).
			Bold(true)

	searchLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#AAAAAA"))
)

type model struct {
	state   appState
	input   textinput.Model
	spinner spinner.Model
	pokemon *Pokemon
	species *PokemonSpecies
	query   string
	err     error
	width   int
	height  int
}

func newModel() model {
	ti := textinput.New()
	ti.Placeholder = "bulbasaur, pikachu, 25..."
	ti.Focus()
	ti.CharLimit = 50
	ti.Width = 32

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4444"))

	return model{
		state:   stateSearch,
		input:   ti,
		spinner: sp,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEsc:
			if m.state == statePokemon || m.state == stateError {
				m.state = stateSearch
				m.input.SetValue("")
				m.input.Focus()
				return m, textinput.Blink
			}
		case tea.KeyEnter:
			if m.state == stateSearch {
				q := strings.TrimSpace(m.input.Value())
				if q == "" {
					return m, nil
				}
				m.query = q
				m.state = stateLoading
				return m, tea.Batch(m.spinner.Tick, fetchPokemon(q))
			}
		case tea.KeyRunes:
			if string(msg.Runes) == "q" && m.state != stateSearch {
				return m, tea.Quit
			}
		}

	case fetchResultMsg:
		m.state = statePokemon
		m.pokemon = msg.pokemon
		m.species = msg.species
		return m, nil

	case fetchErrMsg:
		m.state = stateError
		m.err = msg.err
		return m, nil

	case spinner.TickMsg:
		if m.state == stateLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
	}

	if m.state == stateSearch {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() string {
	var content string
	switch m.state {
	case stateSearch:
		content = m.viewSearch()
	case stateLoading:
		content = m.viewLoading()
	case statePokemon:
		content = m.viewPokemon()
	case stateError:
		content = m.viewError()
	}

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}
	return "\n" + content
}

func (m model) viewSearch() string {
	logo := logoStyle.Render("  P O K É D E X  ")
	label := searchLabelStyle.Render("Enter a Pokémon name or number:")
	input := m.input.View()
	help := helpStyle.Render("[enter] search · [q] quit")
	return lipgloss.JoinVertical(lipgloss.Center, logo, label, input, "", help)
}

func (m model) viewLoading() string {
	logo := logoStyle.Render("  P O K É D E X  ")
	status := fmt.Sprintf("%s Fetching %s...", m.spinner.View(), m.query)
	return lipgloss.JoinVertical(lipgloss.Center, logo, "", status)
}

func (m model) viewError() string {
	logo := logoStyle.Render("  P O K É D E X  ")
	msg := errorStyle.Render(fmt.Sprintf("✗  Could not find \"%s\"", m.query))
	detail := genusStyle.Render(m.err.Error())
	help := helpStyle.Render("[esc] try again · [q] quit")
	return lipgloss.JoinVertical(lipgloss.Center, logo, "", msg, detail, "", help)
}

func (m model) viewPokemon() string {
	p := m.pokemon
	s := m.species

	logo := logoStyle.Render("  P O K É D E X  ")

	id := pokeIDStyle.Render(fmt.Sprintf("#%03d", p.ID))
	name := pokeNameStyle.Render("  " + strings.ToUpper(p.Name))
	header := id + name

	var lines []string
	lines = append(lines, logo, header)

	if s != nil {
		for _, g := range s.Genera {
			if g.Language.Name == "en" {
				lines = append(lines, genusStyle.Render("  "+g.Genus))
				break
			}
		}
	}

	var badges []string
	var primaryColor string
	for _, t := range p.Types {
		if t.Slot == 1 {
			primaryColor = typeColors[t.Type.Name]
		}
		badges = append(badges, typeBadge(t.Type.Name))
	}
	if primaryColor == "" {
		primaryColor = "#78C850"
	}
	lines = append(lines, "", strings.Join(badges, "  "))

	if s != nil {
		for _, ft := range s.FlavorTextEntries {
			if ft.Language.Name == "en" {
				text := cleanText(ft.FlavorText)
				lines = append(lines, "", flavorStyle.Render(`"`+text+`"`))
				break
			}
		}
	}

	lines = append(lines, "", sectionStyle.Render("─── BASE STATS ──────────────────"))
	for _, st := range p.Stats {
		label := statNames[st.Stat.Name]
		if label == "" {
			label = st.Stat.Name
		}
		lPart := statLabelStyle.Render(label)
		vPart := statValueStyle.Render(fmt.Sprintf("%d", st.BaseStat))
		bar := statBar(st.BaseStat, primaryColor)
		lines = append(lines, lPart+vPart+"  "+bar)
	}

	lines = append(lines, "", sectionStyle.Render("─── INFO ────────────────────────"))
	h := float64(p.Height) / 10.0
	w := float64(p.Weight) / 10.0
	infoLine := fmt.Sprintf("Height: %.1fm   Weight: %.1fkg", h, w)
	if p.BaseExperience > 0 {
		infoLine += fmt.Sprintf("   Base Exp: %d", p.BaseExperience)
	}
	lines = append(lines, infoStyle.Render(infoLine))

	var abilities []string
	for _, a := range p.Abilities {
		n := toTitle(a.Ability.Name)
		if a.IsHidden {
			n += " (hidden)"
		}
		abilities = append(abilities, n)
	}
	lines = append(lines, infoStyle.Render("Abilities: "+strings.Join(abilities, ", ")))
	lines = append(lines, "", helpStyle.Render("[esc] new search · [q] quit"))

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func typeBadge(t string) string {
	color, ok := typeColors[t]
	if !ok {
		color = "#888888"
	}
	return lipgloss.NewStyle().
		Background(lipgloss.Color(color)).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1).
		Render(strings.ToUpper(t))
}

func statBar(value int, color string) string {
	const maxBar, maxStat = 20, 255
	filled := value * maxBar / maxStat
	if filled > maxBar {
		filled = maxBar
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(color)).
		Render(strings.Repeat("▓", filled) + strings.Repeat("░", maxBar-filled))
}

func cleanText(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\f", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

func toTitle(s string) string {
	words := strings.Fields(strings.ReplaceAll(s, "-", " "))
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}
