package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/vredens/pctrl"
	"github.com/vredens/pctrl/comms"
	"github.com/vredens/pctrl/process"
)

func stopCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop [service...]",
		Short: "stop a service",
		RunE:  runCommand,
	}
	cmd.Flags().Bool("wait", false, "waits for the each current active process to have an age of at least 2 heartbeat periods before terminating")
	cmd.Flags().Int("max-wait", 60, "wait at least this amount of seconds before terminating")
	cmd.Flags().Int("heartbeat", 10, "heartbeat period duration")

	return cmd
}

func startCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start [service...]",
		Short: "start a service",
		RunE:  runCommand,
	}

	return cmd
}

func removeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove [service...]",
		Short: "remove a service",
		RunE:  runCommand,
	}

	return cmd
}

func runCommand(cmd *cobra.Command, args []string) error {
	var admin pctrl.Admin
	var err error

	if admin, err = pctrl.NewAdmin(); err != nil {
		return err
	}
	wait, _ := cmd.Flags().GetBool("wait")
	maxWait, _ := cmd.Flags().GetInt("max-wait")
	heartbeat, _ := cmd.Flags().GetInt("heartbeat")

	var waitFor map[string]process.Identifier
	if wait {
		if 2*heartbeat >= maxWait {
			return errors.New("--max-wait must be more than 2x the --heartbeat")
		}
		fmt.Printf("[checking current processes]\n")
		waitFor, err = getProcessesFor(admin, args)
		if err != nil {
			return err
		}
		scanProcessList(admin, waitFor, func(pid string, age float64) error {
			fmt.Printf("  %s (age:%.2fs)\n", pid, age)
			return nil
		})
	}

	for _, svc := range args {
		if err := process.ValidName(svc); err != nil {
			return err
		}
	}

	for _, svc := range args {
		switch cmd.Name() {
		case "stop":
			fmt.Printf("[stopping] %s\n", svc)
			if err := admin.SendCommand(svc, process.CommandStop); err != nil {
				return err
			}
			fmt.Printf("[stopped]  %s\n", svc)
		case "start":
			fmt.Printf("[starting] %s\n", svc)
			if err := admin.SendCommand(svc, process.CommandStart); err != nil {
				return err
			}
			fmt.Printf("[started]  %s\n", svc)
		case "remove", "delete":
			fmt.Printf("[removing] %s\n", svc)
			if err := admin.Remove(svc); err != nil {
				return err
			}
			fmt.Printf("[removed]  %s\n", svc)
		default:
			return fmt.Errorf("unknown command: %s", cmd.Use)
		}
	}

	if wait {
		var ok bool
		for i := 0; !ok && i < maxWait/heartbeat; i++ {
			if i > 0 {
				fmt.Printf("[sleeping...]\n")
				time.Sleep(time.Duration(heartbeat) * time.Second)
			}
			fmt.Printf("[checking process list]\n")
			ok = true
			scanProcessList(admin, waitFor, func(pid string, age float64) error {
				if age <= float64(2*heartbeat) {
					ok = false
					fmt.Printf("  process still active %s (age:%.2fs)\n", pid, age)
				}
				return nil
			})
		}
		if !ok {
			fmt.Printf("[some processes still running]\n")
			scanProcessList(admin, waitFor, func(pid string, age float64) error {
				if age <= float64(2*heartbeat) {
					fmt.Printf("  %s (age:%.2fs)\n", pid, age)
				}
				return nil
			})
			os.Exit(1)
		}
	}

	return nil
}

func scanProcessList(admin comms.Control, procs map[string]process.Identifier, cb func(pid string, age float64) error) error {
	for pid, proc := range procs {
		ts, err := admin.GetProcessTimestamp(proc)
		if err != nil {
			return err
		}
		age := time.Since(ts).Seconds()
		if err := cb(pid, age); err != nil {
			return err
		}
	}
	return nil
}

func getProcessesFor(admin comms.Control, services []string) (map[string]process.Identifier, error) {
	var svcProcs = map[string]process.Identifier{}
	for _, svc := range services {
		procs, err := admin.GetProcesses(svc)
		if err != nil {
			return svcProcs, err
		}
		for _, proc := range procs {
			svcProcs[proc.String()] = proc
		}
	}

	return svcProcs, nil
}
