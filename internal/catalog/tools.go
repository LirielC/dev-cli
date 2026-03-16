package catalog

import (
	"sort"
	"strings"
)

type InstallMethodType string

const (
	MethodPackageManager InstallMethodType = "package_manager"
	MethodVendorDownload InstallMethodType = "vendor_download"
)

type Source struct {
	Name string
	URL  string
}

type InstallMethod struct {
	ID          string
	Type        InstallMethodType
	SupportedOS []string
	Managers    []string
	Source      Source
	Commands    []string
	Notes       []string
}

type PathSuggestion struct {
	ID               string
	SupportedOS      []string
	InstallMethodIDs []string
	Directory        string
	Message          string
}

type Version struct {
	ID              string
	Label           string
	Default         bool
	OfficialSource  Source
	InstallMethods  []InstallMethod
	PathSuggestions []PathSuggestion
}

type Tool struct {
	ID          string
	DisplayName string
	Description string
	Aliases     []string
	Versions    []Version
}

func All() map[string]Tool {
	tools := []Tool{
		javaTool(),
		goTool(),
		rustTool(),
		nodeTool(),
		cppTool(),
	}

	result := make(map[string]Tool, len(tools))
	for _, tool := range tools {
		result[tool.ID] = tool
	}

	return result
}

func SortedTools() []Tool {
	tools := make([]Tool, 0, len(All()))
	for _, tool := range All() {
		tools = append(tools, tool)
	}

	sort.Slice(tools, func(i, j int) bool {
		return tools[i].DisplayName < tools[j].DisplayName
	})

	return tools
}

func Get(id string) (Tool, bool) {
	normalized := normalize(id)
	for _, tool := range All() {
		if normalize(tool.ID) == normalized {
			return tool, true
		}

		for _, alias := range tool.Aliases {
			if normalize(alias) == normalized {
				return tool, true
			}
		}
	}

	return Tool{}, false
}

func (t Tool) FindVersion(id string) (Version, bool) {
	normalized := normalize(id)

	for _, version := range t.Versions {
		if normalize(version.ID) == normalized || normalize(version.Label) == normalized {
			return version, true
		}
	}

	return Version{}, false
}

func (t Tool) DefaultVersion() Version {
	for _, version := range t.Versions {
		if version.Default {
			return version
		}
	}

	return t.Versions[0]
}

func managerMethod(id string, source Source, osName string, manager string, commands []string, notes ...string) InstallMethod {
	return InstallMethod{
		ID:          id,
		Type:        MethodPackageManager,
		SupportedOS: []string{osName},
		Managers:    []string{manager},
		Source:      source,
		Commands:    commands,
		Notes:       notes,
	}
}

func vendorMethod(id string, source Source, supportedOS []string, commands []string, notes ...string) InstallMethod {
	return InstallMethod{
		ID:          id,
		Type:        MethodVendorDownload,
		SupportedOS: supportedOS,
		Source:      source,
		Commands:    commands,
		Notes:       notes,
	}
}

func pathSuggestion(id string, supportedOS []string, installMethodIDs []string, directory string, message string) PathSuggestion {
	return PathSuggestion{
		ID:               id,
		SupportedOS:      supportedOS,
		InstallMethodIDs: installMethodIDs,
		Directory:        directory,
		Message:          message,
	}
}

func normalize(value string) string {
	replacer := strings.NewReplacer(" ", "", "-", "", "_", "", "/", "", ".", "")
	return strings.ToLower(replacer.Replace(strings.TrimSpace(value)))
}
