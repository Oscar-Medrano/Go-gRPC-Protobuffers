 package server

import (
	"context"
	"grpc-protobuffers/models"
	"grpc-protobuffers/repository"
	"grpc-protobuffers/proto/testpb/v1"
	"io"
	"log"
)

type TestServer struct {
	repo repository.Repository
	testpb.UnimplementedTestServiceServer
}

func NewTestServer(repo repository.Repository) *TestServer {
	return &TestServer{repo: repo}
}  

func (s *TestServer) GetTest(ctx context.Context, req *testpb.GetTestRequest) (*testpb.GetTestResponse, error) {
    test, err := s.repo.GetTest(ctx, req.GetId())
    if err != nil {
        return nil, err
    }
    return &testpb.GetTestResponse{
        Test: &testpb.Test{
            Id: test.Id,
            Name: test.Name,
        },
    }, nil
}

func (s *TestServer) SetTest(ctx context.Context, req *testpb.SetTestRequest) (*testpb.SetTestResponse, error){
    test := &models.Test{
        Id : req.GetTest().GetId(),
        Name : req.GetTest().GetName(),
    }
    err := s.repo.SetTest(ctx, test)
    if err != nil {
        return nil, err
    }
    return &testpb.SetTestResponse{
        Id: test.Id,
        Name: test.Name,
    },  nil
}

func (s *TestServer) SetQuestion(stream testpb.TestService_SetQuestionServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&testpb.SetQuestionResponse{Ok: true})
		}
		if err != nil {
			return err
		} 

		question := &models.Question{
			Id:       req.GetQuestion().GetId(),
			Question: req.GetQuestion().GetQuestion(),
			TestId:   req.GetQuestion().GetTestId(),
			Answer:   req.GetQuestion().GetAnswer(),
		}

		err = s.repo.SetQuestion(context.Background(), question)
		if err != nil {
			return stream.SendAndClose(&testpb.SetQuestionResponse{Ok: false})
		}
	}
}

func (s *TestServer) EnrollStudent(stream testpb.TestService_EnrollStudentServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&testpb.EnrollStudentResponse{Ok: true})
		}
		if err != nil {
			return err
		}

		enrollment := &models.Enrollment{
			StudentId: req.GetUserId(),
			TestId:    req.GetTestId(),
		}

		err = s.repo.SetEnrollment(context.Background(), enrollment)
		if err != nil {
			return stream.SendAndClose(&testpb.EnrollStudentResponse{Ok: false})
		}
	}
}

func (s *TestServer) GetStudentsPerTest(req *testpb.GetStudentsPerTestRequest, stream testpb.TestService_GetStudentsPerTestServer) error {
	students, err := s.repo.GetStudentsPerTest(context.Background(), req.GetTestId())
	if err != nil {
		return err
	}
	for _, student := range students {
		if err := stream.Send(&testpb.GetStudentsPerTestResponse{
			Student: &testpb.Student{
				Id:   student.Id,
				Name: student.Name,
				Age:  student.Age,
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *TestServer) TakeTest(stream testpb.TestService_TakeTestServer) error {
	log.Println("TakeTest called")
	// Receive initial request with test_id
	req, err := stream.Recv()
	if err != nil {
		log.Printf("Error receiving initial request: %v", err)
		return err
	}
	testId := req.GetTestId()
	log.Printf("Received test_id: %s", testId)

	questions, err := s.repo.GetQuestionsPerTest(context.Background(), testId)
	if err != nil {
		log.Printf("Error getting questions: %v", err)
		return err
	}
	log.Printf("Found %d questions for test %s", len(questions), testId)
	for _, q := range questions {
		// Send question
		if err := stream.Send(&testpb.Question{
			Id:       q.Id,
			Question: q.Question,
		}); err != nil {
			return err
		}
		// Receive answer for this question
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		// Process answer
		answer := req.GetAnswer()
		// TODO: Save or validate the answer
		_ = answer
	}
	return nil
}