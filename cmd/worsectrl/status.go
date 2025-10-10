package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/vredens/pctrl"
	"github.com/vredens/pctrl/process"
)

func listCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "list all services",
		RunE: func(cmd *cobra.Command, args []string) error {
			var admin pctrl.Admin
			var err error
			var prefix string
			var simple bool

			if admin, err = pctrl.NewAdmin(); err != nil {
				return err
			}
			if prefix, err = cmd.Flags().GetString("prefix"); err != nil {
				return err
			}
			if simple, err = cmd.Flags().GetBool("simple"); err != nil {
				return err
			}

			services, err := admin.List(prefix)
			if err != nil {
				return fmt.Errorf("failed to get list of all services")
			}

			if len(services) == 0 {
				fmt.Printf("no services registered\n")
				return nil
			}

			if simple {
				for _, svc := range services.List() {
					fmt.Printf("%s\n", svc.Name)
				}
				return nil
			}
			for _, svc := range services.List() {
				switch svc.CurrentCommand {
				case process.CommandStop:
					fmt.Printf("[off] %s\n", svc.Name)
				case process.CommandStart:
					fmt.Printf("[on]  %s\n", svc.Name)
				default:
					fmt.Printf("[??]  %s (unknown command code: %d)\n", svc.Name, svc.CurrentCommand)
				}
			}

			return nil
		},
	}
	cmd.AddCommand(listProcsCommand())
	cmd.Flags().StringP("prefix", "p", "", "filter services matching the prefix")
	cmd.PersistentFlags().BoolP("simple", "s", false, "print only the list of services, useful for pipelining through grep and back as arguments to start/stop/remove")

	return cmd
}

func listProcsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "procs <prefix> [<prefix>...]",
		Short: "show process status per service",
		RunE: func(cmd *cobra.Command, args []string) error {
			var admin pctrl.Admin
			var err error
			var simple bool

			if simple, err = cmd.Flags().GetBool("simple"); err != nil {
				return err
			}
			if admin, err = pctrl.NewAdmin(); err != nil {
				return err
			}
			if len(args) == 0 {
				return fmt.Errorf("you need to pass at least one prefix")
			}

			var list = process.ServiceList{}
			var svcs = map[string][]process.Identifier{}
			for _, prefix := range args {
				procs, err := admin.GetProcesses(prefix)
				if err != nil {
					return fmt.Errorf("failed to get processes for %s: %w", prefix, err)
				}
				for _, proc := range procs {
					if _, exists := svcs[proc.ServiceName()]; !exists {
						svcs[proc.ServiceName()] = []process.Identifier{}
						list = append(list, process.Service{Name: proc.ServiceName()})
					}
					svcs[proc.ServiceName()] = append(svcs[proc.ServiceName()], proc)
				}
			}
			fmt.Println("[cnt] service name")
			fmt.Println("------------------")
			for _, svc := range list.List() {
				fmt.Printf("[%3d] %s\n", len(svcs[svc.Name]), svc.Name)
				if !simple {
					for _, proc := range svcs[svc.Name] {
						ts, err := admin.GetProcessTimestamp(proc)
						if err != nil {
							return fmt.Errorf("failed to fetch process registry timestamp: %w", err)
						}
						fmt.Printf("  %s [age: %.2f]\n", proc.String(), time.Since(ts).Seconds())
					}
				}
			}

			return nil
		},
	}
	cmd.Flags().BoolP("simple", "s", false, "print only the list of services and the count of process instances")

	return cmd
}
