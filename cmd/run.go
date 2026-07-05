package cmd

import (
	"context"
	"fmt"

	"litebox/cmd/options"
	"litebox/pkg/log"
	"litebox/pkg/process"

	"github.com/spf13/cobra"
)

func NewRunCmd() *cobra.Command {
	opt := options.NewRunOption()
	command := &cobra.Command{
		Use:          "run",
		SilenceUsage: false,
		Short:        "lite sandbox run",
		Long:         "lite sandbox run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opt.Verbose {
				log.SetLevel(log.LeveLDebug)
			}

			log.Debug("runner start")
			process.TraceSelf()
			log.Debug("run options: %#v", opt)
			log.Debug("run args: %#v", args)
			if errs := opt.Validate(); len(errs) > 0 {
				return fmt.Errorf("invalid run option: %w", errs[0])
			}

			config, err := opt.ToConfig(args)
			if err != nil {
				return fmt.Errorf("invalid run config: %w", err)
			}
			log.Debug("run config: %#v", config)
			runner, err := config.Complete()
			if err != nil {
				return fmt.Errorf("failed create runner: %w", err)
			}

			ctx, cancelFunc := context.WithCancel(cmd.Context())
			defer cancelFunc()
			err = runner.RunUtil(ctx)
			log.Debug("runner completed")
			return err
		},
	}
	opt.AddFlags(command.Flags())

	return command
}
