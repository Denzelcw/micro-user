package server

import (
	"account/internal/mapper"
	"account/internal/model"
	"context"
	accountpb "contracts/account/go"
	"errors"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	accountpb.UnimplementedAccountServer

	accountService AccountService
	log            *zerolog.Logger
}

func New(accountService AccountService, log *zerolog.Logger) *Server {
	return &Server{accountService: accountService, log: log}
}

type AccountService interface {
	CreateUser(context.Context, model.CreateUser) error
	GetUser(context.Context, uint64) (model.User, error)
	GetUsers(context.Context, int, int) ([]model.User, error)
	DeleteUser(context.Context, uint64) error
	UpdateUser(context.Context, uint64, model.UpdateUser) error
}

func (s *Server) CreateUser(ctx context.Context, req *accountpb.CreateUserRequest) (*emptypb.Empty, error) {
	user := mapper.PbToUserCreate(req.GetUser())
	if err := s.accountService.CreateUser(ctx, user); err != nil {
		return nil, toStatus(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetUser(ctx context.Context, req *accountpb.GetUserRequest) (*accountpb.GetUserResponse, error) {
	user, err := s.accountService.GetUser(ctx, req.GetUserId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &accountpb.GetUserResponse{
		User: mapper.UserToPb(user),
	}, nil
}

func (s *Server) GetUsers(ctx context.Context, req *accountpb.GetUsersRequest) (*accountpb.GetUsersResponse, error) {
	limit := req.GetPagination().GetLimit()
	offset := req.GetPagination().GetOffset()

	users, err := s.accountService.GetUsers(ctx, int(limit), int(offset))
	if err != nil {
		return nil, toStatus(err)
	}

	return &accountpb.GetUsersResponse{
		Users: mapper.UsersToPbs(users),
	}, nil
}

func (s *Server) UpdateUser(ctx context.Context, req *accountpb.UpdateUserRequest) (*emptypb.Empty, error) {
	user := mapper.PbToUserUpdate(req.GetUser())
	userId := req.GetUserId()
	if err := s.accountService.UpdateUser(ctx, userId, user); err != nil {
		return nil, toStatus(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) DeleteUser(ctx context.Context, req *accountpb.DeleteUserRequest) (*emptypb.Empty, error) {
	userId := req.GetUserId()
	if err := s.accountService.DeleteUser(ctx, userId); err != nil {
		return nil, toStatus(err)
	}

	return &emptypb.Empty{}, nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, model.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrUserAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
