/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// version is overridden at build time with
// -X portsmith/cmd.version=$(git describe --tags --always)
var version = "dev"

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "portsmith",
	Short: "Port a codebase between frameworks with minimal friction",
	Long: `portsmith reads a project and generates the files needed to move it
between frameworks and module layouts.

Example:
  portsmith detect ./my-app
  portsmith analyze ./my-app`,
	Version: version,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
