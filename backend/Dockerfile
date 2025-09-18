FROM registry.cn-qingdao.aliyuncs.com/zhaixinlong/golang:1.23-alpine-git AS builder

WORKDIR /app
COPY . .
RUN go mod tidy && go build -o backend main.go

FROM registry.cn-qingdao.aliyuncs.com/zhaixinlong/scratch:1.1
WORKDIR /app
COPY --from=builder /app/backend .
EXPOSE 8080
CMD ["./backend"]
