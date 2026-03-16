package i18n

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const (
	LangEnglish = "en"
	LangPTBR    = "pt-BR"
)

var currentLanguage = LangEnglish

var messages = map[string]map[string]string{
	LangEnglish: {
		"main.error_prefix":                 "error:",
		"cmd.unknown_command":               "unknown command %q",
		"cmd.help.title":                    "DEVCLI",
		"cmd.help.usage":                    "Usage:",
		"cmd.help.examples":                 "Examples:",
		"cmd.help.supported_tools":          "Supported tools:",
		"cmd.help.install_usage":            "  devcli install <tool> [version] [--yes] [--dry-run]",
		"cmd.list.aliases":                  " | aliases: %s",
		"cmd.list.default":                  "  - %s (%s) | default: %s%s\n",
		"cmd.menu.title":                    "Main menu",
		"cmd.menu.prompt":                   "Choose an action",
		"cmd.menu.install.label":            "Install tool",
		"cmd.menu.install.description":      "Open the guided flow to choose a tool and version.",
		"cmd.menu.list.label":               "List catalog",
		"cmd.menu.list.description":         "Show all tools currently supported.",
		"cmd.menu.help.label":               "View help",
		"cmd.menu.help.description":         "Display commands and usage examples for DEVCLI.",
		"cmd.menu.exit.label":               "Exit",
		"cmd.menu.exit.description":         "Close DEVCLI without executing any action.",
		"cmd.menu.exit.message":             "Exiting DEVCLI.",
		"cmd.install.tool_not_supported":    "tool %q is not supported; use `devcli list` to see the options",
		"cmd.install.version_not_supported": "version %q is not supported for %s",
		"cmd.install.path_intro":            "After installation, DEVCLI can also update the user PATH for this tool.",
		"cmd.install.confirm_run":           "Do you want to execute the commands now?",
		"cmd.install.cancelled":             "Installation cancelled.",
		"cmd.install.path_already":          "PATH already configured for %s in %s\n",
		"cmd.install.confirm_path":          "Do you want to apply this PATH change now?",
		"cmd.install.path_skipped":          "PATH change skipped.",
		"cmd.install.path_open_terminal":    "Open a new terminal to use the updated PATH.",
		"ui.tools.title":                    "Available tools",
		"ui.tools.prompt":                   "Choose a tool",
		"ui.versions.title":                 "Available versions for %s",
		"ui.versions.prompt":                "Choose a version",
		"ui.option.default":                 "default",
		"ui.option.aliases":                 "%s | aliases: %s",
		"ui.confirm.prompt":                 "%s [y/N]: ",
		"ui.plan.title":                     "Installation plan",
		"ui.plan.tool":                      "Tool       : %s\n",
		"ui.plan.version":                   "Version    : %s\n",
		"ui.plan.system":                    "System     : %s/%s\n",
		"ui.plan.distro":                    "Distro     : %s\n",
		"ui.plan.matrix":                    "MVP target : %s\n",
		"ui.plan.support":                   "Support    : %s\n",
		"ui.plan.strategy":                  "Strategy   : %s\n",
		"ui.plan.manager":                   "Manager    : %s\n",
		"ui.plan.origin":                    "Origin     : %s\n",
		"ui.plan.source":                    "Source     : %s\n",
		"ui.plan.notes":                     "Notes:",
		"ui.plan.warnings":                  "Warnings:",
		"ui.plan.commands":                  "Commands:",
		"ui.plan.no_commands":               "  - No automated commands are available for this option.",
		"ui.path.title":                     "PATH suggestion",
		"ui.path.directory":                 "Directory  : %s\n",
		"ui.path.file":                      "File       : %s\n",
		"ui.path.line":                      "Line       : %s\n",
		"ui.path.reason":                    "Reason     : %s\n",
		"ui.path.status":                    "Status     : %s\n",
		"ui.path.status.already":            "Already configured",
		"ui.path.status.pending":            "Pending application",
		"ui.choice.invalid":                 "invalid choice",
		"ui.support.official":               "official",
		"ui.support.best_effort":            "best effort",
		"ui.support.unsupported":            "outside the official scope",
		"platform.target.apt":               "Ubuntu/Debian-like via apt",
		"platform.target.dnf":               "Fedora/RHEL-like via dnf",
		"platform.target.pacman":            "Arch-based via pacman",
		"platform.target.windows":           "Windows 10/11 via winget with choco fallback",
		"platform.target.best_effort_linux": "Linux with best effort support",
		"platform.target.macos":             "macOS outside the official MVP target",
		"platform.target.unsupported":       "outside the official MVP scope",
		"platform.note.unknown_linux":       "This Linux distribution is not part of the official MVP matrix.",
		"platform.note.best_effort_linux":   "DEVCLI will try to use the detected package manager, but without an official compatibility guarantee.",
		"platform.note.windows_choco":       "winget was not detected; DEVCLI will prioritize choco when a compatible package exists.",
		"platform.note.macos":               "The official MVP target is Linux and Windows 10/11; macOS remains best effort.",
		"platform.note.unsupported":         "This platform is not yet part of the official MVP support matrix.",
		"planner.version_not_supported":     "version %q is not supported for %s",
		"planner.no_method":                 "no installation method is available for %s on %s",
		"planner.path_unsupported":          "automatic PATH update is not supported yet for %s",
		"planner.warning.windows_vendor":    "On Windows, the official fallback may require downloading and running the installer manually.",
		"planner.warning.best_effort_linux": "The commands were adapted to the detected package manager, but this distribution is not part of the official MVP matrix.",
		"executor.no_commands":              "there are no automated commands for %s (%s); check the official source at %s",
		"executor.start":                    "Starting installation of %s (%s)\n",
		"executor.command_step":             "[%d/%d] %s\n",
		"executor.command_failed":           "failed to execute %q: %w",
		"executor.done":                     "Installation completed.",
		"executor.path_already":             "PATH already contains %s in %s\n",
		"executor.profile_prepare_error":    "could not prepare the profile directory: %w",
		"executor.profile_open_error":       "could not open %s: %w",
		"executor.path_write_error":         "could not persist the PATH entry: %w",
		"executor.path_updated":             "PATH updated in %s\n",
		"catalog.java.description":          "JDK with a selection of popular versions for development.",
		"catalog.java.label.8":              "8 (Java 8)",
		"catalog.java.label.17":             "17 LTS",
		"catalog.java.label.21":             "21 LTS",
		"catalog.java.label.25":             "25",
		"catalog.java.note.apt":             "On Linux via apt, exact availability depends on the distribution and configured repositories.",
		"catalog.java.note.choco":           "On Windows, the Chocolatey package may vary according to the version published by the vendor.",
		"catalog.java.note.vendor":          "Official fallback: manually download the Temurin installer for your platform when the native package is unavailable.",
		"catalog.go.description":            "Go language with focus on the current stable version.",
		"catalog.go.label.stable":           "Stable",
		"catalog.go.label.previous":         "Previous stable",
		"catalog.go.note.pkg":               "Package managers may provide a version slightly different from the latest release on the official site.",
		"catalog.go.note.vendor":            "Official fallback: use the official installer or archive from https://go.dev/dl/ when the native package is unavailable.",
		"catalog.go.note.previous":          "The previous stable release requires manually selecting the correct installer at https://go.dev/dl/ for your system.",
		"catalog.go.path.vendor":            "Official Go installations outside the package manager usually require `/usr/local/go/bin` in PATH.",
		"catalog.go.path.previous":          "Manual Go installations often require `/usr/local/go/bin` in PATH to expose the `go` command in new terminals.",
		"catalog.rust.description":          "Rust toolchain installed preferably via the official rustup.",
		"catalog.rust.label.stable":         "Stable",
		"catalog.rust.note.vendor":          "Official fallback: download and run the rustup installer at https://rustup.rs/ if winget and choco are unavailable.",
		"catalog.rust.path.cargo":           "When Rust is installed via rustup, the Cargo directory must be in PATH to expose `cargo` and `rustc` in new terminals.",
		"catalog.node.description":          "Node.js runtime focused on the current LTS for safer everyday use.",
		"catalog.node.label.lts":            "Current LTS",
		"catalog.node.note.pacman":          "On pacman, the installed version follows the package maintained by the distribution.",
		"catalog.node.note.vendor":          "Official fallback: use the official Node.js LTS installer when the native package or trusted repository is unavailable.",
		"catalog.cpp.description":           "Base compilers and utilities for C and C++ development.",
		"catalog.cpp.source_name":           "Official system toolchains",
		"catalog.cpp.label.recommended":     "Recommended toolchain",
		"catalog.cpp.note.macos":            "On macOS, you may also need to install Apple's Command Line Tools.",
		"catalog.cpp.note.windows":          "GCC can be installed later from inside MSYS2 if needed.",
	},
	LangPTBR: {
		"main.error_prefix":                 "erro:",
		"cmd.unknown_command":               "comando desconhecido %q",
		"cmd.help.title":                    "DEVCLI",
		"cmd.help.usage":                    "Uso:",
		"cmd.help.examples":                 "Exemplos:",
		"cmd.help.supported_tools":          "Ferramentas suportadas:",
		"cmd.help.install_usage":            "  devcli install <ferramenta> [versao] [--yes] [--dry-run]",
		"cmd.list.aliases":                  " | aliases: %s",
		"cmd.list.default":                  "  - %s (%s) | padrao: %s%s\n",
		"cmd.menu.title":                    "Menu principal",
		"cmd.menu.prompt":                   "Escolha uma acao",
		"cmd.menu.install.label":            "Instalar ferramenta",
		"cmd.menu.install.description":      "Abrir o fluxo guiado para escolher ferramenta e versao.",
		"cmd.menu.list.label":               "Listar catalogo",
		"cmd.menu.list.description":         "Mostrar todas as ferramentas atualmente suportadas.",
		"cmd.menu.help.label":               "Ver ajuda",
		"cmd.menu.help.description":         "Exibir comandos e exemplos de uso da DEVCLI.",
		"cmd.menu.exit.label":               "Sair",
		"cmd.menu.exit.description":         "Encerrar a DEVCLI sem executar nenhuma acao.",
		"cmd.menu.exit.message":             "Saindo da DEVCLI.",
		"cmd.install.tool_not_supported":    "ferramenta %q nao suportada; use `devcli list` para ver as opcoes",
		"cmd.install.version_not_supported": "versao %q nao suportada para %s",
		"cmd.install.path_intro":            "Apos a instalacao, a DEVCLI tambem pode ajustar o PATH do usuario para esta ferramenta.",
		"cmd.install.confirm_run":           "Deseja executar os comandos agora?",
		"cmd.install.cancelled":             "Instalacao cancelada.",
		"cmd.install.path_already":          "PATH ja configurado para %s em %s\n",
		"cmd.install.confirm_path":          "Deseja aplicar essa alteracao de PATH agora?",
		"cmd.install.path_skipped":          "Alteracao de PATH ignorada.",
		"cmd.install.path_open_terminal":    "Abra um novo terminal para usar o PATH atualizado.",
		"ui.tools.title":                    "Ferramentas disponiveis",
		"ui.tools.prompt":                   "Escolha uma ferramenta",
		"ui.versions.title":                 "Versoes disponiveis para %s",
		"ui.versions.prompt":                "Escolha uma versao",
		"ui.option.default":                 "padrao",
		"ui.option.aliases":                 "%s | aliases: %s",
		"ui.confirm.prompt":                 "%s [y/N]: ",
		"ui.plan.title":                     "Plano de instalacao",
		"ui.plan.tool":                      "Ferramenta : %s\n",
		"ui.plan.version":                   "Versao     : %s\n",
		"ui.plan.system":                    "Sistema    : %s/%s\n",
		"ui.plan.distro":                    "Distro     : %s\n",
		"ui.plan.matrix":                    "Matriz MVP : %s\n",
		"ui.plan.support":                   "Suporte    : %s\n",
		"ui.plan.strategy":                  "Estrategia : %s\n",
		"ui.plan.manager":                   "Gerenciador: %s\n",
		"ui.plan.origin":                    "Origem     : %s\n",
		"ui.plan.source":                    "Fonte      : %s\n",
		"ui.plan.notes":                     "Observacoes:",
		"ui.plan.warnings":                  "Avisos:",
		"ui.plan.commands":                  "Comandos:",
		"ui.plan.no_commands":               "  - Nenhum comando automatico disponivel para esta opcao.",
		"ui.path.title":                     "Sugestao de PATH",
		"ui.path.directory":                 "Diretorio : %s\n",
		"ui.path.file":                      "Arquivo   : %s\n",
		"ui.path.line":                      "Linha     : %s\n",
		"ui.path.reason":                    "Motivo    : %s\n",
		"ui.path.status":                    "Status    : %s\n",
		"ui.path.status.already":            "Ja configurado",
		"ui.path.status.pending":            "Pendente de aplicacao",
		"ui.choice.invalid":                 "escolha invalida",
		"ui.support.official":               "oficial",
		"ui.support.best_effort":            "best effort",
		"ui.support.unsupported":            "fora do escopo oficial",
		"platform.target.apt":               "Ubuntu/Debian-like via apt",
		"platform.target.dnf":               "Fedora/RHEL-like via dnf",
		"platform.target.pacman":            "Arch-based via pacman",
		"platform.target.windows":           "Windows 10/11 via winget com fallback choco",
		"platform.target.best_effort_linux": "Linux com suporte best effort",
		"platform.target.macos":             "macOS fora do alvo oficial do MVP",
		"platform.target.unsupported":       "fora do escopo oficial do MVP",
		"platform.note.unknown_linux":       "Esta distribuicao Linux nao faz parte da matriz oficial do MVP.",
		"platform.note.best_effort_linux":   "A DEVCLI tentara usar o gerenciador detectado, mas sem garantia oficial de compatibilidade.",
		"platform.note.windows_choco":       "winget nao foi detectado; a DEVCLI priorizara choco quando houver pacote compativel.",
		"platform.note.macos":               "O foco oficial do MVP e Linux e Windows 10/11; macOS permanece como suporte best effort.",
		"platform.note.unsupported":         "Esta plataforma ainda nao faz parte da matriz oficial de suporte do MVP.",
		"planner.version_not_supported":     "versao %q nao suportada para %s",
		"planner.no_method":                 "nenhum metodo de instalacao disponivel para %s em %s",
		"planner.path_unsupported":          "atualizacao automatica de PATH ainda nao suportada para %s",
		"planner.warning.windows_vendor":    "No Windows, o fallback oficial pode exigir baixar e executar o instalador manualmente.",
		"planner.warning.best_effort_linux": "Os comandos foram adaptados ao gerenciador detectado, mas esta distribuicao nao faz parte da matriz oficial do MVP.",
		"executor.no_commands":              "nao ha comandos automatizados para %s (%s); consulte a fonte oficial em %s",
		"executor.start":                    "Iniciando instalacao de %s (%s)\n",
		"executor.command_step":             "[%d/%d] %s\n",
		"executor.command_failed":           "falha ao executar %q: %w",
		"executor.done":                     "Instalacao concluida.",
		"executor.path_already":             "PATH ja contem a entrada %s em %s\n",
		"executor.profile_prepare_error":    "nao foi possivel preparar o diretorio do profile: %w",
		"executor.profile_open_error":       "nao foi possivel abrir %s: %w",
		"executor.path_write_error":         "nao foi possivel persistir a entrada de PATH: %w",
		"executor.path_updated":             "PATH atualizado em %s\n",
		"catalog.java.description":          "JDK com selecao de versoes populares para desenvolvimento.",
		"catalog.java.label.8":              "8 (Java 8)",
		"catalog.java.label.17":             "17 LTS",
		"catalog.java.label.21":             "21 LTS",
		"catalog.java.label.25":             "25",
		"catalog.java.note.apt":             "No Linux via apt a disponibilidade exata depende da distribuicao e dos repositorios configurados.",
		"catalog.java.note.choco":           "No Windows, o pacote Chocolatey pode variar de acordo com a versao publicada pelo fornecedor.",
		"catalog.java.note.vendor":          "Fallback oficial: baixe manualmente o instalador do Temurin para a sua plataforma quando o pacote nativo nao estiver disponivel.",
		"catalog.go.description":            "Linguagem Go com foco na versao estavel atual.",
		"catalog.go.label.stable":           "Stable",
		"catalog.go.label.previous":         "Stable anterior",
		"catalog.go.note.pkg":               "Gerenciadores de pacote podem entregar uma versao levemente diferente da release mais recente do site oficial.",
		"catalog.go.note.vendor":            "Fallback oficial: use o instalador ou arquivo oficial em https://go.dev/dl/ quando o pacote nativo nao estiver disponivel.",
		"catalog.go.note.previous":          "A release estavel anterior exige selecionar manualmente o instalador correto em https://go.dev/dl/ para o seu sistema.",
		"catalog.go.path.vendor":            "Instalacoes oficiais do Go fora do gerenciador de pacotes costumam exigir `/usr/local/go/bin` no PATH.",
		"catalog.go.path.previous":          "Instalacoes manuais do Go costumam exigir `/usr/local/go/bin` no PATH para liberar o comando `go` em novos terminais.",
		"catalog.rust.description":          "Toolchain Rust instalada preferencialmente via rustup oficial.",
		"catalog.rust.label.stable":         "Stable",
		"catalog.rust.note.vendor":          "Fallback oficial: baixe e execute o instalador do rustup em https://rustup.rs/ se winget e choco nao estiverem disponiveis.",
		"catalog.rust.path.cargo":           "Quando o Rust e instalado via rustup, o diretório do Cargo precisa estar no PATH para liberar `cargo` e `rustc` em novos terminais.",
		"catalog.node.description":          "Runtime Node.js com foco na LTS atual para uso seguro no dia a dia.",
		"catalog.node.label.lts":            "LTS atual",
		"catalog.node.note.pacman":          "No pacman a versao instalada acompanha o pacote empacotado pela distribuicao.",
		"catalog.node.note.vendor":          "Fallback oficial: use o instalador LTS oficial do Node.js quando o pacote nativo ou o repositorio confiavel nao estiver disponivel.",
		"catalog.cpp.description":           "Compiladores e utilitarios base para desenvolvimento em C e C++.",
		"catalog.cpp.source_name":           "Toolchains oficiais do sistema",
		"catalog.cpp.label.recommended":     "Toolchain recomendada",
		"catalog.cpp.note.macos":            "No macOS pode ser necessario instalar tambem o Command Line Tools da Apple.",
		"catalog.cpp.note.windows":          "O GCC pode ser instalado depois dentro do MSYS2, se necessario.",
	},
}

