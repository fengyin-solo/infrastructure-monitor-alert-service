package handler

import (
	"errors"
	"testing"

	"monitoralert/internal/config"
	"monitoralert/internal/model"
	"monitoralert/internal/service"
)

func TestDefaultChannelRejectsEmptyThenAcceptsEmail(t *testing.T) {
	runtime := service.NewChannelRuntime(config.LoadChannelValidator(""))
	if err := checkChannel(runtime, ""); !errors.Is(err, model.ErrChannelRejected) {
		t.Fatalf("empty channel should return validation error, got %v", err)
	}
	if err := checkChannel(runtime, "email"); err != nil {
		t.Fatalf("default email channel should remain usable, got %v", err)
	}
	if !runtime.Seen("email") {
		t.Fatal("accepted email channel was not recorded")
	}
}
