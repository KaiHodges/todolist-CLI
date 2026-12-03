package cmd

import (
	"github.com/spf13/cobra"
	"strings"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:     "add <task>",
	Short:   "Add a task to the to-do list",
	Example: `  todo add "buy milk"`,
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		db.AddTodo(strings.Join(args, " "))
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
