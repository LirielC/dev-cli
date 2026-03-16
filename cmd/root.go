package cmd

import (
	"fmt"
	"os"
	"strings"

	"devcli/internal/catalog"
	"devcli/internal/i18n"
	"devcli/internal/ui"
)

func Execute() error {
	printBanner()

	args := os.Args[1:]
	if len(args) == 0 {
		return runMainMenu()
	}

	switch args[0] {
	case "install":
		return runInstall(args[1:])
	case "list":
		printToolList()
		return nil
	case "help", "-h", "--help":
		printHelp()
		return nil
	default:
		return fmt.Errorf(i18n.T("cmd.unknown_command"), args[0])
	}
}

func printBanner() {
	fmt.Println("██████╗ ███████╗██╗   ██╗ ██████╗██╗     ██╗")
	fmt.Println("██╔══██╗██╔════╝██║   ██║██╔════╝██║     ██║")
	fmt.Println("██║  ██║█████╗  ██║   ██║██║     ██║     ██║")
	fmt.Println("██║  ██║██╔══╝  ╚██╗ ██╔╝██║     ██║     ██║")
	fmt.Println("██████╔╝███████╗ ╚████╔╝ ╚██████╗███████╗██║")
	fmt.Println("╚═════╝ ╚══════╝  ╚═══╝   ╚═════╝╚══════╝╚═╝")
	fmt.Println()
}

func printHelp() {
	fmt.Println(i18n.T("cmd.help.title"))
	fmt.Println()
	fmt.Println(i18n.T("cmd.help.usage"))
	fmt.Println("  devcli")
	fmt.Println("  devcli list")
	fmt.Println(i18n.T("cmd.help.install_usage"))
	fmt.Println()
	fmt.Println(i18n.T("cmd.help.examples"))
	fmt.Println("  devcli")
	fmt.Println("  devcli list")
	fmt.Println("  devcli install java")
	fmt.Println("  devcli install java 21")
	fmt.Println("  devcli install node lts --dry-run")
	fmt.Println()
	fmt.Println(i18n.T("cmd.help.supported_tools"))
	printToolList()
}

func printToolList() {
	tools := catalog.SortedTools()
	for _, tool := range tools {
		aliases := ""
		if len(tool.Aliases) > 0 {
			aliases = fmt.Sprintf(i18n.T("cmd.list.aliases"), strings.Join(tool.Aliases, ", "))
		}

		defaultVersion := tool.DefaultVersion()
		fmt.Printf(i18n.T("cmd.list.default"), tool.DisplayName, tool.ID, defaultVersion.Label, aliases)
	}
}

func runMainMenu() error {
	for {
		option, err := ui.SelectOption(i18n.T("cmd.menu.title"), i18n.T("cmd.menu.prompt"), []ui.Option{
			{
				ID:          "install",
				Label:       i18n.T("cmd.menu.install.label"),
				Description: i18n.T("cmd.menu.install.description"),
			},
			{
				ID:          "list",
				Label:       i18n.T("cmd.menu.list.label"),
				Description: i18n.T("cmd.menu.list.description"),
			},
			{
				ID:          "help",
				Label:       i18n.T("cmd.menu.help.label"),
				Description: i18n.T("cmd.menu.help.description"),
			},
			{
				ID:          "exit",
				Label:       i18n.T("cmd.menu.exit.label"),
				Description: i18n.T("cmd.menu.exit.description"),
			},
		}, 0)
		if err != nil {
			return err
		}

		switch option.ID {
		case "install":
			return runInstall(nil)
		case "list":
			printToolList()
			fmt.Println()
		case "help":
			printHelp()
			fmt.Println()
		case "exit":
			fmt.Println(i18n.T("cmd.menu.exit.message"))
			return nil
		}
	}
}
