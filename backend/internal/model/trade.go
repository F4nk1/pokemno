package model

import "time"

type Trade struct {
	ID                 string
	RoomID             string
	InitiatorCharID    string
	PartnerCharID      string
	InitiatorMonID     *string
	PartnerMonID       *string
	InitiatorConfirmed bool
	PartnerConfirmed   bool
	Status             string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
