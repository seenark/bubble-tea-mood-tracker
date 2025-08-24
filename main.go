package main

import (
	"fmt"
	"log"
	"os"
	"time"

	match "github.com/alexpantyukhin/go-pattern-match"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type mood int

const (
	happy mood = iota
	sad
	excited
	calm
)

func (m mood) String() string {
	_, result := match.Match(m).
		When(happy, "Happy").
		When(sad, "Sad").
		When(excited, "Excited").
		When(calm, "Calm").
		When(match.ANY, "Unknown").
		Result()

	return result.(string)
}

func (m mood) Emoji() string {
	_, result := match.Match(m).
		When(happy, "😊").
		When(sad, "😢").
		When(excited, "🤩").
		When(calm, "😌").
		When(match.ANY, "❓").
		Result()

	return result.(string)
}

func (m mood) Color() lipgloss.Color {
	_, result := match.Match(m).
		When(happy, lipgloss.Color("220")).
		When(sad, lipgloss.Color("67")).
		When(excited, lipgloss.Color("198")).
		When(calm, lipgloss.Color("115")).
		When(match.ANY, lipgloss.Color("244")).
		Result()

	return result.(lipgloss.Color)
}

type model struct {
	currentMood  mood
	moodCount    map[mood]int
	totalEntries int
	message      string
	showStatus   bool
	quitting     bool
	lastMoodTime time.Time
}

func initialModel() model {
	return model{
		currentMood:  happy,
		moodCount:    make(map[mood]int),
		totalEntries: 0,
		message:      "Select your current mood using number keys 1-4",
		showStatus:   false,
		quitting:     false,
		lastMoodTime: time.Time{},
	}
}

type changeMoodMsg struct {
	newMood mood
}

func sendMoodChange(newMood mood) tea.Cmd {
	return func() tea.Msg {
		return changeMoodMsg{newMood: newMood}
	}
}

type resetCountsMsg struct{}

func sendResetCounts() tea.Cmd {
	return func() tea.Msg {
		return resetCountsMsg{}
	}
}

type toggleStatsMsg struct{}

func sendToggleStatus() tea.Cmd {
	return func() tea.Msg {
		return toggleStatsMsg{}
	}
}

type autoMoodMsg struct {
	suggestMood mood
}

func autoSuggestMood() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		hour := t.Hour()

		_, result := match.Match(hour).
			When(func(h int) bool { return h >= 6 && h < 12 }, excited).
			When(func(h int) bool { return h >= 12 && h < 17 }, calm).
			When(func(h int) bool { return h >= 17 && h < 22 }, happy).
			When(match.ANY, happy).
			Result()

		suggestedMood := result.(mood)

		return autoMoodMsg{suggestMood: suggestedMood}
	})
}

func (m model) Init() tea.Cmd {
	return autoSuggestMood()
}

type updateResult struct {
	model tea.Model
	cmd   tea.Cmd
}

func (u updateResult) toTuple() (tea.Model, tea.Cmd) {
	return u.model, u.cmd
}

func (m model) keysHandler(key string) updateResult {
	_, result := match.Match(key).
		When("q", updateResult{
			model: m,
			cmd:   tea.Quit,
		}).
		When("ctrl+c", updateResult{
			model: m,
			cmd:   tea.Quit,
		}).
		When("1", updateResult{
			model: m,
			cmd:   sendMoodChange(happy),
		}).
		When("2", updateResult{
			model: m,
			cmd:   sendMoodChange(sad),
		}).
		When("3", updateResult{
			model: m,
			cmd:   sendMoodChange(excited),
		}).
		When("4", updateResult{
			model: m,
			cmd:   sendMoodChange(calm),
		}).
		When("r", updateResult{
			model: m,
			cmd:   sendResetCounts(),
		}).
		When("R", updateResult{
			model: m,
			cmd:   sendResetCounts(),
		}).
		When("s", updateResult{
			model: m,
			cmd:   sendToggleStatus(),
		}).
		When("S", updateResult{
			model: m,
			cmd:   sendToggleStatus(),
		}).
		When("h", func() updateResult {
			if m.showStatus {
				m.message = "Status View - Press 's' to return to main view"
			} else {
				m.message = "1-4: Set mood • s: Status • r: Reset • q: Quit"
			}
			return updateResult{
				model: m,
				cmd:   nil,
			}
		}).
		When(match.ANY, updateResult{model: m, cmd: nil}).
		Result()

	return result.(updateResult)
}

