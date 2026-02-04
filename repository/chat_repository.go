package repository

import (
	"backend/db"
	"backend/models"
	"context"
	"fmt"
	"log"
	"time"
)

func GetChatHistory(roomId string) ([]models.ChatMessage, error) {
	rows, err := db.Pool.Query(context.Background(),
		"SELECT id, consultation_request_id, sender, message, \"createdAt\" FROM chat_messages WHERE consultation_request_id = $1 ORDER BY \"createdAt\" ASC",
		roomId)
	if err != nil {
		return nil, fmt.Errorf("error fetching history: %v", err)
	}
	defer rows.Close()

	history := make([]models.ChatMessage, 0)
	for rows.Next() {
		var msg models.ChatMessage
		if err := rows.Scan(&msg.ID, &msg.ConsultationRequestId, &msg.Sender, &msg.Message, &msg.CreatedAt); err != nil {
			return nil, fmt.Errorf("error scanning row: %v", err)
		}
		history = append(history, msg)
	}
	return history, nil
}

func SaveMessage(roomId, sender, message string) (*models.ChatMessage, error) {
	var id string
	var createdAt time.Time
	err := db.Pool.QueryRow(context.Background(),
		"INSERT INTO chat_messages (id, consultation_request_id, sender, message, \"createdAt\") VALUES (gen_random_uuid(), $1, $2, $3, NOW()) RETURNING id, \"createdAt\"",
		roomId, sender, message).Scan(&id, &createdAt)

	if err != nil {
		return nil, fmt.Errorf("error saving message: %v", err)
	}

	return &models.ChatMessage{
		ID:                    id,
		ConsultationRequestId: roomId,
		Sender:                sender,
		Message:               message,
		CreatedAt:             createdAt,
	}, nil
}

func GetConversations() ([]map[string]interface{}, error) {
	rows, err := db.Pool.Query(context.Background(),
		`SELECT DISTINCT ON (m.consultation_request_id) 
			m.consultation_request_id, 
			m.message, 
			m."createdAt",
			u.name
		 FROM chat_messages m
		 LEFT JOIN users u ON m.consultation_request_id = u.id
		 ORDER BY m.consultation_request_id, m."createdAt" DESC`)
	if err != nil {
		return nil, fmt.Errorf("error fetching conversations: %v", err)
	}
	defer rows.Close()

	var conversations []map[string]interface{}
	count := 0
	for rows.Next() {
		var id, message string
		var createdAt time.Time
		var userName *string // Use pointer for nullable column

		if err := rows.Scan(&id, &message, &createdAt, &userName); err != nil {
			continue
		}

		displayName := "Guest " + id
		if len(id) > 8 && userName == nil {
			displayName = "Guest " + id[:8] + "..."
		}
		if userName != nil {
			displayName = *userName
		}

		conversations = append(conversations, map[string]interface{}{
			"id":          id,
			"lastMessage": message,
			"lastActive":  createdAt,
			"name":        displayName,
		})
		count++
	}

	// Debug: log the number of conversations returned
	if count == 0 {
		log.Println("GetConversations: no conversations found")
	} else {
		log.Printf("GetConversations: found %d conversations\n", count)
	}

	return conversations, nil
}
