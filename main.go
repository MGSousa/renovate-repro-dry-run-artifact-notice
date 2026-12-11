package main

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/iam"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	out, err := iam.NewFromConfig(cfg).
		ListUsers(context.Background(), &iam.ListUsersInput{})
	if err != nil {
		log.Fatal(err)
	}
	for _, u := range out.Users {
		fmt.Println(aws.ToString(u.UserName))
	}
}
