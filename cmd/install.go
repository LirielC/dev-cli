package cmd

import (
	"fmt"

	"devcli/internal/catalog"
	"devcli/internal/i18n"
	"devcli/internal/install"
	"devcli/internal/platform"
	"devcli/internal/ui"
)

type installOptions struct {
	AutoConfirm bool
	DryRun      bool
}

func runInstall(args []string) error {
	options, positional := parseInstallArgs(args)

	var tool catalog.Tool
	var err error

	if len(positional) > 0 {
		var ok bool
		tool, ok = catalog.Get(positional[0])
		if !ok {
			return fmt.Errorf(i18n.T("cmd.install.tool_not_supported"), positional[0])
		}
	} else {
		tool, err = ui.SelectTool(catalog.SortedTools())
		if err != nil {
			return err
		}
	}

	var version catalog.Version
	if len(positional) > 1 {
		var ok bool
		version, ok = tool.FindVersion(positional[1])
		if !ok {
			return fmt.Errorf(i18n.T("cmd.install.version_not_supported"), positional[1], tool.DisplayName)
		}
	} else {
		version, err = ui.SelectVersion(tool)
		if err != nil {
			return err
		}
	}

	env, err := platform.Detect()
	if err != nil {
		return err
	}

	plan, err := install.BuildPlan(tool, version.ID, env)
	if err != nil {
		return err
	}

	ui.PrintPlan(plan, env)
	if len(plan.PathPlans) > 0 {
		fmt.Println(i18n.T("cmd.install.path_intro"))
		fmt.Println()
		for _, pathPlan := range plan.PathPlans {
			ui.PrintPathPlan(pathPlan)
		}
	}

	if options.DryRun {
		return nil
	}

	if !options.AutoConfirm {
		confirmed, err := ui.Confirm(i18n.T("cmd.install.confirm_run"))
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Println(i18n.T("cmd.install.cancelled"))
			return nil
		}
	}

	if err := install.Execute(plan, env); err != nil {
		return err
	}

	return maybeApplyPathPlans(plan)
}

func parseInstallArgs(args []string) (installOptions, []string) {
	options := installOptions{}
	positional := make([]string, 0, len(args))

	for _, arg := range args {
		switch arg {
		case "--yes", "-y":
			options.AutoConfirm = true
		case "--dry-run":
			options.DryRun = true
		default:
			positional = append(positional, arg)
		}
	}

	return options, positional
}

func maybeApplyPathPlans(plan install.Plan) error {
	for _, pathPlan := range plan.PathPlans {
		if pathPlan.AlreadyConfigured {
			fmt.Printf(i18n.T("cmd.install.path_already"), pathPlan.Directory, pathPlan.ProfileFile)
			continue
		}

		ui.PrintPathPlan(pathPlan)
		confirmed, err := ui.Confirm(i18n.T("cmd.install.confirm_path"))
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Println(i18n.T("cmd.install.path_skipped"))
			continue
		}

		if err := install.ApplyPathPlan(pathPlan); err != nil {
			return err
		}

		fmt.Println(i18n.T("cmd.install.path_open_terminal"))
	}

	return nil
}
