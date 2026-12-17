package services

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
	"gorm.io/gorm"
)

type serviceCRUDSuite[T any] struct {
	model         *T
	id            func(*T) uint
	create        func(*T) error
	update        func(*T) error
	delete        func(uint) error
	get           func(uint) (*T, error)
	mutate        func(*T)
	assertCreated func(*testing.T, *T)
	assertUpdated func(*testing.T, *T)
}

func runServiceCRUDSuite[T any](t *testing.T, suite serviceCRUDSuite[T]) {
	t.Helper()

	if err := suite.create(suite.model); err != nil {
		t.Fatalf("create model: %v", err)
	}
	id := suite.id(suite.model)
	if id == 0 {
		t.Fatal("create model: ID was not populated")
	}

	got, err := suite.get(id)
	if err != nil {
		t.Fatalf("get model: %v", err)
	}
	suite.assertCreated(t, got)

	suite.mutate(suite.model)
	if err := suite.update(suite.model); err != nil {
		t.Fatalf("update model: %v", err)
	}
	got, err = suite.get(id)
	if err != nil {
		t.Fatalf("get updated model: %v", err)
	}
	suite.assertUpdated(t, got)

	if err := suite.delete(id); err != nil {
		t.Fatalf("delete model: %v", err)
	}
	if _, err := suite.get(id); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted model error = %v, want gorm.ErrRecordNotFound", err)
	}
}

