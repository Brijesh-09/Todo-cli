package cmd

import (
	"fmt"

	todos "github.com/Brijesh-09/Todo-cli/internal"
	"github.com/spf13/cobra"
)

var doneID int

func init() {
	doneCmd.Flags().IntVarP(&doneID, "id", "i", 0, "Todo ID")
	rootCmd.AddCommand(doneCmd)
}

var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Mark a todo as completed",
	Run: func(cmd *cobra.Command, args []string) {

		if doneID == 0 {
			fmt.Println(Red + "Please provide a valid ID" + Reset)
			return
		}

		list, _ := todos.Load()
		found := false

		for i := range list {
			if list[i].ID == doneID {
				list[i].Completed = true
				found = true
				break
			}
		}

		if !found {
			fmt.Println(Red+"Todo not found:"+Reset, doneID)
			return
		}

		todos.Save(list)
		fmt.Println(Green+"✔ Marked as done:"+Reset, doneID)
	},
}
