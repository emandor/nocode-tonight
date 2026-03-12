FROM node:20-alpine AS build

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --legacy-peer-deps

COPY . .

ARG PUBLIC_API_BASE=http://localhost:8080
ARG PUBLIC_SITE_URL=http://localhost:8081
ENV PUBLIC_API_BASE=${PUBLIC_API_BASE}
ENV PUBLIC_SITE_URL=${PUBLIC_SITE_URL}

RUN npm run build

FROM nginx:1.27-alpine

COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80
