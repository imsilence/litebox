package options

import (
	"litebox/pkg/sandbox/bootstrap"

	"github.com/spf13/pflag"
)

type BootstrapOption struct {
	Verbose bool
}

func NewBootstrapOption() *BootstrapOption {
	return &BootstrapOption{}
}

func (o *BootstrapOption) AddFlags(flagSet *pflag.FlagSet) {
	fs := pflag.NewFlagSet("bootstrap", pflag.ExitOnError)
	fs.BoolVarP(&o.Verbose, "verbose", "v", false, "verbose")
	flagSet.AddFlagSet(fs)
}

func (o *BootstrapOption) Validate() []error {
	return nil
}

func (o *BootstrapOption) ToConfig(args []string) (bootstrap.Config, error) {
	return bootstrap.Config{
		Verbose: o.Verbose,
	}, nil
}
