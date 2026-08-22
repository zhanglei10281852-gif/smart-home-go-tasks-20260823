FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN GOTOOLCHAIN=local CGO_ENABLED=0 go build -o /out/homegrid ./cmd/server

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/homegrid /homegrid
EXPOSE 8080
ENTRYPOINT ["/homegrid"]
