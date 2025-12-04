package server

import (
	"context"
	"grpc-protobuffers/models"

	studentv1 "grpc-protobuffers/proto/student/v1"
	"grpc-protobuffers/repository"
)

type Server struct {
	repo repository.Repository
	studentv1.UnimplementedStudentServiceServer
}

func NewStudentServer(repo repository.Repository) *Server {
	return &Server{repo: repo}
}

func (s *Server) GetStudent(ctx context.Context, req *studentv1.GetStudentRequest) (*studentv1.GetStudentResponse, error) {
	student, err := s.repo.GetStudent(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &studentv1.GetStudentResponse{
		Student: &studentv1.Student{
			Id:    student.Id,
			Name:  student.Name,
			Age:   student.Age,
		},
	}, nil
}

func (s *Server) SetStudent(ctx context.Context, req *studentv1.SetStudentRequest) (*studentv1.SetStudentResponse, error) {
	studentReq := req.GetStudent()
	student := &models.Student{
		Id:   studentReq.GetId(),
		Name: studentReq.GetName(),
		Age:  studentReq.GetAge(),
	}
	err := s.repo.SetStudent(ctx, student)
	if err != nil {
		return nil, err
	}
	return &studentv1.SetStudentResponse{Id: student.Id}, nil
}