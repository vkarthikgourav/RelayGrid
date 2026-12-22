package worker 

type Worker struct{
	ID string 
	Name string 
	Hostname string 
	Endpoint string 
	CPUCores int 
	SupportedTasks []string 
	Available bool
}