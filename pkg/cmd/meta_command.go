package cmd

import (
	"context"
	"flag"
	"fmt"
)

type ExecMethod func(ctx context.Context, args []string) error

type Metadata struct {
	Name       string
	ShortUsage string
	ShortHelp  string
	LongHelp   string
}

type FlagRegistrar interface {
	RegisterFlags(fs *flag.FlagSet)
}

type Command struct {
	meta     Metadata
	fs       *flag.FlagSet
	executor ExecMethod
}

func NewCommand(meta Metadata, cfg FlagRegistrar, executor ExecMethod) *Command {
	fs := flag.NewFlagSet(meta.Name, flag.ContinueOnError)
	cfg.RegisterFlags(fs)
	fs.Usage = func() {
		out := fs.Output()
		if meta.ShortUsage != "" {
			fmt.Fprintf(out, "USAGE\n  %s\n\n", meta.ShortUsage)
		}
		if meta.LongHelp != "" {
			fmt.Fprintf(out, "%s\n\n", meta.LongHelp)
		} else if meta.ShortHelp != "" {
			fmt.Fprintf(out, "%s\n\n", meta.ShortHelp)
		}
		fmt.Fprintln(out, "FLAGS")
		fs.PrintDefaults()
	}
	return &Command{meta: meta, fs: fs, executor: executor}
}

func (c *Command) Execute(ctx context.Context, args []string) error {
	if err := c.fs.Parse(args); err != nil {
		return err
	}
	return c.executor(ctx, c.fs.Args())
}
