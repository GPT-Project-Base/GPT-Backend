package repositories

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

func newTestDB(t *testing.T, entities ...any) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(entities...); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	return db
}

func TestAgentRepoCRUD(t *testing.T) {
	db := newTestDB(t, &models.Agent{})
	repo := NewAgentRepo(db)
	agent := &models.Agent{
		Name:           "before",
		StartPos:       7,
		Willingness:    1,
		Susceptibility: 2,
		Opinions:       []uint{3, 4},
		Confidence:     []uint{5, 6},
	}

	if err := repo.InsertOne(agent); err != nil {
		t.Fatalf("insert agent: %v", err)
	}
	if agent.ID == 0 {
		t.Fatal("insert agent: ID was not populated")
	}

	got, err := repo.GetOneById(agent.ID)
	if err != nil {
		t.Fatalf("get agent: %v", err)
	}
	if got.Name != agent.Name || got.StartPos != agent.StartPos || got.Willingness != agent.Willingness || got.Susceptibility != agent.Susceptibility || !reflect.DeepEqual(got.Opinions, agent.Opinions) || !reflect.DeepEqual(got.Confidence, agent.Confidence) {
		t.Fatalf("get agent returned %+v, want fields from %+v", got, agent)
	}

	agent.Name = "after"
	agent.StartPos = 0
	agent.Willingness = 0
	agent.Opinions = []uint{7}
	agent.Confidence = []uint{}
	if err := repo.UpdateOne(agent); err != nil {
		t.Fatalf("update agent: %v", err)
	}

	got, err = repo.GetOneById(agent.ID)
	if err != nil {
		t.Fatalf("get updated agent: %v", err)
	}
	if got.Name != "after" || got.StartPos != 0 || got.Willingness != 0 || !reflect.DeepEqual(got.Opinions, []uint{7}) || !reflect.DeepEqual(got.Confidence, []uint{}) {
		t.Fatalf("update agent returned %+v", got)
	}

	if err := repo.DeleteOneById(agent.ID); err != nil {
		t.Fatalf("delete agent: %v", err)
	}
	if _, err := repo.GetOneById(agent.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted agent error = %v, want gorm.ErrRecordNotFound", err)
	}
}

func TestFrameRepoCRUD(t *testing.T) {
	db := newTestDB(t, &models.Frame{})
	repo := NewFrameRepo(db)
	frame := &models.Frame{Agent: 1, Space: 2, Interaction: 3, Frame: 4}

	if err := repo.InsertOne(frame); err != nil {
		t.Fatalf("insert frame: %v", err)
	}
	if frame.ID == 0 {
		t.Fatal("insert frame: ID was not populated")
	}

	got, err := repo.GetOneById(frame.ID)
	if err != nil {
		t.Fatalf("get frame: %v", err)
	}
	if got.Agent != 1 || got.Space != 2 || got.Interaction != 3 || got.Frame != 4 {
		t.Fatalf("get frame returned %+v", got)
	}

	frame.Agent = 5
	frame.Space = 6
	frame.Interaction = 0
	frame.Frame = 8
	if err := repo.UpdateOne(frame); err != nil {
		t.Fatalf("update frame: %v", err)
	}

	got, err = repo.GetOneById(frame.ID)
	if err != nil {
		t.Fatalf("get updated frame: %v", err)
	}
	if got.Agent != 5 || got.Space != 6 || got.Interaction != 0 || got.Frame != 8 {
		t.Fatalf("update frame returned %+v", got)
	}

	if err := repo.DeleteOneById(frame.ID); err != nil {
		t.Fatalf("delete frame: %v", err)
	}
	if _, err := repo.GetOneById(frame.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted frame error = %v, want gorm.ErrRecordNotFound", err)
	}
}

