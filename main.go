package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

var (
	orange    = lipgloss.Color("#FF7A00")
	orangeDim = lipgloss.Color("#B85A00")
	white     = lipgloss.Color("#E4E4E7")
	gray      = lipgloss.Color("#A1A1AA")
	dimGray   = lipgloss.Color("#52525B")
	green     = lipgloss.Color("#22C55E")
	red       = lipgloss.Color("#EF4444")

	octoStyle = lipgloss.NewStyle().Foreground(orange)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(orange).
			Padding(0, 0, 0, 2)

	dividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#27272A")).
			Padding(0, 0, 0, 2)

	labelStyle = lipgloss.NewStyle().
			Foreground(gray).
			Padding(0, 0, 0, 2)

	inputBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#2F2F35")).
			Padding(0, 1)

	inputFocusBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(orange).
				Padding(0, 1)

	resultHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(orange).
				Padding(0, 0, 0, 2)

	resultBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#2F2F35")).
			Padding(1, 2)

	helpStyle = lipgloss.NewStyle().
			Foreground(dimGray).
			Padding(0, 0, 0, 2)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(gray).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(red).
			Padding(0, 0, 0, 2)

	successStyle = lipgloss.NewStyle().
			Foreground(green).
			Padding(0, 0, 0, 2)

	productLabelStyle = lipgloss.NewStyle().
				Foreground(dimGray).
				Padding(0, 0, 0, 2)

	productValueStyle = lipgloss.NewStyle().
				Foreground(white).
				Padding(0, 0, 0, 0)
)

type Config struct {
	APIKey string `json:"api_key"`
}

type SavedResult struct {
	Product        string `json:"product"`
	TargetAudience string `json:"target_audience"`
	SocialCaption  string `json:"social_media_caption"`
	AdHeadline     string `json:"ad_headline"`
	CTA            string `json:"cta"`
	SavedAt        string `json:"saved_at"`
}

func configDir() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(d, "octocopy")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func marketingDetailsDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(wd, "Marketing Details")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func loadConfig() (*Config, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("empty api key")
	}
	return &cfg, nil
}

func saveConfig(apiKey string) error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	cfg := Config{APIKey: apiKey}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0600)
}

func sanitizeFilename(name string) string {
	name = strings.ToLower(name)
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	if s == "" {
		return "untitled"
	}
	return s
}

func octopusNeutral() string {
	return "    ,---.\n   ( @ @ )\n    ).-.(\n   '/|||\\`\n     '|`"
}

func octopusExcited() string {
	return "    ,---.\n   ( O O )\n    ).-.(\n   '/|||\\`\n     '|`"
}

func octopusThinking() string {
	return "    ,---.\n   ( \u2022 ? )\n    ).-.(\n   '/|||\\`\n     '|`"
}

func octopusHappy() string {
	return "    ,---.\n   ( ^ ^ )\n    ).-.(\n   '/|||\\`\n     '|`"
}

func octopusSad() string {
	return "    ,---.\n   ( ; ; )\n    ).-.(\n   '/|||\\`\n     '|`"
}

type state int

const (
	stateKeyInput state = iota
	stateMainInput
	stateLoading
	stateResults
	stateError
)

type runPythonMsg struct {
	output string
	err    error
}

type Model struct {
	state         state
	apiKey        string
	keyInput      textinput.Model
	productInput  textinput.Model
	audienceInput textinput.Model
	spin          spinner.Model
	product       string
	audience      string
	result        string
	resultMap     map[string]interface{}
	errorMsg      string
	savedMsg      string
	width         int
}

