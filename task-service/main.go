package main

import (
	"context"
	"log"
	"net"
	"os"
	"sync"
	"sync/atomic"

	"google.golang.org/grpc"

	pb "github.com/PadVic23/todo-grpc/proto"
)

type taskServer struct {
	pb.UnimplementedTaskServiceServer
	mu      sync.Mutex
	tasks   []*pb.Task
	nextID  int32
	userCli pb.UserServiceClient
	statCli pb.AnalyticsServiceClient
}

func newTaskServer(userCli pb.UserServiceClient, statCli pb.AnalyticsServiceClient) *taskServer {
	return &taskServer{
		tasks:   []*pb.Task{},
		nextID:  1,
		userCli: userCli,
		statCli: statCli,
	}
}

func (s *taskServer) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return &pb.ListTasksResponse{
		Tasks: s.tasks,
	}, nil
}

func (s *taskServer) AddTask(ctx context.Context, req *pb.AddTaskRequest) (*pb.AddTaskResponse, error) {
	ownerID := req.GetOwner()

	if s.userCli != nil && ownerID != "" {
		_, err := s.userCli.GetUser(ctx, &pb.GetUserRequest{Id: ownerID})
		if err != nil {
			log.Printf("warning: error llamando a user-service: %v", err)
		}
	}

	id := atomic.AddInt32(&s.nextID, 1)

	task := &pb.Task{
		Id:    id,
		Title: req.GetTitle(),
		Done:  false,
		Owner: ownerID,
	}

	s.mu.Lock()
	s.tasks = append(s.tasks, task)
	s.mu.Unlock()

	if s.statCli != nil {
		_, err := s.statCli.GetStats(ctx, &pb.GetStatsRequest{})
		if err != nil {
			log.Printf("warning: error llamando a analytics-service: %v", err)
		}
	}

	log.Printf("nueva tarea agregada: id=%d, title=%s, owner=%s", id, task.Title, task.Owner)

	return &pb.AddTaskResponse{
		Task: task,
	}, nil
}

func main() {
	userAddr := os.Getenv("USER_SERVICE_ADDR")
	if userAddr == "" {
		userAddr = "user-service-clusterip:50052"
	}
	analyticsAddr := os.Getenv("ANALYTICS_SERVICE_ADDR")
	if analyticsAddr == "" {
		analyticsAddr = "analytics-service-clusterip:50053"
	}

	var userCli pb.UserServiceClient
	var statCli pb.AnalyticsServiceClient

	if conn, err := grpc.Dial(userAddr, grpc.WithInsecure()); err != nil {
		log.Printf("no se pudo conectar a user-service en %s: %v", userAddr, err)
	} else {
		userCli = pb.NewUserServiceClient(conn)
	}

	if conn, err := grpc.Dial(analyticsAddr, grpc.WithInsecure()); err != nil {
		log.Printf("no se pudo conectar a analytics-service en %s: %v", analyticsAddr, err)
	} else {
		statCli = pb.NewAnalyticsServiceClient(conn)
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTaskServiceServer(grpcServer, newTaskServer(userCli, statCli))

	log.Println("task-service listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
