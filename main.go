package main

import (
	"base-grpc/gen/go/proto"
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var serviceType string

func main() {

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	reflection.Register(server)

	// paymentClient := proto.NewPaymentServiceClient(conn)
	if serviceType == "" {
		serviceType = "payment"
		nodeID := "xxx"
		proto.RegisterPaymentServiceServer(server, &paymentServer{})
		log.Printf("Payment service (Node: %q) listening on port %s\n", nodeID, ":50051")
	}

	server.Serve(lis)

}

type paymentServer struct {
	proto.UnimplementedPaymentServiceServer //composition
	nodeID                                  string
}

func (paymentServer) ProcessPayment(ctx context.Context, req *proto.PaymentRequest) (*proto.PaymentResponse, error) {
	fmt.Println(req.OrderId)
	return nil, nil
}
