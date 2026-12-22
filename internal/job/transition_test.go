package job

import "testing"

func TestValidTransition(t *testing.T){
	j:=Job{
		Status: Pending,
	}

	err:=j.TransitionTo(Assigned)

	if err!=nil{
		t.Fatalf("expected valid transition, got error: %v",err)
	}
	if j.Status!=Assigned{
		t.Fatalf("expected ASSIGNED, got %s",j.Status)
	}
}


func TestInvalidTransition(t *testing.T){

	j:=Job{
		Status: Succeeded,
	}

	err:=j.TransitionTo(Running)

	if err==nil{
		t.Fatal("expected invalid transition error")
	}

	if j.Status!=Succeeded{
		t.Fatal("job status changed after invalid transition")
	}

}