func initialModel() Model {
	ki := textinput.New()
	ki.Placeholder = "sk-or-v1-xxxxxxxxxxxxxxxx"
	ki.Focus()
	ki.CharLimit = 128
	ki.Width = 56
	ki.EchoMode = textinput.EchoPassword
	ki.EchoCharacter = '•'
	ki.PromptStyle = lipgloss.NewStyle().Foreground(orange)
	ki.TextStyle = lipgloss.NewStyle().Foreground(white)
	ki.PlaceholderStyle = lipgloss.NewStyle().Foreground(dimGray)

	pi := textinput.New()
	pi.Placeholder = "e.g. Noise-cancelling headphones"
	pi.CharLimit = 100
	pi.Width = 56
	pi.PromptStyle = lipgloss.NewStyle().Foreground(orange)
	pi.TextStyle = lipgloss.NewStyle().Foreground(white)
	pi.PlaceholderStyle = lipgloss.NewStyle().Foreground(dimGray)

	ai := textinput.New()
	ai.Placeholder = "e.g. remote workers who coffee-shop"
	ai.CharLimit = 100
	ai.Width = 56
	ai.PromptStyle = lipgloss.NewStyle().Foreground(orange)
	ai.TextStyle = lipgloss.NewStyle().Foreground(white)
	ai.PlaceholderStyle = lipgloss.NewStyle().Foreground(dimGray)

	s := spinner.New()
	s.Style = lipgloss.NewStyle().Foreground(orange)
	s.Spinner = spinner.Pulse

	m := Model{
		state:         stateKeyInput,
		keyInput:      ki,
		productInput:  pi,
		audienceInput: ai,
		spin:          s,
		width:         80,
	}

	cfg, err := loadConfig()
	if err == nil && cfg != nil {
		m.apiKey = cfg.APIKey
		m.state = stateMainInput
		m.productInput.Focus()
	}

	return m
}

func (m Model) Init() tea.Cmd {
	if m.state == stateLoading {
		return tea.Batch(m.spin.Tick, runPythonCmd(m.apiKey, m.product, m.audience))
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		if m.width < 60 {
			m.width = 60
		}
		if m.width > 100 {
			m.width = 100
		}
	}

	switch m.state {
	case stateKeyInput:
		return updateKeyInput(m, msg)
	case stateMainInput:
		return updateMainInput(m, msg)
	case stateLoading:
		return updateLoading(m, msg)
	case stateResults:
		return updateResults(m, msg)
	case stateError:
		return updateError(m, msg)
	}
	return m, nil
}

func updateKeyInput(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.keyInput, cmd = m.keyInput.Update(msg)

	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.Type == tea.KeyEnter {
		key := strings.TrimSpace(m.keyInput.Value())
		if key == "" {
			m.errorMsg = "API key cannot be empty"
			m.state = stateError
			return m, nil
		}
		m.apiKey = key
		if err := saveConfig(key); err != nil {
			m.errorMsg = fmt.Sprintf("Failed to save config: %v", err)
			m.state = stateError
			return m, nil
		}
		m.productInput.Focus()
		m.state = stateMainInput
		return m, nil
	}

	return m, cmd
}

func updateMainInput(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd1, cmd2 tea.Cmd
	m.productInput, cmd1 = m.productInput.Update(msg)
	m.audienceInput, cmd2 = m.audienceInput.Update(msg)

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.Type {
		case tea.KeyEnter:
			product := strings.TrimSpace(m.productInput.Value())
			audience := strings.TrimSpace(m.audienceInput.Value())
			if product == "" || audience == "" {
				return m, nil
			}
			m.product = product
			m.audience = audience
			m.resultMap = nil
			m.savedMsg = ""
			m.state = stateLoading
			return m, tea.Batch(
				m.spin.Tick,
				runPythonCmd(m.apiKey, product, audience),
			)
		case tea.KeyTab:
			if m.productInput.Focused() {
				m.productInput.Blur()
				m.audienceInput.Focus()
			} else {
				m.audienceInput.Blur()
				m.productInput.Focus()
			}
			return m, nil
		}
	}

	return m, tea.Batch(cmd1, cmd2)
}

func updateLoading(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case runPythonMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
			m.state = stateError
			return m, nil
		}
		m.result = msg.output
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(msg.output), &data); err == nil {
			m.resultMap = data
		}
		m.state = stateResults
		return m, nil
	}
	return m, nil
}

