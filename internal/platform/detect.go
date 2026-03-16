package platform

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"devcli/internal/i18n"
)

type Environment struct {
	OS                string
	Arch              string
	HomeDir           string
	Shell             string
	ShellName         string
	Distro            string
	SupportTarget     string
	SupportLevel      string
	SupportNotes      []string
	AvailableManagers []string
	PreferredManagers []string
}

func Detect() (Environment, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = ""
	}

	shell := os.Getenv("SHELL")
	env := Environment{
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		HomeDir:   homeDir,
		Shell:     shell,
		ShellName: strings.TrimSpace(filepath.Base(shell)),
	}

	if env.OS == "linux" {
		env.Distro = detectLinuxDistro()
	}

	env.AvailableManagers = detectManagers(env.OS)
	env.PreferredManagers = preferredManagers(env)
	classifySupport(&env)

	return env, nil
}

func detectManagers(osName string) []string {
	type managerProbe struct {
		Name    string
		Command string
	}

	probesByOS := map[string][]managerProbe{
		"linux": {
			{Name: "apt", Command: "apt-get"},
			{Name: "dnf", Command: "dnf"},
			{Name: "pacman", Command: "pacman"},
		},
		"darwin": {
			{Name: "brew", Command: "brew"},
		},
		"windows": {
			{Name: "winget", Command: "winget"},
			{Name: "choco", Command: "choco"},
			{Name: "scoop", Command: "scoop"},
		},
	}

	probes := probesByOS[osName]
	result := make([]string, 0, len(probes))
	for _, probe := range probes {
		if _, err := exec.LookPath(probe.Command); err == nil {
			result = append(result, probe.Name)
		}
	}

	return result
}

func preferredManagers(env Environment) []string {
	preferred := make([]string, 0, len(env.AvailableManagers))

	switch env.OS {
	case "linux":
		switch env.Distro {
		case "ubuntu", "debian", "linuxmint", "pop":
			preferred = append(preferred, "apt")
		case "fedora", "rhel", "centos", "rocky", "almalinux":
			preferred = append(preferred, "dnf")
		case "arch", "manjaro", "endeavouros":
			preferred = append(preferred, "pacman")
		}
	case "darwin":
		preferred = append(preferred, "brew")
	case "windows":
		preferred = append(preferred, "winget", "choco", "scoop")
	}

	for _, manager := range env.AvailableManagers {
		if !contains(preferred, manager) {
			preferred = append(preferred, manager)
		}
	}

	return preferred
}

func detectLinuxDistro() string {
	file, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "ID=") {
			continue
		}

		return strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
	}

	return ""
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}

	return false
}

func classifySupport(env *Environment) {
	env.SupportLevel = "unsupported"
	env.SupportTarget = "fora do escopo oficial do MVP"

	switch env.OS {
	case "linux":
		switch env.Distro {
		case "ubuntu", "debian", "linuxmint", "pop":
			env.SupportLevel = "official"
			env.SupportTarget = i18n.T("platform.target.apt")
		case "fedora", "rhel", "centos", "rocky", "almalinux":
			env.SupportLevel = "official"
			env.SupportTarget = i18n.T("platform.target.dnf")
		case "arch", "manjaro", "endeavouros":
			env.SupportLevel = "official"
			env.SupportTarget = i18n.T("platform.target.pacman")
		default:
			env.SupportNotes = append(env.SupportNotes, i18n.T("platform.note.unknown_linux"))
			if len(env.AvailableManagers) > 0 {
				env.SupportLevel = "best_effort"
				env.SupportTarget = i18n.T("platform.target.best_effort_linux")
				env.SupportNotes = append(env.SupportNotes, i18n.T("platform.note.best_effort_linux"))
			}
		}
	case "windows":
		env.SupportLevel = "official"
		env.SupportTarget = i18n.T("platform.target.windows")
		if !contains(env.AvailableManagers, "winget") && contains(env.AvailableManagers, "choco") {
			env.SupportNotes = append(env.SupportNotes, i18n.T("platform.note.windows_choco"))
		}
	case "darwin":
		env.SupportLevel = "best_effort"
		env.SupportTarget = i18n.T("platform.target.macos")
		env.SupportNotes = append(env.SupportNotes, i18n.T("platform.note.macos"))
	default:
		env.SupportNotes = append(env.SupportNotes, i18n.T("platform.note.unsupported"))
	}
}
