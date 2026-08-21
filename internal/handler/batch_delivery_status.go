package handler

func batchDeliveryStatus(err error) int {
	if err == nil { return 202 }
	return 500
}
