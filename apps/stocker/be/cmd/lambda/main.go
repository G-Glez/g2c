package main

import (
	"github.com/aws/aws-lambda-go/lambda"

	"stocker/cmd/lambda/provider"
)

func main() {
	p := provider.NewProvisionedProvider()

	lambda.Start(p.Handler().HandleRequest)
}
