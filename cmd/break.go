package cmd

import (
	"log"

	"github.com/AmanDhally/pomox/config"
	"github.com/spf13/cobra"
)

var breakCmd = &cobra.Command{
	Use:   "break [duration]",
	Short: "Start a pomodoro break session",
	Example: `  pomox break       # Start a break session
  pomox break 15m   # Start 15 minute break session`,

	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("breakCmd args:", args)
		runTask(config.BreakTask, cmd)
	},
}

func init() {
	rootCmd.AddCommand(breakCmd)
}
