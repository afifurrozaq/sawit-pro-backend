package repository

import "context"

type RepositoryInterface interface {
	CreateEstate(ctx context.Context, input CreateEstateInput) (Estate, error)
	GetEstate(ctx context.Context, id string) (Estate, error)
	CreateTree(ctx context.Context, input CreateTreeInput) (Tree, error)
	GetEstateStats(ctx context.Context, estateId string) (EstateStats, error)
	ListTrees(ctx context.Context, estateId string) ([]Tree, error)
}
