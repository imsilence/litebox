package cmd

import (
	"context"
	"fmt"

	"litebox/cmd/options"
	"litebox/pkg/log"
	"litebox/pkg/process"

	"github.com/spf13/cobra"
)

func NewBootstrapCommand() *cobra.Command {
	opt := options.NewBootstrapOption()
	command := &cobra.Command{
		Hidden:       true,
		SilenceUsage: true,
		Use:          "bootstrap",
		Short:        "lite sandbox bootstrap",
		Long:         "lite sandbox bootstrap",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opt.Verbose {
				log.SetLevel(log.LeveLDebug)
			}

			log.Debug("bootstrap start")
			process.TraceSelf()
			log.Debug("bootstrap options: %#v", opt)
			log.Debug("bootstrap args: %#v", args)
			if errs := opt.Validate(); len(errs) > 0 {
				return fmt.Errorf("invalid bootstrap option: %w", errs[0])
			}

			config, err := opt.ToConfig(args)
			if err != nil {
				return fmt.Errorf("invalid bootstrap config: %w", err)
			}
			bootstrap, err := config.Complete()
			if err != nil {
				return fmt.Errorf("faile create bootstrap : %w", err)
			}
			ctx, cancelFunc := context.WithCancel(cmd.Context())
			defer cancelFunc()
			err = bootstrap.RunUtil(ctx)
			log.Debug("bootstrap completed")
			return err
		},
	}
	opt.AddFlags(command.Flags())
	return command
}
