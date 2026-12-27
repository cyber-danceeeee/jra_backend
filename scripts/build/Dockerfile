FROM alpine:latest
LABEL org.opencontainers.image.authors="g.zhufuyi@gmail.com"

# add curl, used for http service checking, can be installed without it if deployed in k8s
RUN apk add curl

COPY configs/ /app/configs/
COPY jra /app/jra
RUN chmod +x /app/jra

# http port
EXPOSE 8080


WORKDIR /app

CMD ["./jra", "-c", "configs/jra.yml"]
# if you use the Configuration Center, jra.yml is changed to the Configuration Center configuration.
#CMD ["./jra", "-c", "configs/jra.yml", "-enable-cc"]
