package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"ride-sharing/shared/env"
	"ride-sharing/shared/messaging"
	"syscall"

	grpcserver "google.golang.org/grpc"
)

var GrpcAddr = ":9092"

func main() {

	rabbitMqURI := env.GetString("RABBITMQ_URI", "amqp://guest:guest@rabbitmq:5672/")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	go func() {
		sigch := make(chan os.Signal, 1)
		signal.Notify(sigch, os.Interrupt, syscall.SIGTERM)
		<-sigch
		cancel()
	}()

	lis, err := net.Listen("tcp", GrpcAddr)
	if err != nil {
		log.Fatalf("failed to listen:%v", err)
	}

	//:NOTE: RabbitMQ connection
	rabbitmq, err := messaging.NewRabbitMQ(rabbitMqURI)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitmq.Close()
	service := NewService()

	grpcServer := grpcserver.NewServer()
	NewGrpcHandler(grpcServer, service)
	consumer := NewTripConsumer(rabbitmq, service)

	go func() {
		if err := consumer.Listen(); err != nil {
			log.Fatalf("failed to listed msg:%v", err)
		}
	}()
	log.Printf("Starting grpc server driver service on port %s", lis.Addr().String())

	// Run gRPC server in a goroutine
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("failed to serve: %v", err)
			cancel()
		}
	}()

	// Block until shutdown
	<-ctx.Done()
	log.Printf("Shutting down the server")
	grpcServer.GracefulStop()
}
