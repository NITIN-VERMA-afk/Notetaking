package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete all notes",
	Run: func(cmd *cobra.Command, args []string) {
		err := os.WriteFile("notes.txt", []byte(""), 0644)
		if err != nil {
			fmt.Println("❌ Failed to delete notes:", err)
			return
		}
		fmt.Println("🗑️ All notes deleted.")
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

