# build stage
FROM node:24-alpine AS build
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@12.26.0 --activate

COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY . .

ARG VITE_API_URL=http://localhost:8080
ENV VITE_API_URL=$VITE_API_URL
RUN pnpm build

# runtime stage: static files served by nginx
FROM nginx:1.31-alpine
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
