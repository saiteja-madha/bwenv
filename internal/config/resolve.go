package config

import (
	"errors"
	"strings"

	"bwsenv/internal/environment"
)

// Selection holds one precedence level of explicit settings.
type Selection struct {
	Project, ProjectID, App, Region string
	IncludeShared                   *bool
}

// Context describes the resolved configuration without carrying any token.
type Context struct {
	Project       string            `json:"project"`
	ProjectID     string            `json:"project_id"`
	App           string            `json:"app"`
	Credential    string            `json:"credential"`
	Region        string            `json:"region"`
	IncludeShared bool              `json:"include_shared"`
	Dotenv        string            `json:"dotenv"`
	Source        map[string]string `json:"source"`
	Validation    Validation        `json:"-"`
}

// Resolve applies CLI, environment, trusted local, then global precedence.
func Resolve(g Global, local *LocalFile, cli, env Selection) (Context, error) {
	out := Context{Region: "us", Source: map[string]string{"region": "default", "include_shared": "default"}}
	if local != nil && g.Trust[local.Location] != local.Digest {
		return Context{}, errors.New("local configuration is untrusted. Review it and run bwsenv trust, or use --no-local")
	}
	project := g.DefaultProject
	if project != "" {
		out.Source["project"] = "global"
	}
	if local != nil {
		app := local.Config
		out.Validation = app.Validation
		project, out.App, out.IncludeShared, out.Dotenv = app.Project, app.App, app.IncludeShared, app.Dotenv.File
		for _, field := range []string{"project", "app", "include_shared"} {
			out.Source[field] = "local"
		}
		if out.Dotenv != "" {
			out.Source["dotenv"] = "local"
		}
	}
	var id string
	for _, level := range []struct {
		source string
		value  Selection
	}{{"environment", env}, {"cli", cli}} {
		value := level.value
		if value.Project != "" || value.ProjectID != "" {
			project, id = value.Project, value.ProjectID
			out.Source["project"] = level.source
		}
		if value.App != "" {
			out.App, out.Source["app"] = value.App, level.source
		}
		if value.IncludeShared != nil {
			out.IncludeShared, out.Source["include_shared"] = *value.IncludeShared, level.source
		}
	}
	if project != "" && id != "" {
		return Context{}, errors.New("select exactly one project alias or project UUID")
	}
	if project != "" {
		mapping, ok := g.Projects[project]
		if !ok {
			return Context{}, errors.New("selected project alias is not configured. Use bwsenv project list")
		}
		out.Project, id = project, mapping.ID
		out.Credential = mapping.Credential
		out.Region = mapping.Region
		if out.Credential != "" {
			out.Region = g.Credentials[out.Credential].Region
			out.Source["credential"] = "global"
		}
		out.Source["region"] = "global"
	}
	if id != "" && !ValidUUID(id) {
		return Context{}, errors.New("selected project ID must be a full UUID")
	}
	out.ProjectID = strings.ToLower(id)
	if out.App != "" {
		if err := environment.ValidateApp(out.App); err != nil {
			return Context{}, err
		}
	}
	region, source := env.Region, "environment"
	if cli.Region != "" {
		region, source = cli.Region, "cli"
	}
	if region != "" {
		if !ValidRegion(region) {
			return Context{}, errors.New("region must be us or eu")
		}
		if out.Project != "" && region != out.Region {
			return Context{}, errors.New("selected region conflicts with the configured project region")
		}
		out.Region, out.Source["region"] = region, source
	}
	return out, nil
}
