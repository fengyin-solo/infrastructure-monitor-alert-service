package handler

import (
	"fmt"

	"monitoralert/internal/service"
)

func checkChannel(runtime *service.ChannelRuntime, channel string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("channel validation panic: %v", recovered)
		}
	}()
	return runtime.Check(channel)
}
