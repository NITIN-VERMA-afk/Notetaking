package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all saved notes from notes.txt",
	Run: func(cmd *cobra.Command, args []string) {
		data, err := os.ReadFile("notes.txt")
		if err != nil {
			fmt.Println("❌ Could not read notes:", err)
			return
		}

		content := strings.TrimSpace(string(data))
		if content == "" {
			fmt.Println("📭 No notes found.")
			return
		}

		fmt.Println("📋 Your Notes:")
		fmt.Println("----------------")
		lines := strings.Split(content, "\n")
		for i, line := range lines {
			fmt.Printf("%d. %s\n", i+1, line)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

