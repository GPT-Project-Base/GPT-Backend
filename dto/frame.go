package dto

import "github.com/gpt-backend/models"

type FrameCreate struct {
	Agent       uint `json:"agent"`
	Space       uint `json:"space"`
	Interaction uint `json:"interaction"`
	Frame       uint `json:"frame"`
}

// FrameUpdate uses pointers to distinguish omitted fields from explicit zero values.
type FrameUpdate struct {
	Agent       *uint `json:"agent"`
	Space       *uint `json:"space"`
	Interaction *uint `json:"interaction"`
	Frame       *uint `json:"frame"`
}

type FrameResponse struct {
	ID          uint `json:"id"`
	Agent       uint `json:"agent"`
	Space       uint `json:"space"`
	Interaction uint `json:"interaction"`
	Frame       uint `json:"frame"`
}

func (f FrameCreate) ToModel() *models.Frame {
	return &models.Frame{
		Agent:       f.Agent,
		Space:       f.Space,
		Interaction: f.Interaction,
		Frame:       f.Frame,
	}
}

func (f FrameUpdate) ApplyToModel(frame *models.Frame) {
	if f.Agent != nil {
		frame.Agent = *f.Agent
	}
	if f.Space != nil {
		frame.Space = *f.Space
	}
	if f.Interaction != nil {
		frame.Interaction = *f.Interaction
	}
	if f.Frame != nil {
		frame.Frame = *f.Frame
	}
}

func NewFrameResponse(frame *models.Frame) *FrameResponse {
	return &FrameResponse{
		ID:          frame.ID,
		Agent:       frame.Agent,
		Space:       frame.Space,
		Interaction: frame.Interaction,
		Frame:       frame.Frame,
	}
}
