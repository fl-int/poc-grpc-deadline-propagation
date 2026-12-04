package main

import (
	"context"
	"log"
	"time"

	"example.com/grpc-deadline-poc/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	const timeout = time.Second
	const count = 10
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	conn, err := grpc.NewClient("127.0.0.1:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDisableRetry(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := api.NewWorkerClient(conn)

	var succeeded, expired, failed int
	for i := 1; i <= count; i++ {
		switch call(client, int32(i), timeout) {
		case codes.OK:
			succeeded++
		case codes.DeadlineExceeded:
			expired++
		default:
			failed++
		}
	}
	log.Printf("summary: OK=%d DeadlineExceeded=%d other=%d", succeeded, expired, failed)
}

func call(client api.WorkerClient, id int32, timeout time.Duration) codes.Code {
	var err error
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var elapsed time.Duration
	var resp *api.WorkResponse
	start := time.Now()
	deadline, _ := ctx.Deadline()

	defer func() {
		if err != nil {
			code := status.Code(err)
			log.Printf("id=%d deadline=%s code=%s elapsed=%s ctx.Err=%v error=%v", id, deadline.Format("2006-01-02 15:04:05.000000"), code, elapsed, ctx.Err(), err)
		} else {
			log.Printf("id=%d deadline=%s code=OK elapsed=%s server_delay=%dms", id, deadline.Format("2006-01-02 15:04:05.000000"), elapsed, resp.GetDelayMs())
		}
	}()

	resp, err = client.DoWork(ctx, &api.WorkRequest{Id: id})
	elapsed = time.Since(start).Round(time.Millisecond)
	if err != nil {
		code := status.Code(err)
		return code
	}
	return codes.OK
}
