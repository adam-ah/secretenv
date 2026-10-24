package main

import (
	"errors"
	"fmt"
	"strings"
)

func describeSecret(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: secretenv describe REF")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	project, name, err := lookupSecret(cfg, args[0])
	if err != nil {
		return err
	}
	description := redactedDescription(project, name)
	if description == "" {
		return errors.New("no description saved for this secret")
	}
	fmt.Println(description)
	return nil
}

func redactedDescription(project Project, name string) string {
	description := project.Descriptions[name]
	if value := project.Env[name]; value != "" {
		description = strings.ReplaceAll(description, value, "[REDACTED]")
	}
	return description
}
