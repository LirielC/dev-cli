package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"devcli/internal/i18n"
	"devcli/internal/platform"
)

func Execute(plan Plan, env platform.Environment) error {
	if len(plan.Commands) == 0 {
		return fmt.Errorf(i18n.T("executor.no_commands"), plan.Tool.DisplayName, plan.Version.Label, plan.SourceURL)
	}

	fmt.Printf(i18n.T("executor.start"), plan.Tool.DisplayName, plan.Version.Label)

	for index, command := range plan.Commands {
		fmt.Printf(i18n.T("executor.command_step"), index+1, len(plan.Commands), command)
		if err := runCommand(command, env.OS); err != nil {
			return fmt.Errorf(i18n.T("executor.command_failed"), command, err)
		}
	}

	fmt.Println(i18n.T("executor.done"))
	return nil
}

func ApplyPathPlan(pathPlan PathPlan) error {
	if pathPlan.AlreadyConfigured {
		fmt.Printf(i18n.T("executor.path_already"), pathPlan.Directory, pathPlan.ProfileFile)
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(pathPlan.ProfileFile), 0o755); err != nil {
		return fmt.Errorf(i18n.T("executor.profile_prepare_error"), err)
	}

	file, err := os.OpenFile(pathPlan.ProfileFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf(i18n.T("executor.profile_open_error"), pathPlan.ProfileFile, err)
	}
	defer file.Close()

	if _, err := file.WriteString(buildProfileAppend(pathPlan.Line)); err != nil {
		return fmt.Errorf(i18n.T("executor.path_write_error"), err)
	}

	fmt.Printf(i18n.T("executor.path_updated"), pathPlan.ProfileFile)
	return nil
}

func runCommand(command string, osName string) error {
	var cmd *exec.Cmd

	if osName == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func buildProfileAppend(line string) string {
	if strings.HasSuffix(line, "\n") {
		return line
	}

	return "\n" + line + "\n"
}
