package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/filepicker"
	tea "github.com/charmbracelet/bubbletea"
)

type ViewStade int

const (
	StateFileSelector ViewStade = iota
	StateReload
)

type model struct {
	filepicker   filepicker.Model
	selectedFile string
	quitting     bool
	err          error
	view         ViewStade
	lastAction   string
}

type clearErrorMsg struct{}
type reloadFinishedMsg string
type ReloadRequest struct {
	BinaryPath string `json:"binary_path"`
}

func clearErrorAfter(t time.Duration) tea.Cmd {
	return tea.Tick(t, func(_ time.Time) tea.Msg {
		return clearErrorMsg{}
	})
}

func doBuildAndReload(sourcePath string) tea.Cmd {
	return func() tea.Msg {
		baseURL := "http://localhost:8080/api/v1/plugin/"
		moduleName := "devPlugin"
		binPath := "./addons/devPlugin.exe"

		cmd := exec.Command("go", "build", "-o", binPath, sourcePath)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			return reloadFinishedMsg("Build Error:\n" + stderr.String())
		}

		client := &http.Client{Timeout: 10 * time.Second}

		unloadValues := url.Values{}
		unloadValues.Set("module", moduleName)

		reqUnload, _ := http.NewRequest(http.MethodDelete, baseURL+"?"+unloadValues.Encode(), nil)
		respUnload, err := client.Do(reqUnload)
		if err == nil {
			respUnload.Body.Close()
		}

		loadValues := url.Values{}
		loadValues.Set("module", moduleName)

		respLoad, err := client.PostForm(baseURL, loadValues)
		if err != nil {
			return reloadFinishedMsg("API Error: Hofao host unreachable")
		}
		defer respLoad.Body.Close()

		if respLoad.StatusCode != http.StatusOK {
			return reloadFinishedMsg(fmt.Sprintf("API Error: Host returned status %d", respLoad.StatusCode))
		}

		return reloadFinishedMsg(moduleName + " reloaded at " + time.Now().Format("15:04:05"))
	}
}

func (m model) Init() tea.Cmd {
	return m.filepicker.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "q":
			if m.view == StateReload {
				m.view = StateFileSelector
				return m, nil
			}
			m.quitting = true
			return m, tea.Quit
		}

	case clearErrorMsg:
		m.err = nil
		return m, nil

	case reloadFinishedMsg:
		m.lastAction = "Last reload: " + string(msg)
		return m, nil
	}

	var cmd tea.Cmd

	if m.view == StateFileSelector {
		m.filepicker, cmd = m.filepicker.Update(msg)

		if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
			m.selectedFile = path
			m.view = StateReload
			return m, nil
		}

		if didSelect, path := m.filepicker.DidSelectDisabledFile(msg); didSelect {
			m.err = errors.New(path + " is not valid.")
			return m, tea.Batch(cmd, clearErrorAfter(2*time.Second))
		}
	} else {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "r" {
				return m, doBuildAndReload(m.selectedFile)
			}
		}
	}

	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return "\n  Hofao CLI closed. Bye!\n"
	}

	var s strings.Builder

	switch m.view {
	case StateFileSelector:
		s.WriteString("\n  ")
		if m.err != nil {
			s.WriteString(m.filepicker.Styles.DisabledFile.Render(m.err.Error()))
		} else {
			s.WriteString("Pick a plugin file (.go):")
		}
		s.WriteString("\n\n" + m.filepicker.View() + "\n")

	case StateReload:
		s.WriteString("\n  " + m.filepicker.Styles.Selected.Render("Target: "+m.selectedFile))
		s.WriteString("\n\n  Status: " + m.lastAction)
		s.WriteString("\n\n  [r] Reload Plugin")
		s.WriteString("\n  [q] Back to File Picker")
		s.WriteString("\n  [ctrl+c] Quit")
		s.WriteString("\n")
	}

	return s.String()
}

func main() {
	fp := filepicker.New()
	fp.AllowedTypes = []string{".go"}
	fp.CurrentDirectory = "./modules"

	m := model{
		filepicker: fp,
		view:       StateFileSelector,
	}

	if _, err := tea.NewProgram(&m).Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
	}
}
