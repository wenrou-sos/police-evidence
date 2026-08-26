FROM golang:1.27.0-bookworm

ENV GOTOOLCHAIN=local

WORKDIR /workspace
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build ./...

CMD ["bash"]