func newServiceTestDB(t *testing.T, entities ...any) *gorm.DB {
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

func TestAgentServiceCRUD(t *testing.T) {
	db := newServiceTestDB(t, &models.Agent{})
	repo := repositories.NewAgentRepo(db)
	service := NewAgentService(*repo)

	runServiceCRUDSuite(t, serviceCRUDSuite[models.Agent]{
		model: &models.Agent{
			Name:           "before",
			StartPos:       7,
			Willingness:    1,
			Susceptibility: 2,
			Opinions:       []uint{3, 4},
			Confidence:     []uint{5, 6},
		},
		id:     func(agent *models.Agent) uint { return agent.ID },
		create: service.CreateOne,
		update: service.UpdateOne,
		delete: service.DeleteOneById,
		get:    service.GetOneById,
		mutate: func(agent *models.Agent) {
			agent.Name = "after"
			agent.StartPos = 0
			agent.Willingness = 0
			agent.Opinions = []uint{7}
			agent.Confidence = []uint{}
		},
		assertCreated: func(t *testing.T, agent *models.Agent) {
			t.Helper()
			if agent.Name != "before" || agent.StartPos != 7 || agent.Willingness != 1 || agent.Susceptibility != 2 || !reflect.DeepEqual(agent.Opinions, []uint{3, 4}) || !reflect.DeepEqual(agent.Confidence, []uint{5, 6}) {
				t.Fatalf("created agent = %+v", agent)
			}
		},
		assertUpdated: func(t *testing.T, agent *models.Agent) {
			t.Helper()
			if agent.Name != "after" || agent.StartPos != 0 || agent.Willingness != 0 || agent.Susceptibility != 2 || !reflect.DeepEqual(agent.Opinions, []uint{7}) || !reflect.DeepEqual(agent.Confidence, []uint{}) {
				t.Fatalf("updated agent = %+v", agent)
			}
		},
	})
}

func TestFrameServiceCRUD(t *testing.T) {
	db := newServiceTestDB(t, &models.Frame{})
	repo := repositories.NewFrameRepo(db)
	service := NewFrameService(*repo)

	runServiceCRUDSuite(t, serviceCRUDSuite[models.Frame]{
		model:  &models.Frame{Agent: 1, Space: 2, Interaction: 3, Frame: 4},
		id:     func(frame *models.Frame) uint { return frame.ID },
		create: service.CreateOne,
		update: service.UpdateOne,
		delete: service.DeleteOneById,
		get:    service.GetOneById,
		mutate: func(frame *models.Frame) {
			frame.Agent = 5
			frame.Space = 6
			frame.Interaction = 0
			frame.Frame = 8
		},
		assertCreated: func(t *testing.T, frame *models.Frame) {
			t.Helper()
			if frame.Agent != 1 || frame.Space != 2 || frame.Interaction != 3 || frame.Frame != 4 {
				t.Fatalf("created frame = %+v", frame)
			}
		},
		assertUpdated: func(t *testing.T, frame *models.Frame) {
			t.Helper()
			if frame.Agent != 5 || frame.Space != 6 || frame.Interaction != 0 || frame.Frame != 8 {
				t.Fatalf("updated frame = %+v", frame)
			}
		},
	})
}

func TestOpinionServiceCRUD(t *testing.T) {
	db := newServiceTestDB(t, &models.Opinion{})
	repo := repositories.NewOpinionRepo(db)
	service := NewOpinionService(*repo)

	runServiceCRUDSuite(t, serviceCRUDSuite[models.Opinion]{
		model:  &models.Opinion{Topic: "before"},
		id:     func(opinion *models.Opinion) uint { return opinion.ID },
		create: service.CreateOne,
		update: service.UpdateOne,
		delete: service.DeleteOneById,
		get:    service.GetOneById,
		mutate: func(opinion *models.Opinion) {
			opinion.Topic = ""
		},
		assertCreated: func(t *testing.T, opinion *models.Opinion) {
			t.Helper()
			if opinion.Topic != "before" {
				t.Fatalf("created opinion = %+v", opinion)
			}
		},
		assertUpdated: func(t *testing.T, opinion *models.Opinion) {
			t.Helper()
			if opinion.Topic != "" {
				t.Fatalf("updated opinion = %+v", opinion)
			}
		},
	})
}

func TestRelationServiceCRUD(t *testing.T) {
	db := newServiceTestDB(t, &models.Relation{})
	repo := repositories.NewRelationRepo(db)
	service := NewRelationService(*repo)

	runServiceCRUDSuite(t, serviceCRUDSuite[models.Relation]{
		model:  &models.Relation{Observer: 1, Observee: 2, Familiarity: 3, Judgment: 4},
		id:     func(relation *models.Relation) uint { return relation.ID },
		create: service.CreateOne,
		update: service.UpdateOne,
		delete: service.DeleteOneById,
		get:    service.GetOneById,
		mutate: func(relation *models.Relation) {
			relation.Observer = 5
			relation.Observee = 6
			relation.Familiarity = 0
			relation.Judgment = 8
		},
		assertCreated: func(t *testing.T, relation *models.Relation) {
			t.Helper()
			if relation.Observer != 1 || relation.Observee != 2 || relation.Familiarity != 3 || relation.Judgment != 4 {
				t.Fatalf("created relation = %+v", relation)
			}
		},
		assertUpdated: func(t *testing.T, relation *models.Relation) {
			t.Helper()
			if relation.Observer != 5 || relation.Observee != 6 || relation.Familiarity != 0 || relation.Judgment != 8 {
				t.Fatalf("updated relation = %+v", relation)
			}
		},
	})
}

func TestSpaceServiceCRUD(t *testing.T) {
	db := newServiceTestDB(t, &models.Space{})
	repo := repositories.NewSpaceRepo(db)
	service := NewSpaceService(*repo)

	runServiceCRUDSuite(t, serviceCRUDSuite[models.Space]{
		model:  &models.Space{Links: []uint{1, 2}},
		id:     func(space *models.Space) uint { return space.ID },
		create: service.CreateOne,
		update: service.UpdateOne,
		delete: service.DeleteOneById,
		get:    service.GetOneById,
		mutate: func(space *models.Space) {
			space.Links = []uint{}
		},
		assertCreated: func(t *testing.T, space *models.Space) {
			t.Helper()
			if !reflect.DeepEqual(space.Links, []uint{1, 2}) {
				t.Fatalf("created space = %+v", space)
			}
		},
		assertUpdated: func(t *testing.T, space *models.Space) {
			t.Helper()
			if !reflect.DeepEqual(space.Links, []uint{}) {
				t.Fatalf("updated space = %+v", space)
			}
		},
	})
}
