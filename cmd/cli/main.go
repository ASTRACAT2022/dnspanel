package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "docklet",
	Short: "Docklet CLI",
	Long:  `Docklet CLI to manage your distributed Docker infrastructure.`,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of Docklet",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Docklet CLI v0.1.0")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
