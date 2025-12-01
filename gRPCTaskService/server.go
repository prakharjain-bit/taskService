package main

import (
	"context"
	"log"
	"net"
	"strconv"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "taskservice/gRPCTaskService/proto"
)

// taskServer is like a Spring @Service that implements the generated interface.
// In Java, you'd do `class TaskServiceImpl extends TaskServiceGrpc.TaskServiceImplBase`.
type taskServer struct {
	pb.UnimplementedTaskServiceServer

	mu     sync.RWMutex
	tasks  map[string]*pb.Task
	nextID int
}

func newTaskServer() *taskServer {
	return &taskServer{
		tasks:  make(map[string]*pb.Task),
		nextID: 1,
	}
}

// ---------- Implement gRPC methods (CRUD) ----------

func (s *taskServer) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := strconv.Itoa(s.nextID)
	s.nextID++

	task := &pb.Task{
		Id:          id,
		Title:       req.GetTitle(),
		Description: req.GetDescription(),
		Completed:   false,
	}
	s.tasks[id] = task

	return &pb.CreateTaskResponse{Task: task}, nil
}

func (s *taskServer) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.GetTaskResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[req.GetId()]
	if !ok {
		// gRPC usually returns an error code, but for now we just log and return nil.
		return nil, grpc.Errorf(404, "task not found")
	}

	return &pb.GetTaskResponse{Task: task}, nil
}

func (s *taskServer) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]*pb.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}

	return &pb.ListTasksResponse{Tasks: list}, nil
}

func (s *taskServer) UpdateTask(ctx context.Context, req *pb.UpdateTaskRequest) (*pb.UpdateTaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[req.GetId()]
	if !ok {
		return nil, grpc.Errorf(404, "task not found")
	}

	task.Title = req.GetTitle()
	task.Description = req.GetDescription()
	task.Completed = req.GetCompleted()

	return &pb.UpdateTaskResponse{Task: task}, nil
}

func (s *taskServer) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[req.GetId()]; !ok {
		return nil, grpc.Errorf(404, "task not found")
	}

	delete(s.tasks, req.GetId())
	return &pb.DeleteTaskResponse{}, nil
}

// ---------- Start the gRPC server (like starting Spring Boot app) ----------

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	s := newTaskServer()
	pb.RegisterTaskServiceServer(grpcServer, s)

	// Enables reflection so tools like grpcurl / Postman can discover services dynamically.
	reflection.Register(grpcServer)

	log.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
