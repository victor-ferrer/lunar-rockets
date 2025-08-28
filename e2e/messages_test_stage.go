package e2e

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"lunar_rockets/internal/api/model"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type MessageTestStage struct {
	t                  *testing.T
	testRocketID       uuid.UUID
	secondTestRocketID uuid.UUID
	err                error
	statusCode         int
	baseURL            string
}

func NewMessageTestStage(t *testing.T) *MessageTestStage {
	return &MessageTestStage{
		t:       t,
		baseURL: "http://localhost:8080",
	}
}

func (s *MessageTestStage) NoSnapshotIsAvailable(opts ...RocketAggregateOption) {
	resp, err := http.Get(fmt.Sprintf("%s/rockets/%s", s.baseURL, s.testRocketID.String()))
	s.statusCode = resp.StatusCode

	assert.NoError(s.t, err)
	assert.Equal(s.t, http.StatusNotFound, resp.StatusCode, "Expected 404 Not Found for unknown snapshot")
}

func (s *MessageTestStage) ASnapshotIsAvailable(opts ...RocketAggregateOption) {

	testURL := fmt.Sprintf("%s/rockets/%s", s.baseURL, s.testRocketID.String())
	resp, err := http.Get(testURL)
	s.statusCode = resp.StatusCode
	if err != nil {
		s.err = fmt.Errorf("Failed to send GET request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		s.err = fmt.Errorf("Unexpected status code: got %v, want 200 or 201", resp.StatusCode)
		return
	}

	var aggregate model.RocketAggregate
	err = json.NewDecoder(resp.Body).Decode(&aggregate)
	if err != nil {
		s.err = fmt.Errorf("Failed to decode response body: %v", err)
		return
	}

	assertResponse(s.t, aggregate, opts)

}

func (s *MessageTestStage) ATestRocket() {
	s.testRocketID = uuid.New()
}

func (s *MessageTestStage) ASecondTestRocket() {
	s.secondTestRocketID = uuid.New()
}

func (s *MessageTestStage) ARocketMessageIsSent(opts ...RocketOption) {

	request := model.RocketMessage{}

	for _, opt := range opts {
		request = opt(request)
	}

	bytes, err := json.Marshal(request)

	if err != nil {
		s.t.Error("Error serializing the request into JSON")
	}

	resp, err := http.Post(fmt.Sprintf("%s/messages", s.baseURL), "application/json", strings.NewReader(string(bytes)))
	s.statusCode = resp.StatusCode
	if err != nil {
		s.err = fmt.Errorf("Failed to send POST request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		s.err = fmt.Errorf("Unexpected status code: got %v, want 200 or 201", resp.StatusCode)
	}

}

func (s *MessageTestStage) AllSnapshotsAreAvailable(optsMap map[uuid.UUID][]RocketAggregateOption) {
	resp, err := http.Get(fmt.Sprintf("%s/rockets", s.baseURL))
	s.statusCode = resp.StatusCode

	assert.NoError(s.t, err)

	var response []model.RocketAggregate
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		s.err = fmt.Errorf("Failed to decode response body: %v", err)
		return
	}

	assert.Equal(s.t, len(optsMap), len(response), fmt.Sprintf("Expected %d snapshots", len(optsMap)))

	for _, resp := range response {
		assertResponse(s.t, resp, optsMap[resp.Id])
	}
}

func (s *MessageTestStage) NoError() {
	assert.NoError(s.t, s.err)
}

func (s *MessageTestStage) HTTPStatusCodeIs(code int) {
	assert.Equal(s.t, code, s.statusCode)
}

func (s *MessageTestStage) SomeTimePasses(duration time.Duration) {
	time.Sleep(duration)
}

func (s *MessageTestStage) AnEmptySnapshotTable() {
	db, err := sql.Open("sqlite3", "file:memdb1?mode=memory&cache=shared")
	assert.NoError(s.t, err)
	defer db.Close()

	_, err = db.Exec("DELETE FROM snapshots")
	assert.NoError(s.t, err)
}
