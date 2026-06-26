package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SawitProRecruitment/UserService/generated"
	"github.com/SawitProRecruitment/UserService/repository"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

type fakeRepository struct {
	estate repository.Estate
	trees  []repository.Tree
}

func (f *fakeRepository) CreateEstate(ctx context.Context, input repository.CreateEstateInput) (repository.Estate, error) {
	f.estate = repository.Estate{Id: "f24d9413-832d-4e2d-b78f-08bbf303a212", Length: input.Length, Width: input.Width}
	return f.estate, nil
}

func (f *fakeRepository) GetEstate(ctx context.Context, id string) (repository.Estate, error) {
	if f.estate.Id != id {
		return repository.Estate{}, repository.ErrNotFound
	}
	return f.estate, nil
}

func (f *fakeRepository) CreateTree(ctx context.Context, input repository.CreateTreeInput) (repository.Tree, error) {
	tree := repository.Tree{
		Id:       "ee6ed8db-17e1-465c-b2ad-a30c5e210e6f",
		EstateId: input.EstateId,
		X:        input.X,
		Y:        input.Y,
		Height:   input.Height,
	}
	f.trees = append(f.trees, tree)
	return tree, nil
}

func (f *fakeRepository) GetEstateStats(ctx context.Context, estateId string) (repository.EstateStats, error) {
	if f.estate.Id != estateId {
		return repository.EstateStats{}, repository.ErrNotFound
	}
	return repository.EstateStats{}, nil
}

func (f *fakeRepository) ListTrees(ctx context.Context, estateId string) ([]repository.Tree, error) {
	if f.estate.Id != estateId {
		return nil, repository.ErrNotFound
	}
	return f.trees, nil
}

func TestCreateEstate(t *testing.T) {
	e := echo.New()
	server := NewServer(NewServerOptions{Repository: &fakeRepository{}})
	body := bytes.NewBufferString(`{"length":5,"width":1}`)
	req := httptest.NewRequest(http.MethodPost, "/estate", body)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	err := server.CreateEstate(e.NewContext(req, rec))

	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, rec.Code)
	var resp generated.IdResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.NotEmpty(t, resp.Id)
}

func TestCreateEstateRejectsInvalidBody(t *testing.T) {
	e := echo.New()
	server := NewServer(NewServerOptions{Repository: &fakeRepository{}})
	req := httptest.NewRequest(http.MethodPost, "/estate", bytes.NewBufferString(`{"length":0,"width":1}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	err := server.CreateEstate(e.NewContext(req, rec))

	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateTreeRejectsInvalidEstateID(t *testing.T) {
	e := echo.New()
	server := NewServer(NewServerOptions{Repository: &fakeRepository{}})
	req := httptest.NewRequest(http.MethodPost, "/estate/not-a-uuid/tree", bytes.NewBufferString(`{"x":1,"y":1,"height":1}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	err := server.CreateTree(e.NewContext(req, rec), "not-a-uuid")

	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGetDronePlan(t *testing.T) {
	e := echo.New()
	estateID := "f24d9413-832d-4e2d-b78f-08bbf303a212"
	server := NewServer(NewServerOptions{Repository: &fakeRepository{
		estate: repository.Estate{Id: estateID, Length: 5, Width: 1},
		trees: []repository.Tree{
			{EstateId: estateID, X: 2, Y: 1, Height: 5},
			{EstateId: estateID, X: 3, Y: 1, Height: 3},
			{EstateId: estateID, X: 4, Y: 1, Height: 4},
		},
	}})
	req := httptest.NewRequest(http.MethodGet, "/estate/"+estateID+"/drone-plan", nil)
	rec := httptest.NewRecorder()

	err := server.GetDronePlan(e.NewContext(req, rec), estateID, generated.GetDronePlanParams{})

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	var resp generated.DronePlanResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, int64(54), resp.Distance)
}

func TestGetDronePlanWithMaxDistance(t *testing.T) {
	e := echo.New()
	estateID := "f24d9413-832d-4e2d-b78f-08bbf303a212"
	server := NewServer(NewServerOptions{Repository: &fakeRepository{
		estate: repository.Estate{Id: estateID, Length: 5, Width: 1},
		trees: []repository.Tree{
			{EstateId: estateID, X: 2, Y: 1, Height: 5},
		},
	}})
	req := httptest.NewRequest(http.MethodGet, "/estate/"+estateID+"/drone-plan?max_distance=1000", nil)
	rec := httptest.NewRecorder()
	maxDistance := 1000

	err := server.GetDronePlan(e.NewContext(req, rec), estateID, generated.GetDronePlanParams{MaxDistance: &maxDistance})

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	var resp generated.DronePlanResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, &generated.Coordinate{X: 5, Y: 1}, resp.Rest)
}

func TestGetEstateStatsMapsNotFound(t *testing.T) {
	e := echo.New()
	server := NewServer(NewServerOptions{Repository: &fakeRepository{}})
	estateID := "f24d9413-832d-4e2d-b78f-08bbf303a212"
	req := httptest.NewRequest(http.MethodGet, "/estate/"+estateID+"/stats", nil)
	rec := httptest.NewRecorder()

	err := server.GetEstateStats(e.NewContext(req, rec), estateID)

	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestCalculateDroneDistanceForSnakeRoute(t *testing.T) {
	estate := repository.Estate{Length: 6, Width: 3}
	trees := []repository.Tree{
		{X: 3, Y: 1, Height: 10},
		{X: 3, Y: 2, Height: 15},
		{X: 4, Y: 2, Height: 5},
		{X: 6, Y: 2, Height: 30},
		{X: 5, Y: 3, Height: 20},
	}

	require.Equal(t, int64(322), calculateDroneDistance(estate, trees))
}

func TestCalculateRestPoint(t *testing.T) {
	estate := repository.Estate{Length: 5, Width: 1}
	trees := []repository.Tree{
		{X: 2, Y: 1, Height: 5},
		{X: 3, Y: 1, Height: 3},
		{X: 4, Y: 1, Height: 4},
	}

	rest := calculateRestPoint(estate, trees, 14)

	require.Equal(t, routePoint{X: 2, Y: 1}, rest)
}
