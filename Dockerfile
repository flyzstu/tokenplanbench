FROM golang:1.22-bookworm
RUN useradd --create-home --uid 10001 tpb
WORKDIR /workspace
COPY . .
RUN go build -o /usr/local/bin/tpb ./cmd/tpb
USER tpb
ENTRYPOINT ["tpb"]
