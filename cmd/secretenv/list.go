package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
)

const maxInlineDescription = 300

func listSecrets(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	project := flags.String("project", "", "exact configured name")
	here := flags.Bool("here", false, "Global plus secrets matching this folder's name/path")
	if err := flags.Parse(args); err != nil {
		return errors.New("usage: secretenv list [--here | --project NAME]")
	}
	if flags.NArg() != 0 {
		return errors.New("usage: secretenv list [--here | --project NAME]")
	}
	if *here && *project != "" {
		return errors.New("use either --here or --project, not both")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	type secret struct {
		Ref         string `json:"ref"`
		Description string `json:"description,omitempty"`
		ReadFirst   string `json:"read_first,omitempty"`
	}
	type group struct {
		Project string   `json:"project"`
		Secrets []secret `json:"secrets"`
	}
	groups := []group{}
	addProject := func(selector string, project Project) {
		g := group{Project: selector, Secrets: []secret{}}
		if selector == globalSelector {
			g.Project = "Global"
		}
		for _, name := range secretNames(project) {
			s := secret{Ref: name}
			if selector != globalSelector {
				s.Ref = selector + ":" + name
			}
			if description := redactedDescription(project, name); len(description) > maxInlineDescription {
				s.ReadFirst = "secretenv describe " + shellArgument(s.Ref)
			} else {
				s.Description = description
			}
			g.Secrets = append(g.Secrets, s)
		}
		groups = append(groups, g)
	}
	if *project == "" {
		addProject(globalSelector, cfg.Global)
	}
	if *project != "" {
		match, err := selectProject(cfg, *project)
		if err != nil {
			return err
		}
		addProject(match.Selector, match.Project)
	} else if *here {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		if match := matchingProject(cfg, cleanPath(cwd)); match != nil {
			addProject(match.Selector, match.Project)
		}
	} else {
		for _, name := range projectNames(cfg) {
			addProject(name, cfg.Projects[name])
		}
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(groups)
}
