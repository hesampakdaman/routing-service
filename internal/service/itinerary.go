package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/hesampakdaman/routing-service/internal/core/errorx"
	"github.com/hesampakdaman/routing-service/internal/core/models"
	"github.com/hesampakdaman/routing-service/internal/service/commands"
)

func (s Service) Itinerary(
	ctx context.Context,
	cmd commands.CalculateItinerary,
) (models.Itinerary, error) {
	logger := s.logger.With(
		slog.Int("destinations", len(cmd.Destinations)),
	)
	logger.DebugContext(ctx, "get itinerary: begin")
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	routes, err := s.getRoutes(ctx, cmd)
	if err != nil {
		return models.Itinerary{}, err
	}
	if len(routes) == 0 {
		return models.Itinerary{}, errorx.ErrNoRouteFound
	}

	it, err := models.NewItinerary(routes)
	if err != nil {
		logger.ErrorContext(ctx, "get itinerary: creating itinerary", slog.Any("error", err))
		return models.Itinerary{}, fmt.Errorf("creating itinerary: %w", err)
	}

	s.logger.Debug("options", slog.Any("opts", it.Options))

	logger.DebugContext(
		ctx,
		"get itinerary: complete",
		slog.Int("succeeded", len(routes)),
		slog.Int("failed", len(cmd.Destinations)-len(routes)),
	)

	return it, nil
}

func (s Service) getRoutes(
	ctx context.Context,
	cmd commands.CalculateItinerary,
) ([]models.Route, error) {
	var g errgroup.Group
	limit := min(len(cmd.Destinations), 10)
	g.SetLimit(limit)

	// routes are collected unordered
	// sorting happens in models.NewItinerary
	var mu sync.Mutex
	routes := make([]models.Route, 0, len(cmd.Destinations))
	for _, dst := range cmd.Destinations {
		g.Go(func() error {
			route, err := s.osrm.DrivingV1(ctx, cmd.Source, dst)
			if err == nil {
				mu.Lock()
				routes = append(routes, route)
				mu.Unlock()

				return nil
			}

			if errors.Is(err, errorx.ErrNoRouteFound) {
				return nil
			}

			s.logger.WarnContext(
				ctx,
				"osrm route failed",
				slog.String("destination", dst.String()),
				slog.Any("error", err),
			)

			return err
		})
	}

	if err := g.Wait(); err != nil {
		// allow partial results
		if len(routes) > 0 {
			return routes, nil
		}

		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, ctx.Err()
		}

		s.logger.ErrorContext(ctx, "itinerary: osrm call failed", slog.Any("error", err))
		return nil, err
	}

	return routes, nil
}
