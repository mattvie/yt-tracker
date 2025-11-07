# Use a modern, stable version of Node
FROM node:18-alpine

# Set the working directory inside the container
WORKDIR /app

# Copy the package.json and package-lock.json first
# This caches our dependencies and makes future builds faster
COPY package.json package-lock.json ./

# Install all dependencies
RUN npm install

# Copy the rest of your source code
COPY . .

# Expose the port React runs on
EXPOSE 3000

# The default command (though docker-compose will override this)
CMD ["npm", "start"]