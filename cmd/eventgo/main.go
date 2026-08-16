package main

import (
	"fmt"

	"eventgo/internal/model"
	"eventgo/internal/service"
	"eventgo/internal/store"
	"eventgo/internal/worker"
)

func main() {
	st := store.New()
	_ = st.CreateEvent(model.Event{ID: "evt-1", Quota: 5})
	svc := service.New(st)
	fmt.Println("signed=", svc.BatchSignup([]string{"evt-1", "evt-1"}), "total=", worker.New(st).Run())
}