func TestOpinionRepoCRUD(t *testing.T) {
	db := newTestDB(t, &models.Opinion{})
	repo := NewOpinionRepo(db)
	opinion := &models.Opinion{Topic: "before"}

	if err := repo.InsertOne(opinion); err != nil {
		t.Fatalf("insert opinion: %v", err)
	}
	if opinion.ID == 0 {
		t.Fatal("insert opinion: ID was not populated")
	}

	got, err := repo.GetOneById(opinion.ID)
	if err != nil {
		t.Fatalf("get opinion: %v", err)
	}
	if got.Topic != "before" {
		t.Fatalf("get opinion returned %+v, want fields from %+v", got, opinion)
	}

	opinion.Topic = ""
	if err := repo.UpdateOne(opinion); err != nil {
		t.Fatalf("update opinion: %v", err)
	}

	got, err = repo.GetOneById(opinion.ID)
	if err != nil {
		t.Fatalf("get updated opinion: %v", err)
	}
	if got.Topic != "" {
		t.Fatalf("update opinion returned %+v", got)
	}

	if err := repo.DeleteOneById(opinion.ID); err != nil {
		t.Fatalf("delete opinion: %v", err)
	}
	if _, err := repo.GetOneById(opinion.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted opinion error = %v, want gorm.ErrRecordNotFound", err)
	}
}

func TestRelationRepoCRUD(t *testing.T) {
	db := newTestDB(t, &models.Relation{})
	repo := NewRelationRepo(db)
	relation := &models.Relation{Observer: 1, Observee: 2, Familiarity: 3, Judgment: 4}

	if err := repo.InsertOne(relation); err != nil {
		t.Fatalf("insert relation: %v", err)
	}
	if relation.ID == 0 {
		t.Fatal("insert relation: ID was not populated")
	}

	got, err := repo.GetOneById(relation.ID)
	if err != nil {
		t.Fatalf("get relation: %v", err)
	}
	if got.Observer != 1 || got.Observee != 2 || got.Familiarity != 3 || got.Judgment != 4 {
		t.Fatalf("get relation returned %+v", got)
	}

	relation.Observer = 5
	relation.Observee = 6
	relation.Familiarity = 0
	relation.Judgment = 8
	if err := repo.UpdateOne(relation); err != nil {
		t.Fatalf("update relation: %v", err)
	}

	got, err = repo.GetOneById(relation.ID)
	if err != nil {
		t.Fatalf("get updated relation: %v", err)
	}
	if got.Observer != 5 || got.Observee != 6 || got.Familiarity != 0 || got.Judgment != 8 {
		t.Fatalf("update relation returned %+v", got)
	}

	if err := repo.DeleteOneById(relation.ID); err != nil {
		t.Fatalf("delete relation: %v", err)
	}
	if _, err := repo.GetOneById(relation.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted relation error = %v, want gorm.ErrRecordNotFound", err)
	}
}

func TestSpaceRepoCRUD(t *testing.T) {
	db := newTestDB(t, &models.Space{})
	repo := NewSpaceRepo(db)
	space := &models.Space{Links: []uint{1, 2}}

	if err := repo.InsertOne(space); err != nil {
		t.Fatalf("insert space: %v", err)
	}
	if space.ID == 0 {
		t.Fatal("insert space: ID was not populated")
	}

	got, err := repo.GetOneById(space.ID)
	if err != nil {
		t.Fatalf("get space: %v", err)
	}
	if !reflect.DeepEqual(got.Links, space.Links) {
		t.Fatalf("get space returned %+v, want fields from %+v", got, space)
	}

	space.Links = []uint{}
	if err := repo.UpdateOne(space); err != nil {
		t.Fatalf("update space: %v", err)
	}

	got, err = repo.GetOneById(space.ID)
	if err != nil {
		t.Fatalf("get updated space: %v", err)
	}
	if !reflect.DeepEqual(got.Links, []uint{}) {
		t.Fatalf("update space returned %+v", got)
	}

	if err := repo.DeleteOneById(space.ID); err != nil {
		t.Fatalf("delete space: %v", err)
	}
	if _, err := repo.GetOneById(space.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted space error = %v, want gorm.ErrRecordNotFound", err)
	}
}
