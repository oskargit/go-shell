#!/bin/bash
# This script builds the project.

echo "Cleaning up"
rm -rf ./target
mkdir -p ./target

echo "Build Windows"
GOOS=windows GOARCH=amd64 go build -o target/win/gsh.exe main.go

echo "Build Linux"
#GOOS=linux GOARCH=amd64 go build -o bin/app-amd64 app.go
GOOS=linux GOARCH=amd64 go build -o target/linux/gsh main.go # 64-bit
GOOS=linux GOARCH=amd64 go build -o doo

echo "Build MacOS - amd64"
GOOS=darwin GOARCH=amd64 go build -o target/macAsm/gsh main.go # 64-bit

echo "Build MacOS - arm"
GOOS=darwin GOARCH=arm64 go build -o target/macArm/gsh main.go # Apple Silicon

echo "finished"