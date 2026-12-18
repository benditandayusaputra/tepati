FROM node:24-slim AS build
RUN npm i -g pnpm@12.21.0
WORKDIR /src
COPY . .
RUN pnpm install --frozen-lockfile --filter app...
ARG TURNSTILE_SITE_KEY=1x00000000000000000000AA
ENV API_URL=http://build.invalid PROXY_SECRET=build-only-placeholder-not-a-real-secret TURNSTILE_SITE_KEY=$TURNSTILE_SITE_KEY APP_ENV=production
RUN cd app \
 && pnpm add -D @sveltejs/adapter-node \
 && sed -i "s#@sveltejs/adapter-vercel#@sveltejs/adapter-node#; s#adapter({ runtime: 'nodejs22.x' })#adapter()#" vite.config.ts \
 && grep -q "adapter()" vite.config.ts \
 && pnpm build

FROM node:24-slim
WORKDIR /app
COPY --from=build /src/app/package.json ./
RUN npm install --omit=dev --ignore-scripts --no-audit --no-fund
COPY --from=build /src/app/build ./build
USER node
ENV NODE_ENV=production PORT=3000
CMD ["node", "build"]
