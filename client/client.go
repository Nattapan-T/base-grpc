package main

import (
	"base-grpc/gen/go/proto"
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	c := proto.NewPaymentServiceClient(conn)
	c.ProcessPayment(context.Background(), &proto.PaymentRequest{
		OrderId: "Miss you 123",
	})
}
