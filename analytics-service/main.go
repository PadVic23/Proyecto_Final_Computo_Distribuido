package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/PadVic23/todo-grpc/proto"
)

type analyticsServer struct {
	pb.UnimplementedAnalyticsServiceServer
}

func (s *analyticsServer) GetStats(ctx context.Context, req *pb.GetStatsRequest) (*pb.GetStatsResponse, error) {
	return &pb.GetStatsResponse{
		Stats: &pb.Stats{
			TotalTasks:     3,
			CompletedTasks: 1,
		},
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAnalyticsServiceServer(grpcServer, &analyticsServer{})

	log.Println("analytics-service listening on :50053")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
