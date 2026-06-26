package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/SawitProRecruitment/UserService/generated"
	"github.com/SawitProRecruitment/UserService/repository"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const maxEstateSide = 50000

func (s *Server) CreateEstate(ctx echo.Context) error {
	var req generated.CreateEstateRequest
	if err := decodeJSON(ctx, &req); err != nil {
		return badRequest(ctx)
	}
	if req.Length < 1 || req.Length > maxEstateSide || req.Width < 1 || req.Width > maxEstateSide {
		return badRequest(ctx)
	}

	estate, err := s.Repository.CreateEstate(ctx.Request().Context(), repository.CreateEstateInput{
		Length: req.Length,
		Width:  req.Width,
	})
	if err != nil {
		return mapError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, generated.IdResponse{Id: estate.Id})
}

func (s *Server) CreateTree(ctx echo.Context, id generated.EstateId) error {
	if !validUUID(id) {
		return notFound(ctx)
	}

	var req generated.CreateTreeRequest
	if err := decodeJSON(ctx, &req); err != nil {
		return badRequest(ctx)
	}
	if req.X < 1 || req.Y < 1 || req.Height < 1 || req.Height > 30 {
		return badRequest(ctx)
	}

	tree, err := s.Repository.CreateTree(ctx.Request().Context(), repository.CreateTreeInput{
		EstateId: id,
		X:        req.X,
		Y:        req.Y,
		Height:   req.Height,
	})
	if err != nil {
		return mapError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, generated.IdResponse{Id: tree.Id})
}

func (s *Server) GetEstateStats(ctx echo.Context, id generated.EstateId) error {
	if !validUUID(id) {
		return notFound(ctx)
	}

	stats, err := s.Repository.GetEstateStats(ctx.Request().Context(), id)
	if err != nil {
		return mapError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, generated.EstateStatsResponse{
		Count:  stats.Count,
		Max:    stats.Max,
		Median: float32(stats.Median),
		Min:    stats.Min,
	})
}

func (s *Server) GetDronePlan(ctx echo.Context, id generated.EstateId, params generated.GetDronePlanParams) error {
	if !validUUID(id) {
		return notFound(ctx)
	}
	maxDistance, hasMaxDistance, ok := requestedMaxDistance(params)
	if !ok {
		return badRequest(ctx)
	}

	requestCtx := ctx.Request().Context()
	estate, err := s.Repository.GetEstate(requestCtx, id)
	if err != nil {
		return mapError(ctx, err)
	}
	trees, err := s.Repository.ListTrees(requestCtx, id)
	if err != nil {
		return mapError(ctx, err)
	}

	resp := generated.DronePlanResponse{
		Distance: calculateDroneDistance(estate, trees),
	}
	if hasMaxDistance {
		rest := lastRoutePoint(estate)
		if int64(maxDistance) < resp.Distance {
			rest = calculateRestPoint(estate, trees, int64(maxDistance))
		}
		resp.Rest = &generated.Coordinate{X: rest.X, Y: rest.Y}
	}
	return ctx.JSON(http.StatusOK, resp)
}

func decodeJSON(ctx echo.Context, dest any) error {
	defer ctx.Request().Body.Close()
	decoder := json.NewDecoder(ctx.Request().Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("unexpected request body content")
	}
	return nil
}

func requestedMaxDistance(params generated.GetDronePlanParams) (int, bool, bool) {
	if params.MaxDistance != nil {
		return *params.MaxDistance, true, *params.MaxDistance > 0
	}
	if params.Distance != nil {
		return *params.Distance, true, *params.Distance > 0
	}
	return 0, false, true
}

func validUUID(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}

func mapError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return notFound(ctx)
	case errors.Is(err, repository.ErrInvalidArgument), errors.Is(err, repository.ErrConflict):
		return badRequest(ctx)
	default:
		return ctx.JSON(http.StatusInternalServerError, generated.ErrorResponse{Message: "internal server error"})
	}
}

func badRequest(ctx echo.Context) error {
	return ctx.JSON(http.StatusBadRequest, generated.ErrorResponse{Message: "bad request"})
}

func notFound(ctx echo.Context) error {
	return ctx.JSON(http.StatusNotFound, generated.ErrorResponse{Message: "not found"})
}
