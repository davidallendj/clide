FROM alpine:latest as base


RUN apk add go gcc

RUN mkdir -p build && cd build
RUN go mod tidy && go build
RUN rm -r build

ENTRYPOINT [ "/clide" ]