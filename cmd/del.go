package cmd

import (
	"fmt"

	todos "github.com/Brijesh-09/Todo-cli/internal"
	"github.com/spf13/cobra"
)

var delID int

func init() {
	delCmd.Flags().IntVarP(&delID, "id", "i", 0, "Todo ID")
	rootCmd.AddCommand(delCmd)
}

var delCmd = &cobra.Command{
	Use:   "del",
	Short: "Delete a todo",
	Run: func(cmd *cobra.Command, args []string) {

		if delID == 0 {
			fmt.Println(Red + "❌ Provide valid ID" + Reset)
			return
		}

		list, _ := todos.Load()

		newList, err := todos.Delete(list, delID)
		if err != nil {
			fmt.Println(Red + err.Error() + Reset)
			return
		}

		todos.Save(newList)
		fmt.Println(Yellow+"🗑 Deleted todo:"+Reset, delID)
	},
}
