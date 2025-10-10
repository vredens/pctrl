package memory

import (
	"errors"
	"time"

	"github.com/vredens/pctrl/process"
)

// Checker in memory which does very little.
type Checker struct{}

// Initialize does nothing.
func (checker *Checker) Initialize(service string, command int) (bool, error) {
	return true, nil
}

// RegisterProcess does nothing.
func (checker *Checker) RegisterProcess(id process.Identifier) error {
	return nil
}

// Status for the process always returns process.CommandStart.
func (checker *Checker) Status(service string) (int, error) {
	return process.CommandStart, nil
}

// GetMasterLock returns true if CentralControl has marked the requesting agent as being master Agent.
func (checker *Checker) GetMasterLock(service string, ttl time.Duration) (bool, error) {
	return false, errors.New("TODO")
}
