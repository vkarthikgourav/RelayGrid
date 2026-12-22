package job

import "time"

type Job struct{
	ID string
	TaskType string 
	Payload []byte
	Status Status 
	CreatedAt time.Time
}

