package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/sw360cab/betterstatus/pkg/betterstatus"
	"github.com/sw360cab/betterstatus/pkg/cmd"
)

const Service_GroupName = "My Service"
const Service_MonitorPrefixName = "my-service"
const Service_MonitorFqdn = "myservice.example.com"
const Service_AdditionalPath = "extra-services.json"

// Reads cmd line args
func readCmline(args []string) {
	apiCallerCfg := &cmd.ApiCallerCfg{
		MonitorGroupName:  Service_GroupName,
		MonitorPrefixName: Service_MonitorPrefixName,
		MonitorFqdn:       Service_MonitorFqdn,
	}

	apiCmd := cmd.NewApiCallerCmd(
		apiCallerCfg,
		func(ctx context.Context, _ []string) error {
			return execApiCallCms(ctx, apiCallerCfg)
		},
	)
	apiCmd.Execute(context.Background(), args)
}

// Executes main logic
func execApiCallCms(_ context.Context, cfg *cmd.ApiCallerCfg) error {
	if cfg.AuthToken == "" {
		fmt.Println("Error: Missing required argument: BetterStack Auth Token.")
		return flag.ErrHelp
	}

	if cfg.AdditionalPath == "" {
		cfg.AdditionalPath = Service_AdditionalPath
	}

	err := betterstatus.HandleBetterStackApis(cfg)
	if err != nil {
		return err
	}

	return nil
}

func main() {
	readCmline(os.Args[1:])
}
