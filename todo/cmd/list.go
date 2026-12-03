package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"log"
	"os"
	"strconv"
	"text/tabwriter"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks (unfinished only by default)",
	Long: `List tasks in a table with their ID, text, creation date and status.
Completed tasks are hidden unless --all is given.`,
	Example: `  todo list
  todo list --all`,
	Run: func(cmd *cobra.Command, args []string) {
		rows := db.ListTodo()
		defer rows.Close()
		w := tabwriter.NewWriter(os.Stdout, 0, 1, 1, ' ', tabwriter.Debug)

		var ids []int
		var tasks []string
		var dates []string
		var bools []int

		for rows.Next() {
			var id int
			var task string
			var date string
			var bool int
			if err := rows.Scan(&id, &task, &date, &bool); err != nil {
				log.Fatal(err)
			}
			ids = append(ids, id)
			tasks = append(tasks, task)
			dates = append(dates, date)
			bools = append(bools, bool)
		}

		if err := rows.Err(); err != nil {
			log.Fatal(err)
		}
		header := "\t " + "ID" + "\t " + "Task" + "\t " + "Date Created" + "\t " + "Completed \t\n"
		fmt.Fprintf(w, header)
		for i := range ids {
			istring := strconv.Itoa(ids[i])
			listallflag, err := cmd.Flags().GetBool("all")
			if err != nil {
				log.Panic(err)
			}
			if bools[i] != 1 || (listallflag != false) {
				finalstring := "\t " + istring + "\t " + tasks[i] + "\t " + dates[i] + "\t " + strconv.FormatBool((bools[i] != 0)) + "\t" + "\n"
				fmt.Fprintf(w, finalstring)
				w.Flush()
			}
		}

	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolP("all", "a", false, "Show completed tasks too")
}
