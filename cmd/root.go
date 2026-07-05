package cmd

import (
	"context"

	"litebox/pkg/log"

	"github.com/spf13/cobra"
)

func Execute(ctx context.Context) {
	rootCmd := &cobra.Command{
		Use:   "litebox",
		Short: "lite sandbox",
		Long:  "lite sandbox",
	}
	rootCmd.AddCommand(NewBootstrapCommand(), NewRunCmd())
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		log.Fatal("failed run: %v", err)
	}
}
