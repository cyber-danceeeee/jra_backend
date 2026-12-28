FROM alpine:latest
LABEL org.opencontainers.image.authors="g.zhufuyi@gmail.com"

# add curl, used for http service checking, can be installed without it if deployed in k8s
RUN apk add curl

COPY jra /app/jra
RUN chmod +x /app/jra

# http port
EXPOSE 8080


WORKDIR /app

CMD ["./jra"]
