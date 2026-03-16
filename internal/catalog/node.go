package catalog

import "devcli/internal/i18n"

func nodeTool() Tool {
	source := Source{
		Name: "Node.js LTS",
		URL:  "https://nodejs.org/en/download",
	}

	return Tool{
		ID:          "node",
		DisplayName: "Node.js",
		Description: i18n.T("catalog.node.description"),
		Aliases:     []string{"nodejs", "npm"},
		Versions: []Version{
			{
				ID:             "lts",
				Label:          i18n.T("catalog.node.label.lts"),
				Default:        true,
				OfficialSource: source,
				InstallMethods: []InstallMethod{
					managerMethod("apt", source, "linux", "apt", []string{
						"curl -fsSL https://deb.nodesource.com/setup_lts.x | sudo -E bash -",
						"sudo apt-get install -y nodejs",
					}),
					managerMethod("dnf", source, "linux", "dnf", []string{
						"curl -fsSL https://rpm.nodesource.com/setup_lts.x | sudo bash -",
						"sudo dnf install -y nodejs",
					}),
					managerMethod("pacman", source, "linux", "pacman", []string{
						"sudo pacman -Sy --needed nodejs npm",
					}, i18n.T("catalog.node.note.pacman")),
					managerMethod("brew", source, "darwin", "brew", []string{
						"brew install node",
					}),
					managerMethod("winget", source, "windows", "winget", []string{
						"winget install -e --id OpenJS.NodeJS.LTS",
					}),
					managerMethod("choco", source, "windows", "choco", []string{
						"choco install nodejs-lts -y",
					}),
					vendorMethod("node-official", source, []string{"linux", "windows", "darwin"}, nil,
						i18n.T("catalog.node.note.vendor")),
				},
			},
		},
	}
}
