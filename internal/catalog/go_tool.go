package catalog

import "devcli/internal/i18n"

func goTool() Tool {
	source := Source{
		Name: "Go Releases",
		URL:  "https://go.dev/dl/",
	}

	return Tool{
		ID:          "go",
		DisplayName: "Go",
		Description: i18n.T("catalog.go.description"),
		Aliases:     []string{"golang"},
		Versions: []Version{
			{
				ID:             "stable",
				Label:          i18n.T("catalog.go.label.stable"),
				Default:        true,
				OfficialSource: source,
				InstallMethods: []InstallMethod{
					managerMethod("apt", source, "linux", "apt", []string{
						"sudo apt-get update",
						"sudo apt-get install -y golang-go",
					}, i18n.T("catalog.go.note.pkg")),
					managerMethod("dnf", source, "linux", "dnf", []string{
						"sudo dnf install -y golang",
					}),
					managerMethod("pacman", source, "linux", "pacman", []string{
						"sudo pacman -Sy --needed go",
					}),
					managerMethod("brew", source, "darwin", "brew", []string{
						"brew install go",
					}),
					managerMethod("winget", source, "windows", "winget", []string{
						"winget install -e --id GoLang.Go",
					}),
					managerMethod("choco", source, "windows", "choco", []string{
						"choco install golang -y",
					}),
					vendorMethod("go-official", source, []string{"linux", "windows", "darwin"}, nil,
						i18n.T("catalog.go.note.vendor")),
				},
				PathSuggestions: []PathSuggestion{
					pathSuggestion(
						"go-bin-official",
						[]string{"linux", "darwin"},
						[]string{"go-official"},
						"/usr/local/go/bin",
						i18n.T("catalog.go.path.vendor"),
					),
				},
			},
			{
				ID:             "previous-stable",
				Label:          i18n.T("catalog.go.label.previous"),
				Default:        false,
				OfficialSource: source,
				InstallMethods: []InstallMethod{
					vendorMethod("go-dl", source, []string{"linux", "darwin", "windows"}, nil, i18n.T("catalog.go.note.previous")),
				},
				PathSuggestions: []PathSuggestion{
					pathSuggestion(
						"go-bin",
						[]string{"linux", "darwin"},
						[]string{"go-dl"},
						"/usr/local/go/bin",
						i18n.T("catalog.go.path.previous"),
					),
				},
			},
		},
	}
}
