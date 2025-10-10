package pctrl

import (
	"github.com/vredens/pctrl/comms"
	"github.com/vredens/pctrl/comms/redis"
)

// Admin type alias.
type Admin = comms.Control

// NewAdmin controller for manipulating multiple services.
func NewAdmin() (Admin, error) {
	return redis.NewController(redis.Config{})
}
