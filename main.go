package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func main() {
	// 1. Initialize the Gin router.
	router := gin.Default()

	// 2. Set a lower memory limit for multipart forms (default is 32 MiB)
	// We're working with large video files, so let's increase it (e.g., 1 GiB).
	router.MaxMultipartMemory = 1 << 30 // 1 GiB

	// 3. Define our API endpoint. We'll handle POST requests at /compress.
	router.POST("/compress", compressHandler)

	// 4. Start the server on port 8080.
	fmt.Println("Server listening on http://localhost:8080")
	router.Run(":8080")
}

func compressHandler(c *gin.Context) {
	// --- Part A: Handle the File Upload ---

	// Get the uploaded file from the form field named "video".
	file, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No video file uploaded"})
		return
	}

	// Create a unique temporary directory for this job.
	// This prevents file name collisions if multiple requests happen at once.
	jobID := uuid.New().String()
	tempDir := filepath.Join(os.TempDir(), jobID)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create temp directory"})
		return
	}

	// IMPORTANT: Use 'defer' to schedule the cleanup of the temporary directory.
	// This function will run automatically when the compressHandler function finishes,
	// even if there's an error.
	defer os.RemoveAll(tempDir)

	// Define the full paths for the original and compressed video files.
	inputPath := filepath.Join(tempDir, "input.mp4")
	outputPath := filepath.Join(tempDir, "output.mp4")

	// Save the uploaded file to our temporary input path.
	if err := c.SaveUploadedFile(file, inputPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save uploaded file"})
		return
	}

	// --- Part B: Execute the FFmpeg Command ---

	log.Printf("Starting compression for job %s...", jobID)

	// This is the core command. We are using NVENC for hardware-accelerated H.264 encoding.
	cmd := exec.Command("ffmpeg",
		"-i", inputPath, // Input file path (no -hwaccel needed)
		"-c:v", "libx264", // Video codec: Use the excellent CPU-based x264 encoder
		"-preset", "veryfast", // Preset: 'veryfast' is a good choice to prioritize speed on a CPU
		"-crf", "23", // Constant Rate Factor: 23 is a great balance of quality and size for CPU encoding
		"-c:a", "copy", // Audio codec: Still just copy the audio
		outputPath, // Output file path
	)

	// Run the command and capture any errors from stderr.
	output, err := cmd.CombinedOutput()
	if err != nil {
		// If FFmpeg fails, log the error and send a detailed error response.
		log.Printf("FFmpeg failed for job %s: %s\nOutput: %s", jobID, err, string(output))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "FFmpeg compression failed",
			"details": string(output),
		})
		return
	}

	log.Printf("Compression successful for job %s.", jobID)

	// --- Part C: Stream the Result Back to the User ---

	// Set the headers so the browser knows it's a video file and should be downloaded.
	c.Header("Content-Disposition", "attachment; filename=compressed_video.mp4")
	c.Header("Content-Type", "video/mp4")

	// Stream the compressed file back to the client.
	c.File(outputPath)
}
