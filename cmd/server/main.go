package main

import (
	"fmt"
	"os"
	"os/signal"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	connStr := "amqp://guest:guest@localhost:5672/"
	amqpConn, err := amqp.Dial(connStr)
	if err != nil {
		fmt.Printf("Failed to establish rabbitmq connection with err %s", err.Error())
		return
	}
	defer amqpConn.Close()
	fmt.Println("Connection to rabbit mq server was successful")
	fmt.Println("Starting Peril server...")
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)
	<-signalChan
	fmt.Println("Server is shutting down")
}
