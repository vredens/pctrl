package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/vredens/go-procman"
	"github.com/vredens/pctrl"
	"github.com/vredens/pctrl/http"
	"gitlab.com/vredens/go-logger/v2"
)

func worker(name string) func(context.Context) error {
	return func(ctx context.Context) error {
		ticker := time.NewTicker(1 * time.Second)
		for {
			select {
			case <-ticker.C:
				logger.Write("ticker for %s", name)
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func main() {
	var dispatch = map[string]func(){
		"simple":          simple,
		"with-procman":    withProcman,
		"with-webservice": withWebservice,
	}
	if len(os.Args) > 1 {
		call, exists := dispatch[os.Args[1]]
		if !exists {
			fmt.Printf("invalid example, supports:\n")
			for k := range dispatch {
				fmt.Printf("- %s\n", k)
			}
			os.Exit(1)
		}
		call()
		return
	}
	simple()
}

func simple() {
	ctrl, err := pctrl.New("worker")
	if err != nil {
		panic(fmt.Sprintf("%+v", err))
	}
	ctrl.AddProcess("proc-1", procman.NewWorker(worker("proc-1")))
	ctrl.AddProcess("proc-2", procman.NewWorker(worker("proc-2")))
	if err := ctrl.Start(); err != nil {
		logger.Write("%v", err)
	}
}

func withProcman() {
	var pman = procman.NewManager()
	ctrl, err := pctrl.New("worker", pctrl.WithProcman(pman))
	if err != nil {
		panic(fmt.Sprintf("%+v", err))
	}
	pman.AddProcess("proc-1", procman.NewWorker(worker("proc-1")))
	pman.AddProcess("proc-2", procman.NewWorker(worker("proc-2")))
	if err := ctrl.Start(); err != nil {
		logger.Write("%v", err)
	}
}

func withWebservice() {
	ctrl, err := pctrl.New("worker", pctrl.WithInterval(5*time.Second))
	if err != nil {
		panic(fmt.Sprintf("%+v", err))
	}
	ctrl.AddHealthCheck(http.NewMaintenanceServer(":8080", ctrl))
	ctrl.AddProcess("proc-1", procman.NewWorker(worker("proc-1")))
	ctrl.AddProcess("proc-2", procman.NewWorker(worker("proc-2")))
	if err := ctrl.Start(); err != nil {
		logger.Write("%v", err)
	}
}
