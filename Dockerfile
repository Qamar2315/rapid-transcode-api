# Step 1: Start with the official NVIDIA CUDA base image.
# This gives us access to the GPU drivers and tools inside the container.
FROM nvidia/cuda:12.1.1-devel-ubuntu22.04

# Step 2: Set an environment variable to avoid interactive prompts during installation.
ENV DEBIAN_FRONTEND=noninteractive

# Step 3: Install FFmpeg and other necessary system tools.
# 'software-properties-common' is needed to add new repositories.
RUN apt-get update && apt-get install -y \
    software-properties-common \
    ffmpeg \
    && rm -rf /var/lib/apt/lists/*

# Step 4: Install the Go programming language.
RUN apt-get update && apt-get install -y golang-go

# Step 5: Set up the application directory inside the container.
WORKDIR /app

# Step 6: Copy our Go module files. This is a Docker optimization.
# If these files don't change, Docker won't re-download dependencies on every build.
COPY go.* ./
RUN go mod download

# Step 7: Copy the rest of our application source code.
COPY . .

# Step 8: Build our Go application into a single executable file.
# This creates a compiled binary named 'server' inside the /app directory.
RUN go build -o /app/server .

# Step 9: Expose the port our API will run on.
EXPOSE 8080

# Step 10: The command to run when the container starts.
# We execute the compiled server we just built.
CMD [ "/app/server" ]