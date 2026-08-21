package handler

func deliveryStatus(err error) int {
	if err == nil { return 200 }
	return 500
}
