package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"grpc-protobuffers/database"
	testpb "grpc-protobuffers/proto/testpb/v1"
	"grpc-protobuffers/server"
)

func main() {
	list, err := net.Listen("tcp", ":5070")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	repo, err := database.NewPostgresRepository("postgres://postgres:postgres@localhost:54321/postgres?sslmode=disable")
	if err != nil {
		log.Fatalf("failed to create repository: %v", err)
	}

	server := server.NewTestServer(repo)

	s := grpc.NewServer()
	testpb.RegisterTestServiceServer(s, server)

	reflection.Register(s)

	if err := s.Serve(list); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}