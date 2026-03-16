package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"devcli/internal/catalog"
	"devcli/internal/i18n"
	"devcli/internal/install"
	"devcli/internal/platform"
)

type Option struct {
	ID          string
	Label       string
	Description string
}

var stdinReader = bufio.NewReader(os.Stdin)

func SelectTool(tools []catalog.Tool) (catalog.Tool, error) {
	options := make([]Option, 0, len(tools))
	for index, tool := range tools {
		description := tool.Description
		if len(tool.Aliases) > 0 {
			description = fmt.Sprintf(i18n.T("ui.option.aliases"), description, strings.Join(tool.Aliases, ", "))
		}

		options = append(options, Option{
			ID:          strconv.Itoa(index),
			Label:       fmt.Sprintf("%s (%s)", tool.DisplayName, tool.ID),
			Description: description,
		})
	}

	selectedIndex, err := selectOptionIndex(i18n.T("ui.tools.title"), i18n.T("ui.tools.prompt"), options, 0)
	if err != nil {
		return catalog.Tool{}, err
	}

	return tools[selectedIndex], nil
}

func SelectVersion(tool catalog.Tool) (catalog.Version, error) {
	defaultVersion := tool.DefaultVersion()
	defaultIndex := 0
	options := make([]Option, 0, len(tool.Versions))

	for index, version := range tool.Versions {
		if version.ID == defaultVersion.ID {
			defaultIndex = index
		}

		description := version.OfficialSource.Name
		if version.ID == defaultVersion.ID {
			description += " | " + i18n.T("ui.option.default")
		}

		options = append(options, Option{
			ID:          version.ID,
			Label:       version.Label,
			Description: description,
		})
	}

	selectedIndex, err := selectOptionIndex(
		fmt.Sprintf(i18n.T("ui.versions.title"), tool.DisplayName),
		i18n.T("ui.versions.prompt"),
		options,
		defaultIndex,
	)
	if err != nil {
		return catalog.Version{}, err
	}

	return tool.Versions[selectedIndex], nil
}

func Confirm(message string) (bool, error) {
	fmt.Printf(i18n.T("ui.confirm.prompt"), message)

	input, err := stdinReader.ReadString('\n')
	if err != nil {
		return false, err
	}

	switch strings.ToLower(strings.TrimSpace(input)) {
	case "y", "yes", "s", "sim":
		return true, nil
	default:
		return false, nil
	}
}

func PrintPlan(plan install.Plan, env platform.Environment) {
	fmt.Println()
	fmt.Println(i18n.T("ui.plan.title"))
	fmt.Println("-------------------")
	fmt.Printf(i18n.T("ui.plan.tool"), plan.Tool.DisplayName)
	fmt.Printf(i18n.T("ui.plan.version"), plan.Version.Label)
	fmt.Printf(i18n.T("ui.plan.system"), env.OS, env.Arch)
	if env.Distro != "" {
		fmt.Printf(i18n.T("ui.plan.distro"), env.Distro)
	}
	if plan.SupportTarget != "" {
		fmt.Printf(i18n.T("ui.plan.matrix"), plan.SupportTarget)
	}
	if plan.SupportLevel != "" {
		fmt.Printf(i18n.T("ui.plan.support"), supportLevelLabel(plan.SupportLevel))
	}
	fmt.Printf(i18n.T("ui.plan.strategy"), plan.Strategy)
	if plan.Manager != "" {
		fmt.Printf(i18n.T("ui.plan.manager"), plan.Manager)
	}
	fmt.Printf(i18n.T("ui.plan.origin"), plan.Method.Source.Name)
	fmt.Printf(i18n.T("ui.plan.source"), plan.SourceURL)

	if len(plan.Method.Notes) > 0 {
		fmt.Println(i18n.T("ui.plan.notes"))
		for _, note := range plan.Method.Notes {
			fmt.Printf("  - %s\n", note)
		}
	}

	if len(plan.Warnings) > 0 {
		fmt.Println(i18n.T("ui.plan.warnings"))
		for _, warning := range plan.Warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}

	fmt.Println(i18n.T("ui.plan.commands"))
	if len(plan.Commands) == 0 {
		fmt.Println(i18n.T("ui.plan.no_commands"))
	} else {
		for _, command := range plan.Commands {
			fmt.Printf("  - %s\n", command)
		}
	}
	fmt.Println()
}

func PrintPathPlan(pathPlan install.PathPlan) {
	fmt.Println(i18n.T("ui.path.title"))
	fmt.Println("----------------")
	fmt.Printf(i18n.T("ui.path.directory"), pathPlan.Directory)
	fmt.Printf(i18n.T("ui.path.file"), pathPlan.ProfileFile)
	fmt.Printf(i18n.T("ui.path.line"), pathPlan.Line)
	if pathPlan.Message != "" {
		fmt.Printf(i18n.T("ui.path.reason"), pathPlan.Message)
	}
	if pathPlan.AlreadyConfigured {
		fmt.Printf(i18n.T("ui.path.status"), i18n.T("ui.path.status.already"))
	} else {
		fmt.Printf(i18n.T("ui.path.status"), i18n.T("ui.path.status.pending"))
	}
	fmt.Println()
}

func SelectOption(title string, prompt string, options []Option, defaultIndex int) (Option, error) {
	selectedIndex, err := selectOptionIndex(title, prompt, options, defaultIndex)
	if err != nil {
		return Option{}, err
	}

	return options[selectedIndex], nil
}

func promptIndex(message string, max int) (int, error) {
	fmt.Printf("%s [1-%d]: ", message, max)

	input, err := stdinReader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	choice, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil || choice < 1 || choice > max {
		return 0, fmt.Errorf(i18n.T("ui.choice.invalid"))
	}

	return choice - 1, nil
}

func selectOptionIndex(title string, prompt string, options []Option, defaultIndex int) (int, error) {
	if title != "" {
		fmt.Println(title)
	}

	for index, option := range options {
		line := fmt.Sprintf("  %d. %s", index+1, option.Label)
		if index == defaultIndex {
			line += " [" + i18n.T("ui.option.default") + "]"
		}
		fmt.Println(line)
		if option.Description != "" {
			fmt.Printf("     %s\n", option.Description)
		}
	}

	return promptIndexWithDefault(prompt, len(options), defaultIndex)
}

func promptIndexWithDefault(message string, max int, defaultIndex int) (int, error) {
	fmt.Printf("%s [1-%d] (Enter=%d): ", message, max, defaultIndex+1)

	input, err := stdinReader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return defaultIndex, nil
	}

	choice, err := strconv.Atoi(trimmed)
	if err != nil || choice < 1 || choice > max {
		return 0, fmt.Errorf(i18n.T("ui.choice.invalid"))
	}

	return choice - 1, nil
}

func supportLevelLabel(level string) string {
	switch level {
	case "official":
		return i18n.T("ui.support.official")
	case "best_effort":
		return i18n.T("ui.support.best_effort")
	default:
		return i18n.T("ui.support.unsupported")
	}
}
