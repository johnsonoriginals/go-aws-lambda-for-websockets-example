# go / aws lambda template for aws websocket gateway apis.

> Just some example code. 

> This was built as a quick experiment for myself to understand how a small go program could be used (as a Lambda function) to interact with an AWS API websocket gateway as part of a little chat app I was building for practise.

> run build.sh zip file containing a binary that could potentially be deployed to aws lambda

[text](MIT.md)

## Build Setup

```bash
# list the dependencies to see what will get installed

go list -f '{{ join .Imports "\n" }}'
go list -f '{{ join .Deps "\n" }}'

# get all the dependencies
go install

# initialize
go mod init example

# add module requirements
go mod tidy

# run the sim
go run main

# run test
go test -v

# run all tests
go test ./...

# run tests with a check for race conditions
go test -race

# run benchmark examples, if any.
go test -bench=.

# build/install commands
go build
go install

```
