FROM golang:1.24 AS build

WORKDIR /build

COPY go.mod /build/
COPY go.sum /build/

COPY main.go /build/
COPY internal/ /build/internal

RUN go build -o mcp

FROM mcr.microsoft.com/dotnet/sdk:9.0

ENV DEBIAN_FRONTEND=noninteractive

WORKDIR /app

COPY --from=build /build/mcp /app/mcp

RUN dotnet tool install -g dotnet-dump

ENV PATH="$PATH:/root/.dotnet/tools"

ENTRYPOINT [ "/app/mcp" ]
