package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "youtube-automation",
	Short: "A tool to automate YouTube video uploads and related tasks",
	Long: `A command-line tool for automating YouTube video uploads, Hugo blog post creation, and Bluesky updates.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Do Stuff Here
		fmt.Println("Youtube automation tool")
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}