package cmd

import (
	"Listo/database"
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

var taskID int

var finCmd = &cobra.Command{
	Use:     "fin",
	Aliases: []string{"do", "done", "mark"},
	Short:   "Mark a task as completed",
	Long: `The fin command updates the status of a task to 'completed'.
You can use this command when you have finished a task and want to
move it out of your pending list.

Examples:
  listo fin 1
  listo done 2
  listo mark 5

The command accepts the task ID as an argument and sets its status
to true (completed). The "fin" command also supports the following aliases: 'do', 'done', and 'mark'.`,
	Run: func(cmd *cobra.Command, args []string) {
		if taskID == 0 {
			fmt.Println("❌ Please provide a valid task ID with --id")
			return
		}

		result, err := database.DB.Exec("UPDATE tasks SET status = ? WHERE id = ?", true, taskID)
		if err != nil {
			log.Fatalf("❌ Could not update task: %v", err)
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			fmt.Printf("⚠️ No task found with ID %d\n", taskID)
			return
		}
		fmt.Printf("✅ Task %d marked as completed!\n", taskID)
	},
}

func init() {
	// commands and flags
	rootCmd.AddCommand(finCmd)
	finCmd.Flags().IntVarP(&taskID, "id", "i", 0, "TaskID for fin command")
}
