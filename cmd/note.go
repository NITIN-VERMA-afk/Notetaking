package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var noteCmd = &cobra.Command{
	Use:   "note [your note]",
	Short: "Save a note to notes.txt",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		note := strings.Join(args, " ")
		timestamp := time.Now().Format("2006-01-02 15:04")
		line := fmt.Sprintf("[%s] %s\n", timestamp, note)

		file, err := os.OpenFile("notes.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("❌ Could not open file:", err)
			return
		}
		defer file.Close()

		if _, err := file.WriteString(line); err != nil {
			fmt.Println("❌ Could not write note:", err)
		} else {
			fmt.Println("✅ Note saved:", line)
		}
	},
}

func init() {
	rootCmd.AddCommand(noteCmd)
}

