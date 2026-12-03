package main

import (
	"fmt"
	"context"
	"log"
	"net"

	pb "vortex/proto/v1"
	"google.golang.org/grpc"

	"vortex/internal/scheduler"
	"vortex/internal/configs"
)

type server struct {
	pb.UnimplementedGreeterServer
}

func (s *server) SayHello(cxt context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Message recieved from vortexd!, Name: " + req.Name}, nil
}

func (s *server) SayHelloAgain(cxt context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Message recieved from vortexd! Saying Hello Again!, Name: " + req.Name}, nil
}

func main() {
	// Create new db session
	db, _ := configs.NewSession()
	
	defer db.Close()

	ctx := context.Background()

	// Open the connection, listens on port 8080
	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("[ERROR] Unable to start up the TCP server: %v", err)
	}
	
	// Create and start the gPRC server
	serv := grpc.NewServer()
	pb.RegisterGreeterServer(serv, &server{})
	
	log.Printf("vortexd server listening on port: %v", lis.Addr())
	
	task, err := scheduler.GetTask(&ctx, db)
	if err != nil {
		panic("Unable to get task from database!")
	}

	fmt.Printf("Task ID: %v", task.TaskID)
	
	// Send the data
	if err := serv.Serve(lis); err != nil {
		log.Fatalf("[ERROR] Unable to send data to client: %v", err)
	}
}
