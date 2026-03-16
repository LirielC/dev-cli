package catalog

import "devcli/internal/i18n"

func rustTool() Tool {
	source := Source{
		Name: "Rustup",
		URL:  "https://rustup.rs/",
	}

	return Tool{
		ID:          "rust",
		DisplayName: "Rust",
		Description: i18n.T("catalog.rust.description"),
		Aliases:     []string{"cargo", "rustup"},
		Versions: []Version{
			{
				ID:             "stable",
				Label:          i18n.T("catalog.rust.label.stable"),
				Default:        true,
				OfficialSource: source,
				InstallMethods: []InstallMethod{
					vendorMethod("rustup-unix", source, []string{"linux", "darwin"}, []string{
						"curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y",
					}),
					managerMethod("winget", source, "windows", "winget", []string{
						"winget install -e --id Rustlang.Rustup",
					}),
					managerMethod("choco", source, "windows", "choco", []string{
						"choco install rustup.install -y",
					}),
					vendorMethod("rustup-official", source, []string{"windows"}, nil,
						i18n.T("catalog.rust.note.vendor")),
				},
				PathSuggestions: []PathSuggestion{
					pathSuggestion(
						"cargo-bin",
						[]string{"linux", "darwin"},
						[]string{"rustup-unix"},
						"$HOME/.cargo/bin",
						i18n.T("catalog.rust.path.cargo"),
					),
				},
			},
		},
	}
}
