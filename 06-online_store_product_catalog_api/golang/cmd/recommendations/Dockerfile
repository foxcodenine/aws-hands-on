FROM public.ecr.aws/docker/library/golang:1.26.5 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /recommendations ./cmd/recommendations

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /recommendations /recommendations
ENTRYPOINT ["/recommendations"]
