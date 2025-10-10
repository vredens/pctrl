package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:           "worsectrl [COMMAND]",
		Short:         "Wor(ten) Se(rvice) Control",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	rootCmd.AddCommand(stopCommand())
	rootCmd.AddCommand(startCommand())
	rootCmd.AddCommand(removeCommand())
	rootCmd.AddCommand(listCommand())

	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("error occurred [cause:%v]\n", err)
		os.Exit(1)
	}
}
