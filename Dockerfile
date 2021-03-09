FROM golang:1.16-alpine

WORKDIR /app

COPY . /app

EXPOSE 5000

RUN go install

CMD /go/bin/chat
