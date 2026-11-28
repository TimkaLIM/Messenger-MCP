package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

//Структуры данных

//read_messages_structs

type ReadMessagesInput struct {
	ChatID int    `json:"chat_id" jsonschema:"ID чата для чтения сообщений"`
	Before int    `json:"before,omitempty" jsonschema:"Сообщения до которого будут выгружены сообщения"`
	Limit  int    `json:"limit" jsonschema:"То, сколько будет получено сообщений"`
	Token  string `json:"token" jsonschema:"Токен для авторизации"`
}

type MessageResponse struct {
	ID        int       `json:"id"`
	SenderID  int       `json:"sender_id"`
	Text      string    `json:"text"`
	CreatedAT time.Time `json:"created_at"`
}

type ReadMessagesOutput struct {
	Messages []MessageResponse `json:"messages"`
	Total    int               `json:"total"`
}

//login_user_structs

type LoginUserInput struct {
	Username string `json:"username" jsonschema:"Имя пользователя для логина"`
	Password string `json:"password" jsonschema:"Пароль пользователя для логина"`
}

type LoginUserOutput struct {
	Status string `json:"status" jsonschema:"Статус ответа, просто заглушка"`
	Token  string `json:"token" jsonschema:"Токен для авторизации"`
}

func LoginUserHandler(ctx context.Context, req *mcp.CallToolRequest, input LoginUserInput) (*mcp.CallToolResult,
	LoginUserOutput, error) {
	api_url := os.Getenv("API_URL")
	query := fmt.Sprintf("%s/login", api_url)
	BodyRequest, err := json.Marshal(input)
	if err != nil {
		log.Println("Ошибка создания тела запроса: ", err)
		return nil, LoginUserOutput{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, query, bytes.NewReader(BodyRequest))
	if err != nil {
		log.Println("Ошибка создани POST-запроса: ", err)
		return nil, LoginUserOutput{}, fmt.Errorf("ошибка создания POST-запроса: %w", err)
	}
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		log.Println("Ошибка отправки POST-запроса: ", err)
		return nil, LoginUserOutput{}, fmt.Errorf("ошибка отправки POST-запроса: %w", err)
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			log.Println("Ошибка закрытия тела запроса: ", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return nil, LoginUserOutput{}, fmt.Errorf("неожиданный статус ответа: %d", resp.StatusCode)
	}
	//декодируем ответ
	var output LoginUserOutput
	err = json.NewDecoder(resp.Body).Decode(&output)
	if err != nil {
		log.Println("Ошибка декодирования тела запроса: ", err)
		return nil, LoginUserOutput{}, fmt.Errorf("ошибка декодирования тела запроса: %w", err)
	}
	callResult := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Успешный вход! Возвращён токен пользователя: %s", output.Token),
			},
		},
	}
	//возвращаем ответ
	fmt.Printf("Token: %s", output.Token)
	return callResult, output, nil

}

func ReadMessagesHandler(ctx context.Context, req *mcp.CallToolRequest, input ReadMessagesInput) (*mcp.CallToolResult,
	ReadMessagesOutput, error) {

	if input.ChatID <= 0 {
		return nil, ReadMessagesOutput{}, fmt.Errorf("chat_id должен быть больше 0")
	}
	if input.Limit <= 0 {
		input.Limit = 50
	}
	if input.Limit > 100 {
		input.Limit = 100
	}
	api_url := os.Getenv("API_URL")
	query := fmt.Sprintf(
		"%s/chats/%d/messages?before=%d&limit=%d", api_url,
		input.ChatID,
		input.Before,
		input.Limit)

	//создаем http запрос с контекстом
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, query, nil)
	if err != nil {
		return nil, ReadMessagesOutput{}, fmt.Errorf("создание HTTP-запроса: %w", err)
	}

	//Передаём в запрос наш токен
	httpReq.Header.Set("Authorization", "Bearer "+input.Token)
	//выполняем запрос
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, ReadMessagesOutput{}, fmt.Errorf("HTTP GET запрос: %w", err)
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			log.Println("Ошибка закрытия тела ответа: ", err)
		}
	}()
	//проверяем статус
	if resp.StatusCode != http.StatusOK {
		return nil, ReadMessagesOutput{}, fmt.Errorf("неожиданный статус ответа: %d", resp.StatusCode)
	}

	//декодируем ответ
	var messages []MessageResponse
	err = json.NewDecoder(resp.Body).Decode(&messages)
	if err != nil {
		log.Println("Ошибка докедирования тела ответа: ", err)
		return nil, ReadMessagesOutput{}, fmt.Errorf("декодирование JSON: %w", err)
	}

	output := ReadMessagesOutput{
		Messages: messages,
		Total:    len(messages),
	}
	payload, err := json.Marshal(output)
	if err != nil {
		log.Println("Ошибка преобразования output: ", err)
		return nil, ReadMessagesOutput{}, fmt.Errorf("ошибка преобразования output: %w", err)
	}
	callResult := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Found %d messages in chat %d", len(messages), input.ChatID),
			},
			&mcp.TextContent{
				Text: fmt.Sprintf("Messages:\n%s", payload),
			},
		},
	}

	return callResult, output, nil
}

func main() {
	//создаём сервер
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "messenger-mcp",
		Version: "1.0"},
		nil,
	)
	//Добавление инструментов
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "read_messages",
			Description: "Читает сообщения из указанного чата",
		},
		ReadMessagesHandler,
	)
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "login_user",
			Description: "Авторизует пользователя, и в качестве ответа, отдает токен, для последующих запросов",
		},
		LoginUserHandler,
	)

	//создаем HTTP handler для MCP
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return server
	}, nil,
	)

	//настраиваем HTTP сервер
	http.Handle("/mcp", handler)

	fmt.Println("🚀 MCP server listening on :9090")
	fmt.Println("📡 Endpoint: http://localhost:9090/mcp")

	log.Fatal(http.ListenAndServe(":9090", nil))
}
