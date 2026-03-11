FROM node:18-alpine
WORKDIR /app
RUN npm install express pg
COPY . .
CMD ["node", "index.js"]