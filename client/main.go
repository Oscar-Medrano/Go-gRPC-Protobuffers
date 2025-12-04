package main

import (
	"context"
	testpb "grpc-protobuffers/proto/testpb/v1"
	"io"
	"log"
	"time"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cc, err := grpc.Dial("localhost:5070", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("could not connect: %v", err)
	}
	defer cc.Close()

	c := testpb.NewTestServiceClient(cc)

	//DoUnary(c)
	//DoClientStreaming(c)
	//DoServerStreaming(c)
	DoBidirectionalStreaming(c)
}

func DoUnary(c testpb.TestServiceClient) {
	log.Println("Starting to do a Unary RPC...")
	req := &testpb.GetTestRequest{
		Id: "t1",
	}
	resp, err := c.GetTest(context.Background(), req)
	if err != nil {
		log.Fatalf("Error while calling GetTest: %v", err)
	}
	log.Printf("Response from GetTest: %v", resp)
}

func DoClientStreaming(c testpb.TestServiceClient) {
	log.Println("Starting to do a Client Streaming RPC...")

	questions := []*testpb.Question{
		{
			Id:       "q18",
			Answer:   "Blue",
			Question: "What is the color asociated with Golang?",
			TestId:   "t1",
		},
		{
			Id:       "q19",
			Answer:   "Google",
			Question: "What company created Golang?",
			TestId:   "t1",
		},
		{
			Id:       "q20",
			Answer:   "Backend Development",
			Question: "What is Golang mainly used for?",
			TestId:   "t1",
		},
	}

	stream, err := c.SetQuestion(context.Background())
	if err != nil {
		log.Fatalf("Error while opening stream: %v", err)
	}

	for _, question := range questions {
		log.Printf("Sending question: %v", question.Id)
		stream.Send(&testpb.SetQuestionRequest{Question: question})
		time.Sleep(2 * time.Second)
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("Error while receiving response: %v", err)
	}
	log.Printf("Response from SetQuestion: %v", resp)
}

func DoServerStreaming(c testpb.TestServiceClient) {
	log.Println("Starting to do a Server Streaming RPC...")
	req := &testpb.GetStudentsPerTestRequest{
		TestId: "t1",
	}

	stream, err := c.GetStudentsPerTest(context.Background(), req)
	if err != nil {
		log.Fatalf("Error while calling GetStudentsPerTest: %v", err)
	}

	for {
		student, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Error while receiving response: %v", err)
		}
		log.Printf("Response from GetStudentsPerTest: %v", student)
	}
}

func DoBidirectionalStreaming(c testpb.TestServiceClient) {
	log.Println("Starting to do a Bidirectional Streaming RPC...")
	answer := &testpb.TakeTestRequest{
		Answer: "Blue",
		TestId: "t1",
	}

	numberOfQuestions := 3

	waitChannel := make(chan struct{})

	stream, err := c.TakeTest(context.Background())
	if err != nil {
		log.Fatalf("Error while opening stream: %v", err)
	}

	go func() {
		for i := 0; i < numberOfQuestions; i++ {
			log.Printf("Sending answer: %v", answer.Answer)
			stream.Send(answer)
			time.Sleep(1 * time.Second)
		}
		stream.CloseSend()
	}()

	go func() {
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				break
			}
			if err != nil {
				log.Fatalf("Error while receiving response: %v", err)
				break
			}
			log.Printf("Response from TakeTest: %v", resp)
		}
		close(waitChannel)
	}()

	<-waitChannel
}