FROM node:20-alpine AS builder

WORKDIR /app

COPY repo/package*.json ./
RUN npm install

COPY repo/ ./
RUN npm run build

FROM nginx:alpine

WORKDIR /app

RUN apk add --no-cache git

COPY repo/ ./
RUN git init && git config user.email "docker.local" && git config user.name "Docker Builder" && git add . && git commit -m "Initial project state"

COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
