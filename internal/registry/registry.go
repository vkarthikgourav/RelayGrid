package registry

import (
	"sync"

	"github.com/vkarthikgourav/RelayGrid/internal/worker"
)

type Registry struct{
	mu sync.RWMutex
	workers map[string]worker.Worker
}

func NewRegistry() *Registry{
	return &Registry{
		workers: make(map[string]worker.Worker),
	}
}

func (r *Registry) Register(w worker.Worker){
	r.mu.Lock()
	defer r.mu.Unlock()

	w.SupportedTasks=append([]string(nil), w.SupportedTasks...)
	r.workers[w.ID]=w

}

func (r *Registry) Get(id string) (worker.Worker, bool){
	r.mu.RLock()
	defer r.mu.RUnlock()

	w,exists:=r.workers[id]

	if !exists{
		return worker.Worker{},false
	}

	w.SupportedTasks=append([]string(nil),w.SupportedTasks...)

	return w,true
}

func (r *Registry) List() []worker.Worker{
	r.mu.RLock()
	defer r.mu.RUnlock()

	result:=make([]worker.Worker, 0, len(r.workers))

	for _,w:=range r.workers{
		w.SupportedTasks=append([]string(nil),w.SupportedTasks...)
		result=append(result, w)
	}

	return result
}