func (m model) handleChangeMoodMsg(msg changeMoodMsg) updateResult {
	if msg.newMood < happy || msg.newMood > calm {
		m.message = "Invalid mood received!"
		return updateResult{
			model: m,
			cmd:   nil,
		}
	}

	oldMood := m.currentMood
	m.currentMood = msg.newMood
	m.moodCount[msg.newMood] += 1
	m.totalEntries += 1
	m.lastMoodTime = time.Now()

	if oldMood == msg.newMood {
		m.message = fmt.Sprintf("Still feeling %s %s", msg.newMood.String(), msg.newMood.Emoji())
	} else {
		m.message = fmt.Sprintf("Mood changed from %s to %s %s", oldMood.String(), msg.newMood.String(), msg.newMood.Emoji())
	}

	return updateResult{model: m, cmd: autoSuggestMood()}
}

func (m model) handleResetCountMsg(_ resetCountsMsg) updateResult {
	m.moodCount = make(map[mood]int)
	m.totalEntries = 0
	m.lastMoodTime = time.Time{}
	m.message = "All mood data has been reset!"

	return updateResult{
		model: m,
		cmd:   autoSuggestMood(),
	}
}

func (m model) handleToggleStats(_ toggleStatsMsg) updateResult {
	m.showStatus = !m.showStatus
	if m.showStatus {
		if m.totalEntries == 0 {
			m.message = "No mood data yet. Record some moods first"
		} else {
			m.message = "Viewing your mood statistics"
		}
	} else {
		m.message = "Back to mood tracking"
	}

	return updateResult{model: m, cmd: nil}
}

func (m model) handleAutoMoodMsg(msg autoMoodMsg) updateResult {
	if time.Since(m.lastMoodTime) > 5*time.Minute || m.lastMoodTime.IsZero() {
		m.message = fmt.Sprintf("💡 Maybe you're felling %s %s? Press %d to confirm", msg.suggestMood.String(), msg.suggestMood.Emoji(), int(msg.suggestMood)+1)
	}

	return updateResult{model: m, cmd: autoSuggestMood()}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.keysHandler(msg.String()).toTuple()

	case changeMoodMsg:
		return m.handleChangeMoodMsg(msg).toTuple()

	case resetCountsMsg:
		return m.handleResetCountMsg(msg).toTuple()

	case toggleStatsMsg:
		return m.handleToggleStats(msg).toTuple()

	case autoMoodMsg:
		return m.handleAutoMoodMsg(msg).toTuple()

	default:
		return m, nil
	}
}

func (m model) View() string {
	if m.quitting {
		return quitStyle.Render("Thanks for tracking your moods! Take care! 💝")
	}

	if m.showStatus {
		return m.renderStatsView()
	}

	return m.renderMainView()
}

func newLine() string {
	return "\n\n"
}

func (m model) renderMoodButtons() string {
	moods := []mood{happy, sad, excited, calm}

	var buttons []string

	for i, mood := range moods {
		buttonText := fmt.Sprintf("%d. %s %s", i+1, mood.Emoji(), mood.String())

		var buttonStyle lipgloss.Style
		if mood == m.currentMood {
			buttonStyle = selectedButtonStyle.
				Foreground(mood.Color()).
				BorderForeground(mood.Color())
		} else {
			buttonStyle = buttonStyle.
				Foreground(mood.Color())
		}

		buttons = append(buttons, buttonStyle.Render(buttonText))
	}

	row1 := lipgloss.JoinHorizontal(lipgloss.Top, buttons[0], " ", buttons[1])
	row2 := lipgloss.JoinHorizontal(lipgloss.Top, buttons[2], " ", buttons[3])

	return lipgloss.JoinVertical(lipgloss.Left, row1, "", row2)
}

func (m model) renderQuickStats() string {
	var s string

	s += quickStatsStyle.Render("📊 Quick Stats")
	s += newLine()

	totalText := fmt.Sprintf("Total entries: %d", m.totalEntries)
	s += quickStatsContentStyle.Render(totalText)

	if !m.lastMoodTime.IsZero() {
		timeText := fmt.Sprintf("Last updated: %s", m.lastMoodTime.Format("15:04"))
		s += "\n" + quickStatsContentStyle.Render(timeText)
	}

	return s
}

