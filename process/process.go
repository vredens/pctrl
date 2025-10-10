package process

import (
	"errors"
	"fmt"
	"regexp"

	uuid "github.com/satori/go.uuid"
)

const (
	StateCreated = iota
	StateReady
	StateRunning
	StateStopping
	StateStopped
	StateDead
)

// Identifier ...
type Identifier struct {
	proc string
	pid  string
}

// ParseProcessIdentifier from its string version.
func ParseProcessIdentifier(key string) (Identifier, error) {
	var id Identifier
	var reProcID = regexp.MustCompile("^([-_.a-zA-Z0-9]+):(.+)$")
	var matches = reProcID.FindStringSubmatch(key)

	if len(matches) != 3 {
		return id, fmt.Errorf("invalid full process identifier string")
	}
	id.proc = matches[1]
	id.pid = matches[2]

	return id, nil
}

func (id Identifier) String() string {
	return fmt.Sprintf("%s:%s", id.proc, id.pid)
}

// ServiceName for this process.
func (id Identifier) ServiceName() string {
	return id.proc
}

// Validate the process identifier.
func (id Identifier) Validate() error {
	if id.proc == "" {
		return errors.New("no process name defined")
	}
	if id.pid == "" {
		return errors.New("no process instance identifier defined")
	}
	return nil
}

var reValidName = regexp.MustCompile("^[-_.a-zA-Z0-9]+$")

func ValidName(name string) error {
	if !reValidName.MatchString(name) {
		return fmt.Errorf("invalid name %s", name)
	}
	return nil
}

func NewIdentifier(process string) Identifier {
	var pid = uuid.NewV4().String()

	return Identifier{
		proc: process,
		pid:  pid,
	}
}
