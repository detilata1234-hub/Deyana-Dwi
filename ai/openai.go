package ai

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

func MulaiChatAi() {
	// Menghubungkan client Golang ke server Llama lokal di port 8080
	client := openai.NewClient(
		option.WithBaseURL("http://localhost:8080/v1/"),
		option.WithAPIKey("saksake-karena-gak-butuh-api-key"), // Bebas diisi apa saja sesuai modul
	)

	ctx := context.Background()
	reader := bufio.NewReader(os.Stdin)

	// Array history untuk menampung riwayat obrolan agar AI tidak lupa konteks chat
	var chatHistory []openai.ChatCompletionMessageParamUnion

	fmt.Println("=====================================================")
	fmt.Println(" Bot AI FikomBot Aktif! (Ketik 'keluar' untuk berhenti)")
	fmt.Println("=====================================================")

	for {
		fmt.Print("\nAnda: ")
		userInput, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Gagal membaca input:", err)
			continue
		}

		userInput = strings.TrimSpace(userInput)
		// Jika mengetik keluar, maka loop berhenti
		if strings.ToLower(userInput) == "keluar" {
			fmt.Println("Keluar dari program AI.")
			break
		}

		if userInput == "" {
			continue
		}

		// Tambahkan input user ke dalam histori percakapan
		chatHistory = append(chatHistory, openai.UserMessage(userInput))

		fmt.Print("FikomBot: ")

		// Request Streaming ke server AI lokal (Versi diperbaiki tanpa openai.F)
		stream := client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
			Model:    openai.ChatModel("diisi-saksake"), // Langsung tanpa openai.F
			Messages: chatHistory,                       // Langsung tanpa openai.F
		})

		var fullResponse strings.Builder

		// Membaca potongan kata (tokens) yang dikirim server secara real-time
		for stream.Next() {
			chunk := stream.Current()
			if len(chunk.Choices) > 0 {
				token := chunk.Choices[0].Delta.Content
				fmt.Print(token)
				fullResponse.WriteString(token)
			}
		}

		// Validasi jika ada error di tengah streaming kata
		if err := stream.Err(); err != nil {
			fmt.Printf("\n[Error saat streaming: %v]\n", err)
			continue
		}

		// Menyimpan jawaban lengkap FikomBot ke history
		chatHistory = append(chatHistory, openai.AssistantMessage(fullResponse.String()))
		fmt.Println()
	}
}