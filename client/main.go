package main

import (
	"context"
	"fmt"
	"log"

	pb "grpc-demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewHelloServiceClient(conn)

	resp, err := client.SayHello(context.Background(), &pb.HelloRequest{
		Name: "Tushar",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Message)
}
