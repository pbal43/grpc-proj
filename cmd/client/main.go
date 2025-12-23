package main

import (
	"context"
	"fmt"
	authpb "grpc-proj/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {
	conn, err := grpc.NewClient("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	defer func(conn *grpc.ClientConn) {
		err = conn.Close()
		if err != nil {
			panic(err)
		}
	}(conn)

	client := authpb.NewAuthServiceClient(conn)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	md := metadata.New(map[string]string{
		"Authorization": "Bearer token",
		"request-id":    "123",
	})

	mdCtx := metadata.NewOutgoingContext(ctx, md)

	var header metadata.MD

	resp, err := client.CreateUser(mdCtx, &authpb.CreateUserRequest{
		Name: "John Doe",
		Login: &authpb.CreateUserRequest_Email{
			"pasha" + "@swift.com",
		},
		Password: "123456",
	},
		grpc.Header(&header))

	if err != nil {
		panic(err)
	}

	fmt.Printf("User created with ID: %s\n", resp.GetUser().GetId())
	fmt.Printf("Response headers: %v\n", header)

	//stream, err := client.StreamUsers(context.Background())
	//if err != nil {
	//	panic(err)
	//}
	//
	//go func() {
	//	for i := 1; i < 3; i++ {
	//		req := authpb.CreateUserRequest{
	//			Name:     "John Doe",
	//			Password: "123456",
	//			Login: &authpb.CreateUserRequest_Email{
	//				"pasha" + fmt.Sprint(i) + "@swift.com",
	//			},
	//		}
	//		if err = stream.Send(&req); err != nil {
	//			panic(err)
	//		}
	//	}
	//	if err = stream.CloseSend(); err != nil {
	//		panic(err)
	//	}
	//}()
	//
	//for {
	//	resp, err := stream.Recv()
	//	if errors.Is(err, io.EOF) {
	//		break
	//	}
	//	if err != nil {
	//		panic(err)
	//	}
	//	fmt.Printf("User created.\n", resp.GetUser().GetId())
	//}
}
