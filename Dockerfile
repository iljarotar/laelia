FROM golang:1.27-alpine AS builder
WORKDIR /work
COPY . .
RUN apk add just git
RUN just build

FROM scratch
COPY --from=builder /work/bin/laelia /

ENTRYPOINT ["/laelia"]
