package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"devcli/internal/catalog"
	"devcli/internal/i18n"
	"devcli/internal/platform"
)

type PathPlan struct {
	ID                string
	Directory         string
	ProfileFile       string
	Line              string
	Message           string
	AlreadyConfigured bool
}

type Plan struct {
	Tool          catalog.Tool
	Version       catalog.Version
	Method        catalog.InstallMethod
	Commands      []string
	Manager       string
	Strategy      string
	SourceURL     string
	SupportTarget string
	SupportLevel  string
	Warnings      []string
	PathPlans     []PathPlan
}

func BuildPlan(tool catalog.Tool, versionID string, env platform.Environment) (Plan, error) {
	version, ok := tool.FindVersion(versionID)
	if !ok {
		return Plan{}, fmt.Errorf(i18n.T("planner.version_not_supported"), versionID, tool.DisplayName)
	}

	method, err := chooseMethod(version, env)
	if err != nil {
		return Plan{}, err
	}

	strategy := string(method.Type)
	manager := ""
	if len(method.Managers) > 0 {
		manager = method.Managers[0]
	}

	return Plan{
		Tool:          tool,
		Version:       version,
		Method:        method,
		Commands:      append([]string(nil), method.Commands...),
		Manager:       manager,
		Strategy:      strategy,
		SourceURL:     method.Source.URL,
		SupportTarget: env.SupportTarget,
		SupportLevel:  env.SupportLevel,
		Warnings:      buildWarnings(method, env),
		PathPlans:     buildPathPlans(version, method, env),
	}, nil
}

func chooseMethod(version catalog.Version, env platform.Environment) (catalog.InstallMethod, error) {
	for _, preferredManager := range env.PreferredManagers {
		for _, method := range version.InstallMethods {
			if supportsOS(method, env.OS) && contains(method.Managers, preferredManager) {
				return method, nil
			}
		}
	}

	for _, method := range version.InstallMethods {
		if supportsOS(method, env.OS) && method.Type == catalog.MethodVendorDownload {
			return method, nil
		}
	}

	for _, method := range version.InstallMethods {
		if supportsOS(method, env.OS) {
			return method, nil
		}
	}

	return catalog.InstallMethod{}, fmt.Errorf(i18n.T("planner.no_method"), version.Label, env.OS)
}

func supportsOS(method catalog.InstallMethod, osName string) bool {
	if len(method.SupportedOS) == 0 {
		return true
	}

	return contains(method.SupportedOS, osName)
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}

func buildPathPlans(version catalog.Version, method catalog.InstallMethod, env platform.Environment) []PathPlan {
	plans := make([]PathPlan, 0, len(version.PathSuggestions))

	for _, suggestion := range version.PathSuggestions {
		if !supportsPathSuggestion(suggestion, method, env.OS) {
			continue
		}

		profileFile, line, err := resolvePathPersistence(env, suggestion.Directory)
		if err != nil {
			continue
		}

		alreadyConfigured := pathAlreadyConfigured(profileFile, suggestion.Directory, line)
		plans = append(plans, PathPlan{
			ID:                suggestion.ID,
			Directory:         suggestion.Directory,
			ProfileFile:       profileFile,
			Line:              line,
			Message:           suggestion.Message,
			AlreadyConfigured: alreadyConfigured,
		})
	}

	return plans
}

func supportsPathSuggestion(suggestion catalog.PathSuggestion, method catalog.InstallMethod, osName string) bool {
	if len(suggestion.SupportedOS) > 0 && !contains(suggestion.SupportedOS, osName) {
		return false
	}

	if len(suggestion.InstallMethodIDs) > 0 && !contains(suggestion.InstallMethodIDs, method.ID) {
		return false
	}

	return true
}

func resolvePathPersistence(env platform.Environment, directory string) (string, string, error) {
	switch env.OS {
	case "linux", "darwin":
		profileFile := filepath.Join(env.HomeDir, ".profile")
		line := fmt.Sprintf("export PATH=\"%s:$PATH\"", directory)

		switch env.ShellName {
		case "bash":
			profileFile = filepath.Join(env.HomeDir, ".bashrc")
		case "zsh":
			profileFile = filepath.Join(env.HomeDir, ".zshrc")
		case "fish":
			profileFile = filepath.Join(env.HomeDir, ".config", "fish", "config.fish")
			line = fmt.Sprintf("fish_add_path -m %s", directory)
		}

		return profileFile, line, nil
	default:
		return "", "", fmt.Errorf(i18n.T("planner.path_unsupported"), env.OS)
	}
}

func pathAlreadyConfigured(profileFile string, directory string, line string) bool {
	content, err := os.ReadFile(profileFile)
	if err != nil {
		return false
	}

	text := string(content)
	expandedDirectory := expandHome(directory)

	return strings.Contains(text, line) ||
		(expandedDirectory != directory && strings.Contains(text, expandedDirectory)) ||
		strings.Contains(text, directory)
}

func expandHome(value string) string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return value
	}

	return strings.ReplaceAll(value, "$HOME", homeDir)
}

func buildWarnings(method catalog.InstallMethod, env platform.Environment) []string {
	warnings := append([]string(nil), env.SupportNotes...)

	if env.OS == "windows" && method.Type == catalog.MethodVendorDownload {
		warnings = append(warnings, i18n.T("planner.warning.windows_vendor"))
	}

	if env.OS == "linux" && env.SupportLevel != "official" && method.Type == catalog.MethodPackageManager {
		warnings = append(warnings, i18n.T("planner.warning.best_effort_linux"))
	}

	return warnings
}
