package process

const (
	// CommandStop is the code the stop command signal.
	CommandStop = iota
	// CommandStart is the code for the start command signal.
	CommandStart
	// CommandUnknown if used for unknown commands found in the central command probably caused by evil people.
	CommandUnknown = 99
)
