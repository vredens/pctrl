package pctrl

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/vredens/go-procman"
	"github.com/vredens/pctrl/comms"
	"github.com/vredens/pctrl/comms/memory"
	"github.com/vredens/pctrl/comms/redis"
	"github.com/vredens/pctrl/process"
)

// Option parameter.
type Option func(*Controller)

// Controller of processes.
type Controller struct {
	id              process.Identifier
	idKey           string
	serviceName     string
	pman            *procman.Manager
	comms           comms.Agent
	commErrors      int32
	state           int32
	lastCommand     int32
	log             *slog.Logger
	pollingInterval time.Duration
	hcheck          procman.Process
}

func WithLogger(log *slog.Logger) Option {
	return func(ctrl *Controller) {
		ctrl.log = log
	}
}

// WithInterval between central control checks.
func WithInterval(interval time.Duration) Option {
	return func(ctrl *Controller) {
		ctrl.pollingInterval = interval
	}
}

// WithProcman allows setting the underlying process manager used by the process controller.
func WithProcman(pman *procman.Manager) Option {
	return func(ctrl *Controller) {
		ctrl.pman = pman
	}
}

// New process controller.
func New(name string, opts ...Option) (zero *Controller, err error) {
	if err = process.ValidName(name); err != nil {
		return zero, err
	}
	var procID = process.NewIdentifier(name)
	var proc = &Controller{
		id:              procID,
		idKey:           procID.String(),
		serviceName:     procID.ServiceName(),
		lastCommand:     process.CommandStart,
		pollingInterval: 10 * time.Second,
	}

	for _, opt := range opts {
		opt(proc)
	}

	if proc.log == nil {
		proc.log = slog.Default()
	}
	if proc.pman == nil {
		proc.pman = procman.NewCustomManager(procman.Parameters{Logger: proc.log})
	}
	if proc.comms == nil {
		proc.comms, err = proc.bootstrapComms()
		if err != nil {
			return nil, fmt.Errorf("failed to bootstrap central control communication: %w", err)
		}
	}

	return proc, nil
}

// GetMasterLock returns true if this process is or has become the master process.
func (ctrl *Controller) GetMasterLock() (bool, error) {
	return false, fmt.Errorf("TODO")
}

func (ctrl *Controller) AddHealthCheck(hcheck procman.Process) error {
	if atomic.LoadInt32(&ctrl.state) != process.StateCreated {
		return fmt.Errorf("can not add health check after starting process controller")
	}
	ctrl.hcheck = hcheck
	return nil
}

// AddProcess to the process controller.
// Process name must NOT start with `pctrl.` as that is a reserved prefix for pctrl processes.
func (ctrl *Controller) AddProcess(name string, proc procman.Process) error {
	if atomic.LoadInt32(&ctrl.state) != process.StateCreated {
		return fmt.Errorf("can not add processes to a started process controller")
	}
	if strings.HasPrefix(name, "pctrl.") {
		return fmt.Errorf("invalid process name, must not start with `pctrl.`")
	}
	ctrl.pman.AddProcess(name, proc)
	return nil
}

// Start the process controller.
// If a webservice was configured then it will also launch the webservice for replying to healthchecks.
func (ctrl *Controller) Start() error {
	if !atomic.CompareAndSwapInt32(&ctrl.state, process.StateCreated, process.StateRunning) && !atomic.CompareAndSwapInt32(&ctrl.state, process.StateStopped, process.StateRunning) {
		return fmt.Errorf("process controller is in the wrong state, can not set it to starting")
	}
	defer atomic.StoreInt32(&ctrl.state, process.StateDead)

	if _, err := ctrl.comms.Initialize(ctrl.serviceName, process.CommandStart); err != nil {
		return fmt.Errorf("failed to initialize process in central control: %w", err)
	}

	cmd, err := ctrl.checkCommand()
	if err != nil {
		return err
	}
	if cmd != process.CommandStart {
		var pman = procman.NewManager()
		if ctrl.hcheck != nil {
			pman.AddProcess("pctrl.hcheck", ctrl.hcheck)
		}
		pman.AddProcess("pctrl.poller", procman.NewWorker(ctrl.poller(process.CommandStart, pman.Stop)))
		pman.Start()
	}
	if ctrl.LastCommand() != process.CommandStart {
		return nil
	}

	ctrl.pman.AddProcess("pctrl.checker", procman.NewWorker(ctrl.poller(process.CommandStop, ctrl.pman.Stop)))
	ctrl.pman.Start()

	return nil
}

func (ctrl *Controller) poller(commandToExit int, callback func()) func(context.Context) error {
	return func(ctx context.Context) error {
		var ticker = time.NewTicker(ctrl.pollingInterval)

		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return nil
			case <-ticker.C:
				cmd, err := ctrl.checkCommand()
				if err != nil {
					return err
				}
				if cmd == commandToExit {
					if callback != nil {
						callback()
					}
					return nil
				}
			}
		}
	}
}

// LastCommand received from central control.
func (ctrl *Controller) LastCommand() int {
	return int(atomic.LoadInt32(&ctrl.lastCommand))
}

func (ctrl *Controller) checkCommand() (int, error) {
	cmd, err := ctrl.comms.Status(ctrl.serviceName)
	if err != nil {
		if atomic.AddInt32(&ctrl.commErrors, 1) > 3 {
			return ctrl.LastCommand(), fmt.Errorf("too many communication failures: %w", err)
		}
		// REVIEW: log the error?
		return ctrl.LastCommand(), nil
	}
	if err := ctrl.comms.RegisterProcess(ctrl.id); err != nil {
		if atomic.AddInt32(&ctrl.commErrors, 1) > 3 {
			return ctrl.LastCommand(), fmt.Errorf("too many communication failures: %w", err)
		}
		// REVIEW: log the error?
		return ctrl.LastCommand(), nil
	}
	atomic.StoreInt32(&ctrl.commErrors, 0)
	atomic.StoreInt32(&ctrl.lastCommand, int32(cmd))

	return ctrl.LastCommand(), nil
}

func (ctrl *Controller) bootstrapComms() (comms.Agent, error) {
	comm, err := redis.NewController(redis.Config{KeyTTL: 5 * ctrl.pollingInterval})
	if err == nil {
		return comm, nil
	}
	ctrl.log.Info(fmt.Sprintf("process controller could not contact (redis) central control: %v", err))

	// in the future we might have more so we need some form of fallback and priority

	return &memory.Checker{}, nil
}
