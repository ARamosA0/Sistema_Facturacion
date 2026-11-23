# syntax=docker/dockerfile:1
FROM node:26-alpine AS base
RUN npm install -g pnpm@12.18.0
WORKDIR /app
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

# Development: Vite dev server with HMR; source is bind-mounted.
FROM base AS dev
RUN chown -R node:node /app
USER node
EXPOSE 5173
CMD ["pnpm", "dev"]

FROM base AS build
COPY . .
RUN pnpm build

FROM nginxinc/nginx-unprivileged:1.29-alpine AS runtime
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
