package job 

import "errors"

var ErrInvalidTransition = errors.New("invalid job state transition")

func (j *Job) TransitionTo(next Status) error{

	allowed :=false 


	switch j.Status{
	case Pending:
		allowed=next==Assigned || next==Cancelled

	case Assigned:
		allowed = next == Running || next==Pending || next==Cancelling

	case Running:
		allowed = next==Pending || next==Succeeded || next==Failed ||next==Cancelling
	
	case Cancelling:
		allowed=next==Cancelled

	}


	if !allowed{
		return ErrInvalidTransition
	}

	j.Status=next

	return nil

}