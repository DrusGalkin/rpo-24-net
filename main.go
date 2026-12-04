package main

import (
	"context"
	gn "grpc_test/generate"
	"net"

	"google.golang.org/grpc"
)

type authServer struct {
	gn.UnimplementedAuthServer
}

func (a *authServer) ValidToken(ctx context.Context, req *gn.AuthRequest) (*gn.AuthResponse, error) {
	res := gn.AuthResponse{
		Id:   11,
		Name: "fff",
	}

	return &res, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50001")
	if err != nil {
		panic(err)
	}

	server := grpc.NewServer()
	gn.RegisterAuthServer(server, &authServer{})

	if err := server.Serve(lis); err != nil {
		return
	}
}
