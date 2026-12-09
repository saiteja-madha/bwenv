package bws

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// Project identifies a physical Bitwarden project accessible to the machine account.
type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var projectUUID = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

// ListProjects discovers accessible physical projects without making changes.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	output, err := c.run(ctx, "project list", "project", "list")
	if err != nil {
		return nil, err
	}
	var projects []Project
	if err := json.Unmarshal(output, &projects); err != nil || projects == nil {
		return nil, errors.New("invalid bws project list response")
	}
	seen := make(map[string]bool, len(projects))
	for _, project := range projects {
		if !projectUUID.MatchString(project.ID) || strings.TrimSpace(project.Name) == "" {
			return nil, errors.New("invalid project record in bws project list response")
		}
		id := strings.ToLower(project.ID)
		if seen[id] {
			return nil, errors.New("duplicate project ID in bws project list response")
		}
		seen[id] = true
	}
	return projects, nil
}
