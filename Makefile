.PHONY: build build-docker run clean

# Build the Go binary locally
build:
	go build -o myagent ./cmd/main.go

# Build the Docker image
build-docker:
	docker build -t myagent .

# Run the Docker container
run:
	docker run -p 8080:80 myagent

# Clean up built binaries
clean:
	rm -f myagent
