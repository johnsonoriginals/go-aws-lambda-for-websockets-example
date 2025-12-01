package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
)

func TestHandleRequest(t *testing.T) {
	// Create a mock request
	request := events.APIGatewayWebsocketProxyRequest{
		RequestContext: events.APIGatewayWebsocketProxyRequestContext{
			ConnectionID: "test-connection-id",
		},
	}

	// Call the handler
	response, err := HandleRequest(context.Background(), request)
	assert.NoError(t, err)

	// Check the response status code
	assert.Equal(t, 200, response.StatusCode)

	// Unmarshal the response body
	var sendMessageRequest SendMessageRequest
	err = json.Unmarshal([]byte(response.Body), &sendMessageRequest)
	assert.NoError(t, err)
	assert.Equal(t, "test-connection-id", sendMessageRequest.ConnectionID)
	assert.Equal(t, "the thing to return.", sendMessageRequest.ApplicationAction)
	assert.Equal(t, "message from the inside of the handler", sendMessageRequest.Message) // Check the response body content
}
