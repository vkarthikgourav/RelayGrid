package worker 

type Status string 

const (
	Available Status = "AVAILABLE"
	Unavailable Status="UNAVAILABLE"
)