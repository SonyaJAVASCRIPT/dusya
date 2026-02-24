package shared

import (
	"encoding/json"
	"fmt"
	"os"
)

type TicketNumber struct {
	QueueNumber int16 `json:"QueueNumber"`
}

// type MessagesRoles struct {
// 	MessageID string            `json:"message_id"`
// 	Reactions map[string]string `json:"reactions"`
// }

func GetTicketNumber() (*int16, error) {
	file, err := os.ReadFile("./store/ticketNumber.json")
	if err != nil {
		return nil, fmt.Errorf("maybe you forgot to create a ticketNumber.json file. I'm not gonna do this for you: %w", err)
	}

	var ticket TicketNumber

	err = json.Unmarshal(file, &ticket)
	if err != nil {
		return nil, fmt.Errorf("ticket number parsing error: %w", err)
	}

	ticketNumber := int16(ticket.QueueNumber)
	return &ticketNumber, nil
}

func SaveTicketNumber(ticketNumber int16) error {
	ticket := TicketNumber{
		QueueNumber: ticketNumber,
	}

	data, err := json.MarshalIndent(ticket, "", "  ")
	if err != nil {
		return fmt.Errorf("can't marshal ticket number: %w", err)
	}

	err = os.WriteFile("./store/ticketNumber.json", data, 0644)
	if err != nil {
		return fmt.Errorf("can't write into ticketNumber.json: %w", err)
	}

	return nil
}
