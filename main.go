package main

import "github.com/drivstuen/kanbanify-api/handler"

func main() {
	srv := handler.CreateHandler()

	if !srv.CronJobs.DisableCronJobs {
		go srv.SetupCronJobs()
	}

	srv.CreateGinGroup()
}
