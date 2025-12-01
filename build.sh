#!/bin/bash
OARCH=amd64 GOOS=linux go build
rm function.zip
zip function.zip example
rm example