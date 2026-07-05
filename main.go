package main

import (
	"litebox/cmd"
	"litebox/pkg/context"
)

func main() {
	cmd.Execute(context.SetupSignalContext())
}
