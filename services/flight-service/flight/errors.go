package flight

import "errors"

var (
	ErrFlightNotFound  = errors.New("flight not found")
	ErrNoSeatsLeft     = errors.New("no seats available")
	ErrCmdRepository   = errors.New("unable to command repository")
	ErrQueryRepository = errors.New("unable to query repository")
)