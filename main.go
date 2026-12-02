package main

import "github.com/drivstuen/kanbanify-api/handler"

func main() {
	srv := handler.CreateHandler()

	srv.CreateGinGroup()
}