func Init() {
	currentLanguage = detectLanguage()
}

func Current() string {
	return currentLanguage
}

func T(key string, args ...any) string {
	languageTable := messages[currentLanguage]
	if value, ok := languageTable[key]; ok {
		if len(args) > 0 {
			return fmt.Sprintf(value, args...)
		}
		return value
	}

	value := messages[LangEnglish][key]
	if len(args) > 0 {
		return fmt.Sprintf(value, args...)
	}
	return value
}

func detectLanguage() string {
	if value := normalizeLanguage(os.Getenv("DEVCLI_LANG")); value != "" {
		return value
	}

	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "Language"} {
		if value := normalizeLanguage(os.Getenv(key)); value != "" {
			return value
		}
	}

	if runtime.GOOS == "windows" {
		if value := normalizeLanguage(detectWindowsLocale()); value != "" {
			return value
		}
	}

	return LangEnglish
}

func normalizeLanguage(value string) string {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if trimmed == "" {
		return ""
	}

	trimmed = strings.ReplaceAll(trimmed, "_", "-")
	if dot := strings.Index(trimmed, "."); dot >= 0 {
		trimmed = trimmed[:dot]
	}

	switch {
	case strings.HasPrefix(trimmed, "pt"):
		return LangPTBR
	case strings.HasPrefix(trimmed, "en"):
		return LangEnglish
	default:
		return LangEnglish
	}
}

func detectWindowsLocale() string {
	commands := [][]string{
		{"powershell", "-NoProfile", "-Command", "[System.Globalization.CultureInfo]::InstalledUICulture.Name"},
		{"powershell.exe", "-NoProfile", "-Command", "[System.Globalization.CultureInfo]::InstalledUICulture.Name"},
	}

	for _, command := range commands {
		if _, err := exec.LookPath(command[0]); err != nil {
			continue
		}

		output, err := exec.Command(command[0], command[1:]...).Output()
		if err == nil {
			return strings.TrimSpace(string(output))
		}
	}

	return ""
}
