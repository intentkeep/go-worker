package queue

import "example.com/go-worker/lib/validation"

type JobRequest struct {
	JobID   string
	Expired bool
}

func Enqueue(req JobRequest) (string, error) {
	if err := validation.ValidateJobID(req.JobID); err != nil {
		return "", err
	}
  return "queued:" + req.JobID, nil
}
