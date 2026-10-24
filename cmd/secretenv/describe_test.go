package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestDescribeCommand(t *testing.T) {
	testConfig(t, Config{
		Global: Project{
			Env:          map[string]string{"CONTEXT_DEV_API_KEY": "ctx-private-fixture"},
			Descriptions: map[string]string{"CONTEXT_DEV_API_KEY": "Auth: Authorization: Bearer $CONTEXT_DEV_API_KEY\nPasted by mistake: ctx-private-fixture"},
		},
		Projects: map[string]Project{
			"app":   {Env: map[string]string{"TOKEN": "app-private-fixture"}},
			"other": {Env: map[string]string{"NOTES": "other-private-fixture", "SHORT": "short-private-fixture"}, Descriptions: map[string]string{"NOTES": strings.Repeat("GET /search?q=a&limit=5\n", 13), "SHORT": "GET /search?q=a&limit=5"}},
		},
	})
	output, err := captureOutput(t, func() error { return run([]string{"describe", "CONTEXT_DEV_API_KEY"}) })
	if err != nil || !strings.Contains(output, "Bearer $CONTEXT_DEV_API_KEY\nPasted by mistake: [REDACTED]\n") || strings.Contains(output, "ctx-private-fixture") {
		t.Fatalf("describe: %q %v", output, err)
	}
	for _, args := range [][]string{{"describe"}, {"describe", "app:TOKEN"}, {"describe", "MISSING"}} {
		output, err := captureOutput(t, func() error { return run(args) })
		if err == nil || output != "" {
			t.Fatalf("%q: expected an error without output, got %q %v", args, output, err)
		}
	}
	output, err = captureOutput(t, func() error { return listSecrets(nil) })
	if err != nil {
		t.Fatal(err)
	}
	type secret struct {
		Ref         string `json:"ref"`
		Description string `json:"description"`
		ReadFirst   string `json:"read_first"`
	}
	type group struct {
		Project string   `json:"project"`
		Secrets []secret `json:"secrets"`
	}
	var got []group
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatal(err)
	}
	want := []group{
		{"Global", []secret{{Ref: "CONTEXT_DEV_API_KEY", Description: "Auth: Authorization: Bearer $CONTEXT_DEV_API_KEY\nPasted by mistake: [REDACTED]"}}},
		{"app", []secret{{Ref: "app:TOKEN"}}},
		{"other", []secret{{Ref: "other:NOTES", ReadFirst: "secretenv describe other:NOTES"}, {Ref: "other:SHORT", Description: "GET /search?q=a&limit=5"}}},
	}
	if !reflect.DeepEqual(got, want) || strings.Contains(output, "private-fixture") || !strings.Contains(output, "q=a&limit") || !strings.Contains(output, "\n  {") {
		t.Fatalf("list must group indented refs by project, inline short descriptions and point to describe for long ones:\n%s", output)
	}
}

func TestWorkspaceSecretDescription(t *testing.T) {
	testConfig(t, Config{Projects: map[string]Project{"app": {Env: map[string]string{"API_TOKEN": "private-fixture"}}}})
	cfg, _ := loadConfig()
	m := uiSize(newWorkspace(cfg), 144, 40)
	m.projectIndex = 1
	m.focus = 1
	m = uiType(m, "e")
	m = uiKey(m, tea.KeyTab, "")
	m = uiKey(m, tea.KeyTab, "")
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("POST /web/scrape\nquit after 429"), Paste: true})
	m = model.(workspace)
	if m = uiKey(m, tea.KeyUp, ""); m.fieldIndex != 2 {
		t.Fatal("up on the second line must stay in the description")
	}
	if m = uiKey(m, tea.KeyUp, ""); m.fieldIndex != 1 {
		t.Fatal("up on the first line must move to the value field")
	}
	if m = uiKey(m, tea.KeyDown, ""); m.fieldIndex != 2 {
		t.Fatal("down from the value field must enter the description")
	}
	m = uiKey(m, tea.KeyCtrlS, "")
	cfg, _ = loadConfig()
	app := cfg.Projects["app"]
	if m.form != "" || m.confirmation != "" || app.Env["API_TOKEN"] != "private-fixture" || app.Descriptions["API_TOKEN"] != "POST /web/scrape\nquit after 429" {
		t.Fatalf("description edit must save without replacing the value: form=%q confirm=%q %v", m.form, m.confirmation, app)
	}
	if view := ansi.Strip(m.View()); !strings.Contains(view, "DESCRIPTION") || !strings.Contains(view, "POST /web/scrape") {
		t.Fatal("details pane does not show the description")
	}
	m = uiType(m, "e")
	m = uiKey(m, tea.KeyCtrlU, "")
	m = uiType(m, "RENAMED_TOKEN")
	m = uiKey(m, tea.KeyCtrlS, "")
	cfg, _ = loadConfig()
	app = cfg.Projects["app"]
	if app.Env["RENAMED_TOKEN"] != "private-fixture" || app.Descriptions["RENAMED_TOKEN"] == "" || len(app.Env) != 1 || len(app.Descriptions) != 1 {
		t.Fatalf("rename did not carry value and description: %v", app)
	}
	m = uiType(m, "e")
	m = uiKey(m, tea.KeyShiftTab, "")
	for range 40 {
		m = uiKey(m, tea.KeyBackspace, "")
	}
	m = uiKey(m, tea.KeyCtrlS, "")
	cfg, _ = loadConfig()
	if len(cfg.Projects["app"].Descriptions) != 0 {
		t.Fatalf("empty description was not removed: %v", cfg.Projects["app"])
	}
	m = uiType(m, "a")
	m = uiType(m, "NEW_TOKEN")
	m = uiKey(m, tea.KeyEnter, "")
	m = uiType(m, "new-private-fixture")
	m = uiKey(m, tea.KeyEnter, "")
	cfg, _ = loadConfig()
	if m.form != "" || cfg.Projects["app"].Env["NEW_TOKEN"] != "new-private-fixture" {
		t.Fatal("enter on the value field must still save a new secret")
	}
}
