package repository

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrConflict        = errors.New("conflict")
)

type Estate struct {
	Id     string
	Length int
	Width  int
}

type Tree struct {
	Id       string
	EstateId string
	X        int
	Y        int
	Height   int
}

type CreateEstateInput struct {
	Length int
	Width  int
}

type CreateTreeInput struct {
	EstateId string
	X        int
	Y        int
	Height   int
}

type EstateStats struct {
	Count  int
	Max    int
	Min    int
	Median float64
}
