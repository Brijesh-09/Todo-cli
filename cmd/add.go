package cmd

import (
	"fmt"

	todos "github.com/Brijesh-09/Todo-cli/internal"
	"github.com/spf13/cobra"
)

var addText string

func init() {
	addCmd.Flags().StringVarP(&addText, "text", "t", "", "Todo text")
	rootCmd.AddCommand(addCmd)
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new todo",
	Run: func(cmd *cobra.Command, args []string) {

		if addText == "" {
			fmt.Println(Red + "Please provide todo text using --text" + Reset)
			return
		}

		list, _ := todos.Load()
		newTodo := todos.NewTodo(addText, list)

		list = append(list, newTodo)
		todos.Save(list)

		fmt.Println(Green+"✔ Added todo:"+Reset, addText)
	},
}
