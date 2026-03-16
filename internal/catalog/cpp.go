package catalog

import "devcli/internal/i18n"

func cppTool() Tool {
	source := Source{
		Name: i18n.T("catalog.cpp.source_name"),
		URL:  "https://gcc.gnu.org/",
	}

	return Tool{
		ID:          "cpp",
		DisplayName: "C/C++ Toolchain",
		Description: i18n.T("catalog.cpp.description"),
		Aliases:     []string{"c", "c++", "gcc", "g++", "clang"},
		Versions: []Version{
			{
				ID:             "recommended",
				Label:          i18n.T("catalog.cpp.label.recommended"),
				Default:        true,
				OfficialSource: source,
				InstallMethods: []InstallMethod{
					managerMethod("apt", source, "linux", "apt", []string{
						"sudo apt-get update",
						"sudo apt-get install -y build-essential clang",
					}),
					managerMethod("dnf", source, "linux", "dnf", []string{
						"sudo dnf groupinstall -y 'Development Tools'",
						"sudo dnf install -y clang",
					}),
					managerMethod("pacman", source, "linux", "pacman", []string{
						"sudo pacman -Sy --needed base-devel clang",
					}),
					managerMethod("brew", source, "darwin", "brew", []string{
						"brew install llvm gcc",
					}, i18n.T("catalog.cpp.note.macos")),
					managerMethod("winget", source, "windows", "winget", []string{
						"winget install -e --id LLVM.LLVM",
						"winget install -e --id MSYS2.MSYS2",
					}, i18n.T("catalog.cpp.note.windows")),
					managerMethod("choco", source, "windows", "choco", []string{
						"choco install llvm mingw -y",
					}),
				},
			},
		},
	}
}
