package server

import (
	"context"
	"errors"
	authpb "grpc-proj/gen"
	"io"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserServer struct {
	authpb.UnimplementedAuthServiceServer
}

func (us *UserServer) CreateUser(ctx context.Context, req *authpb.CreateUserRequest) (*authpb.CreateUserResponse, error) {
	uid := uuid.New().String()

	md, ok := metadata.FromIncomingContext(ctx)

	if ok {
		log.Printf("metadata: %v", md)
		if tokens := md.Get("authorization"); len(tokens) > 0 {
			log.Printf("tokens: %v", tokens)
		}
		if ids := md.Get("request-id"); len(ids) > 0 {
			log.Printf("ids: %v", ids)
		}
	}

	var user authpb.User

	user.Id = uid
	user.Name = req.GetName()
	user.Password = req.GetPassword()
	user.CreatedAt = timestamppb.New(time.Now())

	switch x := req.GetLogin().(type) {
	case *authpb.CreateUserRequest_Email:
		user.Login = &authpb.User_Email{Email: x.Email}
	case *authpb.CreateUserRequest_Phone:
		if !strings.HasPrefix(x.Phone, "+") {
			return nil, status.Error(codes.InvalidArgument, "phone must start with '+'")
		}
		user.Login = &authpb.User_Phone{Phone: x.Phone}
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid user login type")
	}

	header := metadata.New(map[string]string{
		"Request-Id": uid,
	})
	grpc.SendHeader(ctx, header)

	return &authpb.CreateUserResponse{
		User: &user,
	}, nil
}

func (us *UserServer) StreamUsers(stream grpc.BidiStreamingServer[authpb.CreateUserRequest, authpb.CreateUserResponse]) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Println("[StreamUsers] stream closed by client")
				return nil
			}
			return status.Errorf(codes.Unknown, "[StreamUsers] receive error: %w", err)
		}

		user := &authpb.User{
			Id:        uuid.New().String(),
			Name:      req.GetName(),
			Password:  req.GetPassword(),
			CreatedAt: timestamppb.New(time.Now()),
		}
		switch x := req.GetLogin().(type) {
		case *authpb.CreateUserRequest_Email:
			user.Login = &authpb.User_Email{Email: x.Email}
		case *authpb.CreateUserRequest_Phone:
			if !strings.HasPrefix(x.Phone, "+") {
				status.Error(codes.InvalidArgument, "phone must start with '+'")
			}
			user.Login = &authpb.User_Phone{Phone: x.Phone}
		default:
			status.Error(codes.InvalidArgument, "invalid user login type")
		}

		resp := &authpb.CreateUserResponse{
			User: user,
		}

		if err = stream.Send(resp); err != nil {
			return status.Errorf(codes.Unknown, "[StreamUsers] send error: %w", err)
		}

		log.Println("[StreamUsers] created user:", user)
		time.Sleep(300 * time.Millisecond)
	}
}
