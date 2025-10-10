package comms

import (
	"time"

	"github.com/vredens/pctrl/process"
)

// Agent is the communication interface necessary for a process to communicate with the Central Control.
type Agent interface {
	// Initialize a new service with a command. If service already exists nothing is changed. Returns true if a service was initialized.
	Initialize(service string, command int) (bool, error)
	// RegisterProcess in central control is used by each individual instance (process) of a service and registers a unique process identifier.
	RegisterProcess(id process.Identifier) error
	// Status of the service returns the current command sent to the service by the Central Control.
	Status(service string) (int, error)
	// GetMasterLock returns true if CentralControl has marked the requesting agent as being master Agent.
	GetMasterLock(service string, ttl time.Duration) (bool, error)
}

// Control is the communication interface needed by an administrator of Central Control.
type Control interface {
	// Initialize a new service with a command. If service already exists nothing is changed. Returns true if a service was initialized.
	Initialize(service string, command int) (bool, error)
	// Remove a service from central control.
	Remove(service string) error
	// SendCommand to a service.
	SendCommand(service string, command int) error
	// List all services matching prefix returning a sortable list of services.
	List(prefix string) (process.ServiceList, error)
	// SearchServices is similar to List except you can also exclude services.
	SearchServices(includePrefix, excludePrefix string) (process.ServiceList, error)
	// GetProcesses of the service.
	GetProcesses(service string) ([]process.Identifier, error)
	// GetProcessTimestamp of last registry.
	GetProcessTimestamp(id process.Identifier) (time.Time, error)
}
