package main

import (
	"bookstore/db"
	"bookstore/pb"
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	defaultPageSize = 2
	defaultNextID   = int64(0)
)

type shelf struct {
	pb.UnimplementedBookstoreServer
	bs *db.Bookstore
}

func (b *shelf) AddShelf(ctx context.Context, shelf *pb.Shelf) (*pb.IsSuccessResponse, error) {
	data := db.Shelf{Theme: shelf.Theme, Size: shelf.Size}
	if err := b.bs.Create(ctx, &data); err != nil {
		return &pb.IsSuccessResponse{IsSuccess: false}, status.Error(codes.Internal, err.Error())
	}

	return &pb.IsSuccessResponse{IsSuccess: true}, nil
}
func (b *shelf) DeleteShelf(ctx context.Context, request *pb.DeleteShelfRequest) (*pb.IsSuccessResponse, error) {
	if err := b.bs.Delete(ctx, request.Id); err != nil {
		return &pb.IsSuccessResponse{IsSuccess: false}, status.Error(codes.Internal, err.Error())
	}
	return &pb.IsSuccessResponse{IsSuccess: true}, nil
}
func (b *shelf) UpdateShelf(ctx context.Context, shelf *pb.Shelf) (*pb.IsSuccessResponse, error) {
	data := db.Shelf{ID: shelf.Id, Theme: shelf.Theme, Size: shelf.Size}
	if err := b.bs.Update(ctx, &data); err != nil {
		return &pb.IsSuccessResponse{IsSuccess: false}, status.Error(codes.Internal, err.Error())
	}
	return &pb.IsSuccessResponse{IsSuccess: true}, nil
}
func (b *shelf) GetShelf(ctx context.Context, request *pb.GetShelfRequest) (*pb.Shelf, error) {
	shelf, err := b.bs.Find(ctx, request.Id)
	if err != nil {
		return &pb.Shelf{}, status.Error(codes.Internal, err.Error())
	}
	return &pb.Shelf{Id: shelf.ID, Theme: shelf.Theme, Size: shelf.Size}, nil
}

func (b *shelf) ListShelves(ctx context.Context, request *pb.ListShelfRequest) (*pb.ListShelvesResponse, error) {
	//获取pageToken
	pageToken := request.GetPageToken()

	var (
		nextID   = defaultNextID
		pageSize = defaultPageSize
	)

	if len(pageToken) > 0 {
		//解码
		page := Token(pageToken).Decode()
		if page.NextID <= 0 || page.PageSize <= 0 || page.TimeAtUTC < 0 || page.TimeAtUTC-time.Now().UTC().Unix() > 24*60*60 {
			return nil, status.Error(codes.OutOfRange, "page_token is invalid")
		}

		pageSize = page.PageSize
		nextID = page.NextID

	}

	shelves, err := b.bs.ListShelf(ctx, nextID, pageSize+1)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var (
		currentSize       = len(shelves)
		pageTokenResponse = Token("")
	)

	//有下一页可在响应中添加token
	if len(shelves) > pageSize {
		currentSize = pageSize
		page := Page{
			NextID:    shelves[currentSize-1].ID,
			TimeAtUTC: time.Now().UTC().Unix(),
			PageSize:  pageSize,
		}
		pageTokenResponse = page.Encode()
	}

	data := make([]*pb.Shelf, 0, currentSize)

	for i := 0; i < currentSize; i++ {

		s := &pb.Shelf{
			Id:    shelves[i].ID,
			Theme: shelves[i].Theme,
			Size:  shelves[i].Size,
		}
		data = append(data, s)
	}

	return &pb.ListShelvesResponse{Shelf: data, PageToken: string(pageTokenResponse)}, nil
}
