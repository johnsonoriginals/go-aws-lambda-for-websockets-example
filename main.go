package main

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

// SendMessageRequest represents the structure of the JSON response body.
type SendMessageRequest struct {
	// Message is a string containing a message.
	Message string `json:"message"`
	// ApplicationAction describes the action to be taken.
	ApplicationAction string `json:"applicationaction"`
	// ConnectionID is the unique identifier for the WebSocket connection.
	ConnectionID string `json:"connectionId"`
}

// HandleRequest is the main Lambda handler function for WebSocket API Gateway requests.
// It receives a WebSocket request, processes it, and returns a response.
func HandleRequest(ctx context.Context, request events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {

	// Create a response object with some hardcoded data and the connection ID from the request.
	formattedResponse := &SendMessageRequest{
		Message:           "message from the inside of the handler",
		ApplicationAction: "the thing to return.",
		ConnectionID:      request.RequestContext.ConnectionID,
	}

	// Marshal the response object into a JSON string.
	response, _ := json.Marshal(formattedResponse)

	// Create an API Gateway proxy response with the JSON string as the body.
	APIResponse := events.APIGatewayProxyResponse{Body: string(response), StatusCode: 200}

	return APIResponse, nil
}

// main is the entry point for the Lambda function.
// It starts the Lambda runtime and registers the HandleRequest function as the handler.
func main() {
	lambda.Start(HandleRequest)
}
