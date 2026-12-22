package assignment

import "time"

type Assignment struct {
	ID string 
	JobID string 
	WorkerID string 
	Status string 
	CreatedAt time.Time
}