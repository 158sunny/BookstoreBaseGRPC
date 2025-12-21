package main

import (
	"bookstoreClient/pb"
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	//连接到server端
	conn, err := grpc.NewClient("localhost:8087", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println(err)
	}

	defer func() {
		if err := conn.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	client := pb.NewBookstoreClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	reply, err := client.GetShelf(ctx, &pb.GetShelfRequest{Id: 1})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Printf("shelf size is %d ", reply.GetSize())

}
