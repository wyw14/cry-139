FROM golang:1.26
WORKDIR /workspace
ENV GOPROXY=off
ENV GOSUMDB=off
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor ./...
CMD ["go", "version"]
