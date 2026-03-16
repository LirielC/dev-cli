package main

import (
	"fmt"
	"os"

	"devcli/cmd"
	"devcli/internal/i18n"
)

func main() {
	i18n.Init()

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("main.error_prefix"), err)
		os.Exit(1)
	}
}
