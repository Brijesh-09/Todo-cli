package cmd

import (
	"fmt"

	todos "github.com/Brijesh-09/Todo-cli/internal"
	"github.com/spf13/cobra"
)

var updateID int
var updateText string

func init() {
	updateCmd.Flags().IntVarP(&updateID, "id", "i", 0, "Todo ID")
	updateCmd.Flags().StringVarP(&updateText, "text", "t", "", "Updated text")
	rootCmd.AddCommand(updateCmd)
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a todo text",
	Run: func(cmd *cobra.Command, args []string) {

		if updateID == 0 || updateText == "" {
			fmt.Println(Red + "Provide valid ID and text" + Reset)
			return
		}

		list, _ := todos.Load()

		found := false
		for i := range list {
			if list[i].ID == updateID {
				list[i].Text = updateText
				found = true
				break
			}
		}

		if !found {
			fmt.Println(Red+"Todo not found:"+Reset, updateID)
			return
		}

		todos.Save(list)
		fmt.Println(Cyan+"✏ Updated todo:"+Reset, updateID)
	},
}
