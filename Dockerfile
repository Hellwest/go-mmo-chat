FROM golang:1.15.3-alpine

WORKDIR /app

COPY . /app

EXPOSE 5000

RUN go install

CMD /go/bin/chat
