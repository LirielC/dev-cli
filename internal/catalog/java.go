package catalog

import "devcli/internal/i18n"

func javaTool() Tool {
	return Tool{
		ID:          "java",
		DisplayName: "Java",
		Description: i18n.T("catalog.java.description"),
		Aliases:     []string{"jdk", "openjdk", "temurin"},
		Versions: []Version{
			javaVersion("8", i18n.T("catalog.java.label.8"), false, "https://adoptium.net/temurin/releases/?version=8"),
			javaVersion("17", i18n.T("catalog.java.label.17"), false, "https://adoptium.net/temurin/releases/?version=17"),
			javaVersion("21", i18n.T("catalog.java.label.21"), true, "https://adoptium.net/temurin/releases/?version=21"),
			javaVersion("25", i18n.T("catalog.java.label.25"), false, "https://adoptium.net/temurin/releases/?version=25"),
		},
	}
}

func javaVersion(id string, label string, defaultVersion bool, officialURL string) Version {
	source := Source{
		Name: "Adoptium Temurin",
		URL:  officialURL,
	}

	return Version{
		ID:             id,
		Label:          label,
		Default:        defaultVersion,
		OfficialSource: source,
		InstallMethods: []InstallMethod{
			managerMethod("apt", source, "linux", "apt", []string{
				"sudo apt-get update",
				"sudo apt-get install -y openjdk-" + id + "-jdk",
			}, i18n.T("catalog.java.note.apt")),
			managerMethod("dnf", source, "linux", "dnf", []string{
				"sudo dnf install -y " + javaDNFPackage(id),
			}),
			managerMethod("pacman", source, "linux", "pacman", []string{
				"sudo pacman -Sy --needed jdk" + id + "-openjdk",
			}),
			managerMethod("brew", source, "darwin", "brew", []string{
				"brew install --cask temurin" + id,
			}),
			managerMethod("winget", source, "windows", "winget", []string{
				"winget install -e --id EclipseAdoptium.Temurin." + id + ".JDK",
			}),
			managerMethod("choco", source, "windows", "choco", []string{
				"choco install temurin" + id + "jdk -y",
			}, i18n.T("catalog.java.note.choco")),
			vendorMethod("temurin-download", source, []string{"linux", "windows", "darwin"}, nil,
				i18n.T("catalog.java.note.vendor")),
		},
	}
}

func javaDNFPackage(id string) string {
	if id == "8" {
		return "java-1.8.0-openjdk-devel"
	}

	return "java-" + id + "-openjdk-devel"
}
