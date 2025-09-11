package cmd

import (
	"Listo/database"
	"fmt"
	"log"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"show", "display", "view"},
	Short:   "Show all tasks in your TODO list",
	Long: `The list command displays all the tasks you have added to your TODO list.
It allows you to quickly check pending, completed, or upcoming tasks in one place.

Examples:
  listo list
  listo show
  listo view

The "add" command also supports the following aliases: 'show', 'display', and 'view'.`,
	Run: func(cmd *cobra.Command, args []string) {
		task := Task{}
		rows, err := database.DB.Query("SELECT id, description, priority, status, created_at, due_date FROM tasks")
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("%-2s  %-50s  %-6s  %-10s   %-10s\n", "ID", "DESCRIPTION", "PRIORITY", "CREATED", "DUE_DATE")
		lineLength := 2 + 5 + 50 + 10 + 20 + 10 + 8 // +5 for spaces between columns
		fmt.Println(strings.Repeat("-", lineLength))

		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&task.ID, &task.Description, &task.Priority, &task.Status, &task.CreatedAt, &task.DueDate)
			if err != nil {
				log.Fatal(err)
			}
			if !task.Status {
				fmt.Printf("%-4d  %-50s %-10s %-12s %-12s\n",
					task.ID,
					truncate(task.Description, 50),
					strings.ToUpper(task.Priority),
					task.CreatedAt.Format("2006-01-02"),
					task.DueDate.Format("2006-01-02"))
			}
		}
		if err = rows.Err(); err != nil {
			log.Fatal(err)
		}
	},
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func init() {
	rootCmd.AddCommand(listCmd)
}
