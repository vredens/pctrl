package redis

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis"
	"github.com/vredens/pctrl/process"
)

const (
	evRedisPrefix   = "PCTRL_REDIS_KEY_PREFIX"
	evRedisAddr     = "PCTRL_REDIS_ADDR"
	evRedisPass     = "PCTRL_REDIS_PASS"
	evRedisDatabase = "PCTRL_REDIS_DB"
)

// Controller ...
type Controller struct {
	conn          *redis.Client
	ctrlKeyPrefix string
	procKeyPrefix string
	leadKeyPrefix string
	config        Config
}

// NewController permits accessing the central control coordination system.
func NewController(config Config) (*Controller, error) {
	config, err := config.Sanitize()
	if err != nil {
		return nil, err
	}
	var ctrl = &Controller{
		ctrlKeyPrefix: config.KeyPrefix + ":ctrl:",
		procKeyPrefix: config.KeyPrefix + ":proc:",
		leadKeyPrefix: config.KeyPrefix + ":lead:",
		config:        config,
	}

	if err := ctrl.bootstrapRedisClient(); err != nil {
		return nil, err
	}

	return ctrl, nil
}

func (ctrl *Controller) bootstrapRedisClient() error {
	var connOpts = &redis.Options{
		Addr:        ctrl.config.Address,
		DialTimeout: 500 * time.Millisecond,
		MaxRetries:  5,
		Password:    ctrl.config.Password,
		DB:          ctrl.config.dbNum,
	}
	ctrl.conn = redis.NewClient(connOpts)

	if err := ctrl.conn.Ping().Err(); err != nil {
		return fmt.Errorf("failed to ping redis: %w", err)
	}

	return nil
}

// IsInitialized returns true if the services has been registered, false otherwise.
func (ctrl *Controller) IsInitialized(service string) (bool, error) {
	var res, err = ctrl.conn.Exists(ctrl.getControlKey(service)).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check redis central control: %w", err)
	}
	if res == 1 {
		return true, nil
	}
	return false, nil
}

// Initialize a new service returns true if the service was actually initialized to the command provided.
// If it already exists nothing is performed otherwise it registers the new service in the central control.
func (ctrl *Controller) Initialize(service string, command int) (bool, error) {
	initialized, err := ctrl.IsInitialized(service)
	if err != nil {
		return false, err
	}
	if initialized {
		return false, nil
	}

	res, err := ctrl.conn.SetNX(ctrl.getControlKey(service), command, 0).Result()
	if err != nil {
		return false, fmt.Errorf("failed to set service control key: %w", err)
	}
	return res, nil
}

// GetMasterLock from central control.
func (ctrl *Controller) GetMasterLock(service string, ttl time.Duration) (bool, error) {
	return false, errors.New("TODO")
}

// Status for the provided service. Returns the stop command if central control can not be contacted.
func (ctrl *Controller) Status(service string) (int, error) {
	res, err := ctrl.conn.Get(ctrl.getControlKey(service)).Int()
	if err != nil {
		return process.CommandUnknown, fmt.Errorf("failed to send command: %w", err)
	}
	switch res {
	case process.CommandStop:
		return process.CommandStop, nil
	case process.CommandStart:
		return process.CommandStart, nil
	default:
		return process.CommandUnknown, errors.New("unknown command")
	}
}

// Remove a service from the central control.
func (ctrl *Controller) Remove(service string) error {
	if err := ctrl.conn.Del(ctrl.getControlKey(service)).Err(); err != nil {
		return fmt.Errorf("failed to remove service control key: %w", err)
	}
	return nil
}

// RegisterProcess in the central control. This must be called periodically by all processes.
func (ctrl *Controller) RegisterProcess(id process.Identifier) error {
	if err := ctrl.conn.Set(ctrl.getProcessKey(id), time.Now().UTC().Unix(), ctrl.config.KeyTTL).Err(); err != nil {
		return fmt.Errorf("failed to register process in central control: %w", err)
	}
	return nil
}

// GetProcesses for the provided environment and system.
func (ctrl *Controller) GetProcesses(service string) ([]process.Identifier, error) {
	var id process.Identifier
	var err error
	var ids = map[string]process.Identifier{}

	// NOTE: 2 scans so we make sure we don't miss any keys between scans.
	for i := 0; i < 2; i++ {
		iter := ctrl.conn.Scan(0, ctrl.procKeyPrefix+service+"*", 5000).Iterator()
		for iter.Next() {
			id, err = ctrl.getProcessIdentifier(iter.Val())
			if err != nil {
				return nil, fmt.Errorf("failed to parse process identifier: %w", err)
			}
			ids[id.String()] = id
		}
	}

	var out = make([]process.Identifier, 0, len(ids))
	for _, id := range ids {
		out = append(out, id)
	}

	return out, nil
}

