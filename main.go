package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"google.golang.org/api/option"
)

type ChatRequest struct {
	Question string `json:"question"`
}

type ChatResponse struct {
	Answer string `json:"answer"`
}

type PineconeQueryRequest struct {
	Vector          []float32 `json:"vector"`
	TopK            int       `json:"topK"`
	IncludeMetadata bool      `json:"includeMetadata"`
}

type PineconeMatch struct {
	Score    float64                `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

type PineconeQueryResponse struct {
	Matches []PineconeMatch `json:"matches"`
}

func main() {
	// 1. Load .env if present (ignore errors for Docker)
	godotenv.Load()

	googleKey := os.Getenv("GOOGLE_API_KEY")
	pineconeKey := os.Getenv("PINECONE_API_KEY")
	pineconeHost := os.Getenv("PINECONE_HOST")

	if !strings.HasPrefix(pineconeHost, "https://") {
		pineconeHost = "https://" + pineconeHost
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(googleKey))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	
	// 1. SERVE STATIC FILES (New Line)
	http.Handle("/", http.FileServer(http.Dir(".")))

	http.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		fmt.Printf("1. Received Question: %s\n", req.Question)

		// Embed
		// USE THE GENERIC MODEL ALIAS
		emFunc := client.EmbeddingModel("text-embedding-004")
		res, err := emFunc.EmbedContent(ctx, genai.Text(req.Question))
		if err != nil {
			log.Printf("!!! EMBEDDING ERROR: %v", err)
			http.Error(w, "AI Embedding Error", http.StatusInternalServerError)
			return
		}
		fmt.Println("2. Embedding Successful")

		// Query Pinecone
		queryUrl := fmt.Sprintf("%s/query", pineconeHost)
		pcReqBody, _ := json.Marshal(PineconeQueryRequest{
			Vector:          res.Embedding.Values,
			TopK:            2,
			IncludeMetadata: true,
		})

		pcReq, _ := http.NewRequest("POST", queryUrl, bytes.NewBuffer(pcReqBody))
		pcReq.Header.Set("Api-Key", pineconeKey)
		pcReq.Header.Set("Content-Type", "application/json")

		pcClient := &http.Client{}
		pcResp, err := pcClient.Do(pcReq)
		if err != nil {
			log.Printf("!!! PINECONE CONNECTION ERROR: %v", err)
			http.Error(w, "Database Error", http.StatusInternalServerError)
			return
		}
		defer pcResp.Body.Close()

		bodyBytes, _ := io.ReadAll(pcResp.Body)
		var pcResult PineconeQueryResponse
		json.Unmarshal(bodyBytes, &pcResult)
		fmt.Printf("3. Pinecone Found %d matches\n", len(pcResult.Matches))

		contextText := ""
		for _, match := range pcResult.Matches {
			if text, ok := match.Metadata["text"].(string); ok {
				contextText += text + "\n---\n"
			}
		}

		// Generate Answer
		// USE THE "LATEST" ALIAS FOR FREE TIER COMPATIBILITY
		model := client.GenerativeModel("gemini-flash-latest")
		prompt := fmt.Sprintf(`You are Nicholas Karlson's interactive resume.
		Base your answer ONLY on this context:
		%s
		
		User Question: %s`, contextText, req.Question)

		fmt.Println("4. Sending prompt to Gemini...")
		genResp, err := model.GenerateContent(ctx, genai.Text(prompt))
		if err != nil {
			log.Printf("!!! GENERATION ERROR: %v", err) 
			http.Error(w, "Generation Error", http.StatusInternalServerError)
			return
		}

		answer := "I don't know."
		if len(genResp.Candidates) > 0 && len(genResp.Candidates[0].Content.Parts) > 0 {
			if txt, ok := genResp.Candidates[0].Content.Parts[0].(genai.Text); ok {
				answer = string(txt)
			}
		}

		fmt.Println("5. Success!")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ChatResponse{Answer: answer})
	})

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
