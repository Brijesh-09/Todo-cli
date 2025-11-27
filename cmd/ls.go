package cmd

import (
	"fmt"

	// "github.com/Brijesh-09/Todo-cli/internal/todos"
	todos "github.com/Brijesh-09/Todo-cli/internal"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(lsCmd)
}

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List all todos",
	Run: func(cmd *cobra.Command, args []string) {

		list, err := todos.Load()
		if err != nil {
			fmt.Println(Red+"Error loading todos:"+Reset, err)
			return
		}

		fmt.Println(Cyan + "-------- Your Todos --------" + Reset)

		if len(list) == 0 {
			fmt.Println(Yellow + "No todos found." + Reset)
			return
		}

		for _, t := range list {
			status := Yellow + "✘" + Reset
			if t.Completed {
				status = Green + "✔" + Reset
			}

			fmt.Printf("%s %d: %s (%s)\n", status, t.ID, t.Text, t.CreatedAt)
		}
	},
}
