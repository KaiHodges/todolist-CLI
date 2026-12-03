package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"strconv"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Short:   "Delete a task",
	Long:    "Permanently delete the task with the given ID. Use 'todo list' to see task IDs.",
	Example: "  todo delete 1",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		arg, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Invalid ID: must be a number")
			os.Exit(1)
		}

		db.DeleteTodo(arg)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
