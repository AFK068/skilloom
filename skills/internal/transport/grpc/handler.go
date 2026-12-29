package grpcserver

import (
	"context"

	pb "github.com/AFK068/skilloom/skills/internal/pb/skills"
)

type Handler struct {
	pb.UnimplementedSkillsServiceServer
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Check(context.Context, *pb.CheckRequest) (*pb.CheckResponse, error) {
	return &pb.CheckResponse{Ok: true}, nil
}
