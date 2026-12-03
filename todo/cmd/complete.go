package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"strconv"
)

// completeCmd represents the complete command
var completeCmd = &cobra.Command{
	Use:     "complete <id>",
	Short:   "Mark a task as completed",
	Long:    "Mark the task with the given ID as completed. Use 'todo list' to see task IDs.",
	Example: "  todo complete 1",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		arg, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Invalid ID: must be a number")
			os.Exit(1)
		}
		db.CompleteTodo(arg)
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
