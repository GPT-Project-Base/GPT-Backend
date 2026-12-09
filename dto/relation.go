package dto

import "github.com/gpt-backend/models"

type RelationCreate struct {
	Observer    uint `json:"observer"`
	Observee    uint `json:"observee"`
	Familiarity uint `json:"familiarity"`
	Judgment    uint `json:"judgment"`
}

// RelationUpdate uses pointers to distinguish omitted fields from explicit zero values.
type RelationUpdate struct {
	Observer    *uint `json:"observer"`
	Observee    *uint `json:"observee"`
	Familiarity *uint `json:"familiarity"`
	Judgment    *uint `json:"judgment"`
}

type RelationResponse struct {
	ID          uint `json:"id"`
	Observer    uint `json:"observer"`
	Observee    uint `json:"observee"`
	Familiarity uint `json:"familiarity"`
	Judgment    uint `json:"judgment"`
}

func (r RelationCreate) ToModel() *models.Relation {
	return &models.Relation{
		Observer:    r.Observer,
		Observee:    r.Observee,
		Familiarity: r.Familiarity,
		Judgment:    r.Judgment,
	}
}

func (r RelationUpdate) ApplyToModel(relation *models.Relation) {
	if r.Observer != nil {
		relation.Observer = *r.Observer
	}
	if r.Observee != nil {
		relation.Observee = *r.Observee
	}
	if r.Familiarity != nil {
		relation.Familiarity = *r.Familiarity
	}
	if r.Judgment != nil {
		relation.Judgment = *r.Judgment
	}
}

func NewRelationResponse(relation *models.Relation) *RelationResponse {
	return &RelationResponse{
		ID:          relation.ID,
		Observer:    relation.Observer,
		Observee:    relation.Observee,
		Familiarity: relation.Familiarity,
		Judgment:    relation.Judgment,
	}
}