func (m model) renderMainView() string {
	s := ""

	// header
	s += headerStyle.Render("🎭 Mood Tracker")
	s += newLine()

	currentMoodText := fmt.Sprintf("Current Mood: %s %s", m.currentMood.Emoji(), m.currentMood.String())

	// change style according to mood
	moodStyle := currentMoodStyle.
		Foreground(m.currentMood.Color()).
		BorderForeground(m.currentMood.Color())

	s += moodStyle.Render(currentMoodText)
	s += newLine()

	s += m.renderMoodButtons()
	s += newLine()

	if m.totalEntries > 0 {
		s += m.renderQuickStats()
		s += newLine()
	}

	s += messageStyle.Render(m.message)
	s += newLine()

	instructions := "1: Happy • 2: Sad • 3: Exicted • 4: Calm • s: Stats • r: Reset • q: Quit"
	s += instructionStyle.Render(instructions)

	return s
}

func (m model) renderStatsView() string {
	var s string

	s += headerStyle.Render("📈 Mood Statistics")
	s += newLine()

	if m.totalEntries == 0 {
		s += emptyStatsStyle.Render("No mood data recorded yet!")
		s += newLine()
		s += instructionStyle.Render("Press 's' to return and start tracking your moods")

		return s
	}

	moods := []mood{happy, sad, excited, calm}

	for _, mood := range moods {
		count := m.moodCount[mood]
		percentage := float64(count) / float64(m.totalEntries) * 100

		barWidth := int(percentage / 5)
		if barWidth > 20 {
			barWidth = 20
		}

		bar := ""
		for i := 0; i < barWidth; i++ {
			bar += "█"
		}

		statText := fmt.Sprintf("%s %s: %d times (%.1f%%)", mood.Emoji(), mood.String(), count, percentage)

		statStyle := statsItemStyle.
			Foreground(mood.Color()).
			BorderForeground(mood.Color())

		s += statStyle.Render(statText)

		if bar != "" {
			s += "\n" + statsBarStyle.
				Foreground(mood.Color()).
				Render(bar)
		}

		s += newLine()
	}

	s += newLine()
	s += summaryStyle.Render(fmt.Sprintf("Total mood entries: %d", m.totalEntries))
	s += newLine()

	s += instructionStyle.Render("Resss 's' to return to main view • 'r' to reset data • 'q' to quit")

	return s
}

var (
	// Header style - prominent title
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Align(lipgloss.Center).
			Width(60).
			Padding(1)

	// Current mood display - the main focus
	currentMoodStyle = lipgloss.NewStyle().
				Bold(true).
				Padding(1, 3).
				Margin(0, 2).
				Border(lipgloss.RoundedBorder()).
				Align(lipgloss.Center).
				Width(40)

	// Button styles for mood selection
	selectedButtonStyle = lipgloss.NewStyle().
				Bold(true).
				Padding(1, 2).
				Margin(0, 1).
				Border(lipgloss.ThickBorder()).
				Width(20).
				Align(lipgloss.Center)

	buttonStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Margin(0, 1).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			Width(20).
			Align(lipgloss.Center)

	// Message and instruction styles
	messageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Italic(true).
			Margin(0, 2).
			Align(lipgloss.Center)

	instructionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240")).
				Border(lipgloss.NormalBorder(), false, false, true, false).
				BorderForeground(lipgloss.Color("240")).
				Padding(1, 0, 0, 0).
				Align(lipgloss.Center)

	// Statistics styles
	quickStatsStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("117")).
			Margin(0, 2)

	quickStatsContentStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("248")).
				Margin(0, 4)

	statsItemStyle = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 2).
			Margin(0, 1).
			Border(lipgloss.NormalBorder(), false, true, false, false).
			Width(35)

	statsBarStyle = lipgloss.NewStyle().
			Margin(0, 3)

	summaryStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214")).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("214")).
			Padding(1).
			Align(lipgloss.Center)

	emptyStatsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true).
			Align(lipgloss.Center).
			Margin(2)

	// Quit message style
	quitStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170")).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(2).
			Margin(2).
			Align(lipgloss.Center)
)

func main() {
	program := tea.NewProgram(initialModel(), tea.WithAltScreen())

	if _, err := program.Run(); err != nil {
		log.Printf("Error running mood tracker: %v", err)
		os.Exit(1)
	}
}
