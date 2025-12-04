package main

import (
	"grpc-protobuffers/database"
	"grpc-protobuffers/server"
	"log"
	"net"
	studentv1 "grpc-protobuffers/proto/student/v1"
	"google.golang.org/grpc/reflection"

	"google.golang.org/grpc"
)

func main() {
	list, err := net.Listen("tcp4", ":5060")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	repo, err := database.NewPostgresRepository("postgres://postgres:postgres@localhost:54321/postgres?sslmode=disable")

	if err != nil {
		log.Fatalf("failed to create repository: %v", err)
	}

	server := server.NewStudentServer(repo)

	s := grpc.NewServer()
	studentv1.RegisterStudentServiceServer(s, server)

	reflection.Register(s)

	if err := s.Serve(list); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

