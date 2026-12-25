package main

import (
    "fmt"
    "strings"
    "unicode"

    tea "charm.land/bubbletea/v2"
    "charm.land/lipgloss/v2"
    "github.com/charmbracelet/x/ansi"
)

// wideLayout is the smallest width that fits the two panels side by side.
const wideLayout = 70

// stackedLayout is the smallest height that fits the two panels stacked.
const stackedLayout = 8

const helpText = "Tab/↓ 下一個 · Shift+Tab/↑ 上一個 · Enter 連線 · q 離開"

// Colors come from the terminal's own palette, so the panel follows its theme.
var (
    accent        = lipgloss.Color("6")
    titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(accent)
    selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(accent).Reverse(true)
    nameStyle     = lipgloss.NewStyle().Foreground(accent)
    errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
    dimStyle      = lipgloss.NewStyle().Faint(true)
    panelStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("8")).Padding(0, 1)
)

type details struct {
    fields []field
    err    error
}

type resolvedMsg struct {
    alias string
    details
}

type model struct {
    hosts   []string
    cursor  int
    resolve func(alias string) ([]field, error)
    cache   map[string]*details // nil entry: still loading
    chosen  string
    width   int
    height  int
}

func newModel(hosts []string, resolve func(string) ([]field, error)) model {
    return model{hosts: hosts, resolve: resolve, cache: map[string]*details{}}
}

// reopened prepares a closed panel to be shown again, on the same host.
func (m model) reopened() model {
    m.chosen = ""
    for alias, info := range m.cache {
        if info == nil { // its result was lost when the panel closed
            delete(m.cache, alias)
        }
    }
    return m
}

func (m model) Init() tea.Cmd {
    return m.load()
}

// load resolves the selected host unless that is done or under way.
func (m model) load() tea.Cmd {
    alias := m.hosts[m.cursor]
    if _, ok := m.cache[alias]; ok {
        return nil
    }
    m.cache[alias] = nil
    return func() tea.Msg {
        fields, err := m.resolve(alias)
        return resolvedMsg{alias, details{fields, err}}
    }
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width, m.height = msg.Width, msg.Height
    case resolvedMsg:
        m.cache[msg.alias] = &msg.details
    case tea.KeyPressMsg:
        switch msg.String() {
        case "tab", "down":
            m.cursor = (m.cursor + 1) % len(m.hosts)
            return m, m.load()
        case "shift+tab", "up":
            m.cursor = (m.cursor + len(m.hosts) - 1) % len(m.hosts)
            return m, m.load()
        case "enter":
            m.chosen = m.hosts[m.cursor]
            return m, tea.Quit
        case "q", "esc", "ctrl+c":
            return m, tea.Quit
        }
    }
    return m, nil
}

func (m model) View() tea.View {
    view := tea.NewView(m.render())
    view.AltScreen = true
    return view
}

func (m model) render() string {
    if m.width == 0 || m.height == 0 {
        return ""
    }
    title := titleStyle.Render("pssh") + dimStyle.Render(fmt.Sprintf("  %d/%d", m.cursor+1, len(m.hosts)))
    body := m.height - 2 // title and help lines

    var panels string
    switch {
    case m.width >= wideLayout:
        listWidth := m.width * 2 / 5
        panels = lipgloss.JoinHorizontal(lipgloss.Top,
            m.listPanel(listWidth, body),
            m.detailPanel(m.width-listWidth, body))
    case body >= stackedLayout:
        listHeight := min(len(m.hosts)+2, body/2)
        panels = lipgloss.JoinVertical(lipgloss.Left,
            m.listPanel(m.width, listHeight),
            m.detailPanel(m.width, body-listHeight))
    default:
        panels = m.listPanel(m.width, body)
    }
    return strings.Join([]string{
        ansi.Truncate(title, m.width, "…"),
        panels,
        dimStyle.Render(ansi.Truncate(helpText, m.width, "…")),
    }, "\n")
}

func (m model) listPanel(width, height int) string {
    rows := max(height-2, 1)
    inner := max(width-4, 1)
    // Keep the selection near the middle, and the list filled at both ends.
    start := max(min(m.cursor-rows/2, len(m.hosts)-rows), 0)
    end := min(start+rows, len(m.hosts))

    var lines []string
    for i := start; i < end; i++ {
        name := ansi.Truncate(" "+printable(m.hosts[i]), inner, "…")
        if i == m.cursor {
            name = selectedStyle.Width(inner).Render(name)
        }
        lines = append(lines, name)
    }
    return panel(lines, width, height)
}

func (m model) detailPanel(width, height int) string {
    inner := max(width-4, 1)
    alias := m.hosts[m.cursor]
    lines := []string{titleStyle.Render(ansi.Truncate(printable(alias), inner, "…"))}

    switch info := m.cache[alias]; {
    case info == nil:
        lines = append(lines, dimStyle.Render("讀取中…"))
    case info.err != nil:
        text := errorStyle.Width(inner).Render("無法讀取設定：" + printable(info.err.Error()))
        lines = append(lines, strings.Split(text, "\n")...)
    default:
        for _, f := range info.fields {
            name := nameStyle.Width(15).Render(f.name)
            value := lipgloss.NewStyle().Width(max(inner-15, 1)).Render(printable(f.value))
            row := lipgloss.JoinHorizontal(lipgloss.Top, name, value)
            lines = append(lines, strings.Split(row, "\n")...)
        }
    }
    return panel(lines, width, height)
}

// panel draws lines in a border, cut to exactly width x height cells.
func panel(lines []string, width, height int) string {
    rows := max(height-2, 1)
    if len(lines) > rows {
        lines = lines[:rows]
    }
    return panelStyle.Width(width).Height(height).Render(strings.Join(lines, "\n"))
}

// printable drops control characters, which could disturb the terminal.
func printable(text string) string {
    return strings.Map(func(r rune) rune {
        if r == '\n' || r == '\t' {
            return ' '
        }
        if !unicode.IsPrint(r) {
            return -1
        }
        return r
    }, text)
}
