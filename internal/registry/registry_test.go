package registry

import (
	"testing"
	"github.com/vkarthikgourav/RelayGrid/internal/worker"
)

func TestRegisterAndGetWorker(t *testing.T){
	r:=NewRegistry()

	w:= worker.Worker{
		ID: "worker-001",
		Name: "Worker A",
		Status: worker.Available,
	}

	r.Register(w)

	got,exists:=r.Get("worker-001")

	if !exists{
		t.Fatal("expected worker to exists")

	}
	if got.Name!="Worker A"{
		t.Fatalf("expected Worker A, got %s",got.Name)
	}
}

func TestRegisterUpdatesExistingWorker(t *testing.T){
	r:=NewRegistry()

	w:=worker.Worker{
		ID: "worker-001",
		Name: "Worker A",
	}

	w.Name="Updated Worker A"
	r.Register(w)

	got,exists:=r.Get("worker-001")

	if !exists{
		t.Fatal("expected worker to exist")
	}

	if got.Name!="Updated Worker A"{
		t.Fatalf("expected updateed name, got %s",got.Name)
	}
}

func TestGetUnknownWorker(t *testing.T){
	r:=NewRegistry()

	_,exists:=r.Get("unknown")

	if exists{
		t.Fatal("did not expect unknown worker to exist")
	}
}