func updateResults(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "enter":
			m.productInput.SetValue("")
			m.audienceInput.SetValue("")
			m.productInput.Focus()
			m.savedMsg = ""
			m.state = stateMainInput
			return m, nil
		case "s":
			if m.resultMap == nil {
				return m, nil
			}
			err := saveResult(m.resultMap)
			if err != nil {
				m.savedMsg = fmt.Sprintf("Failed to save: %v", err)
			} else {
				product, _ := m.resultMap["product"].(string)
				filename := sanitizeFilename(product) + ".json"
				m.savedMsg = "Saved to Marketing Details/" + filename
			}
			return m, nil
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func updateError(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "enter":
			if m.apiKey == "" {
				m.state = stateKeyInput
			} else {
				m.state = stateMainInput
			}
			return m, nil
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func saveResult(data map[string]interface{}) error {
	dir, err := marketingDetailsDir()
	if err != nil {
		return err
	}
	product, _ := data["product"].(string)
	audience, _ := data["target_audience"].(string)
	caption, _ := data["social_media_caption"].(string)
	headline, _ := data["ad_headline"].(string)
	cta, _ := data["cta"].(string)

	sr := SavedResult{
		Product:        product,
		TargetAudience: audience,
		SocialCaption:  caption,
		AdHeadline:     headline,
		CTA:            cta,
		SavedAt:        time.Now().Format(time.RFC3339),
	}

	filename := sanitizeFilename(product) + ".json"
	dataBytes, err := json.MarshalIndent(sr, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, filename), dataBytes, 0644)
}

func runPythonCmd(apiKey, product, audience string) tea.Cmd {
	return func() tea.Msg {
		scriptPath := findPythonScript()
		if scriptPath == "" {
			return runPythonMsg{err: fmt.Errorf("generate.py not found in current directory")}
		}

		pythonBin := findPython()
		if pythonBin == "" {
			return runPythonMsg{err: fmt.Errorf("python not found in PATH")}
		}

		cmd := exec.Command(pythonBin, scriptPath, product, audience)
		cmd.Env = append(os.Environ(), "OPENROUTER_API_KEY="+apiKey)

		output, err := cmd.Output()
		if err != nil {
			stderr := ""
			if ee, ok := err.(*exec.ExitError); ok {
				stderr = string(ee.Stderr)
			}
			return runPythonMsg{
				err: fmt.Errorf("python: %w\n%s", err, stderr),
			}
		}

		if !json.Valid(output) {
			return runPythonMsg{
				err: fmt.Errorf("python output is not valid JSON:\n%s", string(output)),
			}
		}

		return runPythonMsg{output: string(output)}
	}
}

func findPython() string {
	for _, name := range []string{"python", "python3", "py"} {
		if _, err := exec.LookPath(name); err == nil {
			return name
		}
	}
	return ""
}

func findPythonScript() string {
	for _, p := range []string{"generate.py", filepath.Join(".", "generate.py")} {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "generate.py")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func boxWidth(total int) int {
	w := total - 8
	if w < 52 {
		w = 52
	}
	if w > 88 {
		w = 88
	}
	return w
}

func (m Model) View() string {
	w := m.width
	bw := boxWidth(w)

	var b strings.Builder

	b.WriteString(headerStyle.Render("◆  OctoCopy"))
	b.WriteString("\n")

	pet := octopusNeutral()
	switch m.state {
	case stateKeyInput:
		pet = octopusExcited()
	case stateLoading:
		pet = octopusThinking()
	case stateResults:
		pet = octopusHappy()
	case stateError:
		pet = octopusSad()
	}
	b.WriteString(octoStyle.Render(pet))
	b.WriteString("\n")
	b.WriteString(dividerStyle.Render(strings.Repeat("─", w-4)))
	b.WriteString("\n\n")

	switch m.state {
	case stateKeyInput:
		b.WriteString(viewKeyInput(m, bw))
	case stateMainInput:
		b.WriteString(viewMainInput(m, bw))
	case stateLoading:
		b.WriteString(viewLoading(m))
	case stateResults:
		b.WriteString(viewResults(m, bw))
	case stateError:
		b.WriteString(viewError(m, bw))
	}

	return b.String()
}

func viewKeyInput(m Model, bw int) string {
	var b strings.Builder

	b.WriteString(labelStyle.Render("OpenRouter API Key"))
	b.WriteString("\n")

	if m.keyInput.Focused() {
		b.WriteString(inputFocusBoxStyle.Width(bw).Render(m.keyInput.View()))
	} else {
		b.WriteString(inputBoxStyle.Width(bw).Render(m.keyInput.View()))
	}
	b.WriteString("\n\n")

	b.WriteString(helpStyle.Render("  "))
	b.WriteString(helpKeyStyle.Render("enter"))
	b.WriteString(helpStyle.Render(" save  ·  "))
	b.WriteString(helpKeyStyle.Render("ctrl+c"))
	b.WriteString(helpStyle.Render(" quit"))
	return b.String()
}

func viewMainInput(m Model, bw int) string {
	var b strings.Builder

	b.WriteString(labelStyle.Render("Product Name"))
	b.WriteString("\n")
	if m.productInput.Focused() {
		b.WriteString(inputFocusBoxStyle.Width(bw).Render(m.productInput.View()))
	} else {
		b.WriteString(inputBoxStyle.Width(bw).Render(m.productInput.View()))
	}
	b.WriteString("\n\n")

	b.WriteString(labelStyle.Render("Target Audience"))
	b.WriteString("\n")
	if m.audienceInput.Focused() {
		b.WriteString(inputFocusBoxStyle.Width(bw).Render(m.audienceInput.View()))
	} else {
		b.WriteString(inputBoxStyle.Width(bw).Render(m.audienceInput.View()))
	}
	b.WriteString("\n\n")

	b.WriteString(helpStyle.Render("  "))
	b.WriteString(helpKeyStyle.Render("enter"))
	b.WriteString(helpStyle.Render(" generate  ·  "))
	b.WriteString(helpKeyStyle.Render("tab"))
	b.WriteString(helpStyle.Render(" switch  ·  "))
	b.WriteString(helpKeyStyle.Render("ctrl+c"))
	b.WriteString(helpStyle.Render(" quit"))
	return b.String()
}

func viewLoading(m Model) string {
	return fmt.Sprintf("  %s  Generating marketing copy...\n", m.spin.View())
}

func viewResults(m Model, bw int) string {
	var b strings.Builder

	data := m.resultMap
	if data == nil {
		b.WriteString(errorStyle.Render("Failed to parse result"))
		return b.String()
	}

	if errStr, ok := data["error"].(string); ok {
		b.WriteString(errorStyle.Render("API Error: " + errStr))
		return b.String()
	}

	product, _ := data["product"].(string)
	audience, _ := data["target_audience"].(string)
	caption, _ := data["social_media_caption"].(string)
	headline, _ := data["ad_headline"].(string)
	cta, _ := data["cta"].(string)

	if product != "" {
		b.WriteString(fmt.Sprintf("  %s  %s\n", productLabelStyle.Render("Product"), productValueStyle.Render(product)))
	}
	if audience != "" {
		b.WriteString(fmt.Sprintf("  %s  %s\n\n", productLabelStyle.Render("Audience"), productValueStyle.Render(audience)))
	}

	if caption != "" {
		b.WriteString(resultHeaderStyle.Render("Social Media Caption"))
		b.WriteString("\n")
		b.WriteString(resultBoxStyle.Width(bw).Render(caption))
		b.WriteString("\n\n")
	}

	if headline != "" {
		b.WriteString(resultHeaderStyle.Render("Ad Headline"))
		b.WriteString("\n")
		b.WriteString(resultBoxStyle.Width(bw).Render(headline))
		b.WriteString("\n\n")
	}

	if cta != "" {
		b.WriteString(resultHeaderStyle.Render("Call to Action"))
		b.WriteString("\n")
		b.WriteString(resultBoxStyle.Width(bw).Render(cta))
		b.WriteString("\n\n")
	}

	if m.savedMsg != "" {
		b.WriteString(successStyle.Render("✔  " + m.savedMsg))
		b.WriteString("\n\n")
	}

	b.WriteString(helpStyle.Render("  "))
	b.WriteString(helpKeyStyle.Render("enter"))
	b.WriteString(helpStyle.Render(" new  ·  "))
	b.WriteString(helpKeyStyle.Render("s"))
	b.WriteString(helpStyle.Render(" save  ·  "))
	b.WriteString(helpKeyStyle.Render("q"))
	b.WriteString(helpStyle.Render(" quit"))
	return b.String()
}

func viewError(m Model, bw int) string {
	var b strings.Builder
	b.WriteString(errorStyle.Render("✕  " + m.errorMsg))
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("  "))
	b.WriteString(helpKeyStyle.Render("enter"))
	b.WriteString(helpStyle.Render(" back  ·  "))
	b.WriteString(helpKeyStyle.Render("q"))
	b.WriteString(helpStyle.Render(" quit"))
	return b.String()
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
