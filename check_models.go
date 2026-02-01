package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/google/generative-ai-go/genai"
    "github.com/joho/godotenv"
    "google.golang.org/api/iterator"
    "google.golang.org/api/option"
)

func main() {
    // Load .env
    if err := godotenv.Load(); err != nil {
        log.Fatal("Error loading .env file")
    }

    apiKey := os.Getenv("GOOGLE_API_KEY")
    ctx := context.Background()

    // Initialize Client
    client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // List Models
    iter := client.ListModels(ctx)
    fmt.Println("--- AVAILABLE MODELS ---")
    for {
        m, err := iter.Next()
        if err == iterator.Done {
            break
        }
        if err != nil {
            log.Fatal(err)
        }
        // Only print models that support generating content
        if m.Name != "" {
            fmt.Printf("Model: %s\n", m.Name)
        }
    }
    fmt.Println("------------------------")
}