// GetProcessTimestamp of last registry.
func (ctrl *Controller) GetProcessTimestamp(id process.Identifier) (time.Time, error) {
	res := ctrl.conn.Get(ctrl.getProcessKey(id))
	if res.Err() != nil {
		return time.Time{}, fmt.Errorf("failed to fetch process timestamp: %w", res.Err())
	}
	ts, err := res.Int64()
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse process registry timestamp from [%s]: %w", res.String(), err)
	}
	return time.Unix(ts, 0), nil
}

// SendCommand to all instances of a service.
func (ctrl *Controller) SendCommand(service string, command int) error {
	if err := ctrl.conn.Set(ctrl.getControlKey(service), command, 0).Err(); err != nil {
		return fmt.Errorf("failed to send command: %w", err)
	}
	return nil
}

// List all services.
func (ctrl *Controller) List(prefix string) (process.ServiceList, error) {
	list := process.ServiceList{}

	var svcName string
	var err error
	iter := ctrl.conn.Scan(0, ctrl.ctrlKeyPrefix+prefix+"*", 5000).Iterator()
	for iter.Next() {
		svcName, err = ctrl.getServiceName(iter.Val())
		if err != nil {
			return nil, fmt.Errorf("failed to parse service name: %w", err)
		}
		command, err := ctrl.conn.Get(iter.Val()).Int()
		if err != nil {
			return nil, fmt.Errorf("failed to get service status: %w", err)
		}
		switch command {
		case process.CommandStop:
			list.Add(svcName, process.CommandStop)
		case process.CommandStart:
			list.Add(svcName, process.CommandStart)
		default:
			list.Add(svcName, process.CommandUnknown)
		}
	}
	if iter.Err() != nil {
		return nil, fmt.Errorf("failed to iterate over keys: %w", iter.Err())
	}
	return list, nil
}

// SearchServices that match the given includePrefix but ignore the ones that match the excludePrefix.
// The excludePrefix can be an empty string but not the includePrefix.
func (ctrl *Controller) SearchServices(includePrefix, excludePrefix string) (process.ServiceList, error) {
	if len(includePrefix) < 3 {
		return nil, errors.New("include prefix must be at least 3 characters long")
	}
	list, err := ctrl.List(includePrefix)
	if err != nil {
		return nil, err
	}
	out := process.ServiceList{}
	for _, svc := range list.List() {
		if !strings.HasPrefix(svc.Name, includePrefix) {
			continue
		}
		if strings.HasPrefix(svc.Name, excludePrefix) {
			continue
		}
		out.Add(svc.Name, svc.CurrentCommand)
	}
	return out, nil
}

func (ctrl *Controller) getControlKey(service string) string {
	return ctrl.ctrlKeyPrefix + service
}

func (ctrl *Controller) getMasterKey(service string) string {
	return ctrl.leadKeyPrefix + service
}

func (ctrl *Controller) getProcessKey(id process.Identifier) string {
	return ctrl.procKeyPrefix + id.String()
}

func (ctrl *Controller) getServiceName(controlKey string) (string, error) {
	if strings.HasPrefix(controlKey, ctrl.ctrlKeyPrefix) {
		return strings.Replace(controlKey, ctrl.ctrlKeyPrefix, "", 1), nil
	}
	return "", errors.New("could not obtain service name from key")
}

func (ctrl *Controller) getProcessIdentifier(processKey string) (process.Identifier, error) {
	if strings.HasPrefix(processKey, ctrl.procKeyPrefix) {
		return process.ParseProcessIdentifier(strings.Replace(processKey, ctrl.procKeyPrefix, "", 1))
	}
	return process.Identifier{}, errors.New("could not parse process identifier from key")
}

// Config for the redis central control communicator.
type Config struct {
	// KeyPrefix for the redis keys.
	KeyPrefix string
	// KeyTTL used for temporary keys. Only useful when using the methods for Agents and should be set to 3-5 times the
	KeyTTL time.Duration
	// Address for the redis server.
	Address string
	// Password for the redis server.
	Password string
	// Database for the redis server (integer as a string).
	Database string
	dbNum    int
}

// Sanitize redis central control communicator configuration.
func (config Config) Sanitize() (Config, error) {
	if config.KeyTTL == 0 {
		config.KeyTTL = 30 * time.Second
	}
	if config.KeyPrefix == "" {
		config.KeyPrefix = os.Getenv(evRedisPrefix)
	}
	if config.KeyPrefix == "" {
		config.KeyPrefix = "pctrl:"
	}
	if config.Address == "" {
		config.Address = os.Getenv(evRedisAddr)
	}
	if config.Password == "" {
		config.Password = os.Getenv(evRedisPass)
	}
	if config.Database == "" {
		config.Database = os.Getenv(evRedisDatabase)
	}

	if config.Address == "" {
		return config, fmt.Errorf("redis address is empty, make sure %s is set or you set the proper configuration", evRedisAddr)
	}
	if config.Database != "" {
		num, err := strconv.Atoi(config.Database)
		if err != nil {
			return config, fmt.Errorf("redis database is not a valid integer, make sure %s is not set to the wrong value: %w", evRedisDatabase, err)
		}
		config.dbNum = num
	} else {
		config.dbNum = 7
	}

	return config, nil
}
