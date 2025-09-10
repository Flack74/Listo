package cmd

import (
	"Listo/database"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	priority string
	due      string
)

var addCmd = &cobra.Command{
	Use:     "add",
	Aliases: []string{"+", "create", "new"},
	Short:   "Add a new task",
	Long: `Add a new task to your TODO list. You can use this command to create
and store tasks that you want to track.

Examples:
  listo add dinner
  listo + "clean dishes"
  listo create "write report"
  listo new "go for a run"

The "add" command also supports the following aliases: "+", "create", "new".`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		description := strings.Join(args, " ")

		// Validate priority
		validPriorities := map[string]bool{"high": true, "medium": true, "low": true}
		if !validPriorities[priority] {
			fmt.Printf("Invalid priority '%s'. Use: high, medium, or low\n", priority)
			os.Exit(1)
		}

		var dueDate *time.Time
		if due != "" {
			parseDue, err := time.Parse("02-01-2006", due)
			if err != nil {
				fmt.Println("❌ Invalid date format. Use YYYY-MM-DD (e.g., 01-02-2006)")
				os.Exit(1)
			}
			dueDate = &parseDue
		}

		var dueValue any = nil
		if dueDate != nil {
			dueValue = dueDate.Format("2006-01-02 15:04:05")
		}

		task := Task{
			Description: description,
			Priority:    priority,
			Completed:   false,
			CreatedAt:   time.Now(),
		}
		res, err := database.DB.Exec("INSERT INTO tasks(description, priority, completed, due_date) VALUES (?, ?, ?, ?)", task.Description, task.Priority, task.Completed, dueValue)
		if err != nil {
			fmt.Println("❌ Could not add task. Please try again.")
			// Log the real error for debugging
			log.Printf("DB insert error: %v\n", err)
		}

		id, err := res.LastInsertId()
		if err != nil {
			fmt.Println("⚠️ Task added, but could not retrieve ID.")
			log.Printf("LastInsertId error: %v\n", err)
		} else {
			fmt.Printf("✅ Added task #%d: %s [%s]\n", id, task.Description, task.Priority)
		}
	},
}

func init() {
	// commands and flags
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&due, "due", "d", "", "Due date for the task (DD-MM-YYYY)")
	addCmd.Flags().StringVarP(&priority, "priority", "p", "medium", "task priority (high, medium, low)")
}
