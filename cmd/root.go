package cmd

import (
	"Listo/database"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "listo",
	Short: "Listo is a CLI task manager",
	Long:  `Listo is a lightweight CLI task manager that helps you easily add, organize, and manage your tasks directly from the command line `,
	Run: func(cmd *cobra.Command, arg []string) {

	},
}

func Execute() {
	// Initialize the database
	database.InitDB()
	defer database.DB.Close() // close gracefully when program ends

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error while executing Zero '%s'\n", err)
	}
}
