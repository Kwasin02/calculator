# syntax=docker/dockerfile:1

# ---- Stage 1: build ---------------------------------------------------------
FROM node:24-alpine AS build
WORKDIR /app

# Install dependencies first so this layer stays cached until the lockfile
# changes. `npm ci` installs exactly what package-lock.json pins.
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

# Vite inlines VITE_* variables into the JavaScript bundle at BUILD time, so
# the API URL is a build argument, not a runtime environment variable. It is
# the URL as seen by the user's BROWSER, not by this container.
ARG VITE_API_BASE_URL=http://localhost:8080
ENV VITE_API_BASE_URL=${VITE_API_BASE_URL}

# Type-checks (tsc -b) and produces static files in /app/dist.
RUN npm run build

# ---- Stage 2: serve ---------------------------------------------------------
# Only the static files are shipped: no Node.js, no node_modules, no sources.
# nginx-unprivileged runs as a non-root user and listens on 8080.
FROM nginxinc/nginx-unprivileged:1.29-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
