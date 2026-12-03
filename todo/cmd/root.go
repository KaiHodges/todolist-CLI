package cmd

import (
	dbpack "github.com/KaiHodges/todolist-CLI/todo/internal/database"
	"github.com/spf13/cobra"
	"os"
)

var db dbpack.Database

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple command-line to-do list backed by SQLite",
	Long: `todo is a small command-line to-do list.

Tasks are stored in a local SQLite database in your config directory
(e.g. ~/.config/todo/todo.db on Linux).`,
	Example: `  todo add "buy milk"
  todo list
  todo complete 1
  todo delete 1`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	db.DB = dbpack.NewDB()
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
