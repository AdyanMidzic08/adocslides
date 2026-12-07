FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X github.com/adyanmidzic08/adocslides/cmd.version=${VERSION}" -o /adocslides .

# Fest gepinnt, muss zu docker.Image in internal/docker/docker.go passen.
FROM asciidoctor/docker-asciidoctor:1.108.1
COPY --from=build /adocslides /usr/local/bin/adocslides
ENV ADOCSLIDES_NATIVE=1
WORKDIR /documents
ENTRYPOINT ["adocslides"]
CMD ["build"]
