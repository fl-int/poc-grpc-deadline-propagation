package main

import (
	"context"
	"log"
	"math/rand/v2"
	"net"
	"time"

	"example.com/grpc-deadline-poc/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type server struct {
	api.UnimplementedWorkerServer
}

func (s *server) DoWork(ctx context.Context, req *api.WorkRequest) (*api.WorkResponse, error) {
	start := time.Now()
	delay := time.Duration(200+rand.IntN(1601)) * time.Millisecond

	if deadline, ok := ctx.Deadline(); ok {
		log.Printf("id=%d deadline=%s remaining=%s planned=%s",
			req.GetId(), deadline.Format(time.RFC3339Nano), time.Until(deadline).Round(time.Microsecond), delay)
	} else {
		log.Printf("id=%d deadline=none planned=%s", req.GetId(), delay)
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		if err := ctx.Err(); err != nil {
			log.Printf("id=%d aborted elapsed=%s ctx.Err=%v", req.GetId(), time.Since(start).Round(time.Millisecond), err)
			return nil, status.FromContextError(err).Err()
		}
		log.Printf("id=%d completed elapsed=%s", req.GetId(), time.Since(start).Round(time.Millisecond))
		return &api.WorkResponse{DelayMs: int32(delay / time.Millisecond)}, nil
	case <-ctx.Done():
		err := ctx.Err()
		log.Printf("id=%d aborted elapsed=%s ctx.Err=%v", req.GetId(), time.Since(start).Round(time.Millisecond), err)
		return nil, status.FromContextError(err).Err()
	}
}

func main() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	listener, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	api.RegisterWorkerServer(grpcServer, &server{})
	log.Printf("listening on %s", listener.Addr())
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
