package main

import (
	"fmt"
	"os"

	"query-web3/internal/cli"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "query-web3",
		Short: "QueryWeb3 CLI - Web3 Data Analysis Platform",
		Long:  `QueryWeb3 CLI is a command-line tool for managing Web3 data analysis platform`,
	}

	// Add subcommands
	rootCmd.AddCommand(cli.NewServerCommand())
	rootCmd.AddCommand(cli.NewMigrateCommand())
	rootCmd.AddCommand(cli.NewVersionCommand())

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
