package validation

import "errors"

const JobTTLHours = 24

var ErrJobUnknown = errors.New("JOB_UNKNOWN")
var ErrJobExpired = errors.New("JOB_EXPIRED")

func ValidateJobID(jobID string) error {
	if jobID == "" {
		return ErrJobUnknown
	}
	return nil
}

func ValidateNotExpired(expired bool) error {
	if expired {
		return ErrJobExpired
	}
	return nil
}
