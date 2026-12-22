package job

type Status string 

const (
	Pending Status="PENDING"
	Assigned Status="ASSIGNED"
	Running Status="RUNNING"
	Cancelling Status="CANCELLATION"
	Succeeded Status="SUCCEDDED"
	Failed Status="FAILED"
	Cancelled Status="CANCELLED"
)

