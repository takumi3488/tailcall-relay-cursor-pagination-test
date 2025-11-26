package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"strings"

	pb "github.com/takumi3488/tailcall-relay-cursor-pagination-test/gen/go/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// サンプルユーザーデータ
var users = []*pb.User{
	{Id: "1", Name: "Alice", Email: "alice@example.com", Age: 25},
	{Id: "2", Name: "Bob", Email: "bob@example.com", Age: 30},
	{Id: "3", Name: "Charlie", Email: "charlie@example.com", Age: 35},
	{Id: "4", Name: "David", Email: "david@example.com", Age: 28},
	{Id: "5", Name: "Eve", Email: "eve@example.com", Age: 22},
	{Id: "6", Name: "Frank", Email: "frank@example.com", Age: 40},
	{Id: "7", Name: "Grace", Email: "grace@example.com", Age: 33},
	{Id: "8", Name: "Henry", Email: "henry@example.com", Age: 27},
	{Id: "9", Name: "Ivy", Email: "ivy@example.com", Age: 31},
	{Id: "10", Name: "Jack", Email: "jack@example.com", Age: 29},
}

type server struct {
	pb.UnimplementedUserServiceServer
}

// カーソルをエンコード
func encodeCursor(id string) string {
	return base64.StdEncoding.EncodeToString([]byte("cursor:" + id))
}

// カーソルをデコード
func decodeCursor(cursor string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return "", err
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 || parts[0] != "cursor" {
		return "", fmt.Errorf("invalid cursor format")
	}
	return parts[1], nil
}

// IDからインデックスを取得
func findIndexByID(id string) int {
	for i, u := range users {
		if u.Id == id {
			return i
		}
	}
	return -1
}

func (s *server) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	totalCount := len(users)

	// デフォルト値の設定
	first := int32(10)
	if req.First != nil {
		first = *req.First
	}

	// カーソルに基づいてスライス範囲を決定
	startIdx := 0
	endIdx := totalCount

	// afterカーソルの処理
	if req.After != nil && *req.After != "" {
		afterID, err := decodeCursor(*req.After)
		if err == nil {
			idx := findIndexByID(afterID)
			if idx >= 0 {
				startIdx = idx + 1
			}
		}
	}

	// beforeカーソルの処理
	if req.Before != nil && *req.Before != "" {
		beforeID, err := decodeCursor(*req.Before)
		if err == nil {
			idx := findIndexByID(beforeID)
			if idx >= 0 {
				endIdx = idx
			}
		}
	}

	// スライスを作成
	if startIdx > endIdx {
		startIdx = endIdx
	}
	slicedUsers := users[startIdx:endIdx]

	// first/lastの適用
	if req.First != nil {
		if int(first) < len(slicedUsers) {
			slicedUsers = slicedUsers[:first]
		}
	} else if req.Last != nil {
		last := *req.Last
		if int(last) < len(slicedUsers) {
			slicedUsers = slicedUsers[len(slicedUsers)-int(last):]
		}
	}

	// エッジを作成
	edges := make([]*pb.UserEdge, len(slicedUsers))
	for i, u := range slicedUsers {
		edges[i] = &pb.UserEdge{
			Node:   u,
			Cursor: encodeCursor(u.Id),
		}
	}

	// PageInfoを作成
	pageInfo := &pb.PageInfo{
		HasNextPage:     false,
		HasPreviousPage: false,
	}

	if len(edges) > 0 {
		pageInfo.StartCursor = &edges[0].Cursor
		pageInfo.EndCursor = &edges[len(edges)-1].Cursor

		// hasNextPageの判定
		lastEdgeID, _ := decodeCursor(*pageInfo.EndCursor)
		lastIdx := findIndexByID(lastEdgeID)
		pageInfo.HasNextPage = lastIdx < totalCount-1

		// hasPreviousPageの判定
		firstEdgeID, _ := decodeCursor(*pageInfo.StartCursor)
		firstIdx := findIndexByID(firstEdgeID)
		pageInfo.HasPreviousPage = firstIdx > 0
	}

	return &pb.ListUsersResponse{
		Edges:      edges,
		PageInfo:   pageInfo,
		TotalCount: int32(totalCount),
	}, nil
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	for _, u := range users {
		if u.Id == req.Id {
			return u, nil
		}
	}
	return nil, fmt.Errorf("user not found: %s", req.Id)
}

func main() {
	port := 50051
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, &server{})
	reflection.Register(s)

	log.Printf("UserService listening on port %d", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
