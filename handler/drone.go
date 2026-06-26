package handler

import (
	"sort"

	"github.com/SawitProRecruitment/UserService/repository"
)

type routePoint struct {
	X int
	Y int
}

func calculateDroneDistance(estate repository.Estate, trees []repository.Tree) int64 {
	horizontal := int64((estate.Length-1)*estate.Width+(estate.Width-1)) * 10
	return horizontal + calculateVerticalDistance(estate, trees)
}

func calculateVerticalDistance(estate repository.Estate, trees []repository.Tree) int64 {
	totalPlots := int64(estate.Length) * int64(estate.Width)
	if totalPlots == 0 {
		return 0
	}

	altitudes := make(map[int64]int, len(trees))
	indices := make([]int64, 0, len(trees))
	for _, tree := range trees {
		index := routeIndex(estate, routePoint{X: tree.X, Y: tree.Y})
		altitudes[index] = requiredAltitude(tree.Height)
		indices = append(indices, index)
	}
	sort.Slice(indices, func(i, j int) bool {
		return indices[i] < indices[j]
	})

	previousIndex := int64(0)
	previousAltitude := altitudeAt(altitudes, previousIndex)
	vertical := int64(previousAltitude)

	for _, index := range indices {
		if index == 0 {
			continue
		}
		altitude := altitudeAt(altitudes, index)
		if index == previousIndex+1 {
			vertical += int64(abs(altitude - previousAltitude))
		} else {
			if previousAltitude != 1 {
				vertical += int64(abs(1 - previousAltitude))
			}
			vertical += int64(abs(altitude - 1))
		}
		previousIndex = index
		previousAltitude = altitude
	}

	lastIndex := totalPlots - 1
	lastAltitude := altitudeAt(altitudes, lastIndex)
	if previousIndex < lastIndex {
		if lastIndex == previousIndex+1 {
			vertical += int64(abs(lastAltitude - previousAltitude))
		} else if previousAltitude != 1 {
			vertical += int64(abs(1 - previousAltitude))
		}
	}
	vertical += int64(lastAltitude)
	return vertical
}

func calculateRestPoint(estate repository.Estate, trees []repository.Tree, maxDistance int64) routePoint {
	treeHeights := treeHeightMap(trees)
	var travelled int64
	previousAltitude := 0
	previousPoint := routePoint{}
	current := routePoint{X: 1, Y: 1}
	first := true

	forEachRoutePoint(estate, func(point routePoint) bool {
		current = point
		altitude := requiredAltitude(treeHeights[point])
		if first {
			travelled += int64(altitude)
			first = false
		} else {
			travelled += int64(abs(altitude - previousAltitude))
			if travelled >= maxDistance {
				return false
			}
			travelled += horizontalDistance(previousPoint, point)
		}
		if travelled >= maxDistance {
			return false
		}
		previousPoint = point
		previousAltitude = altitude
		return true
	})

	return current
}

func lastRoutePoint(estate repository.Estate) routePoint {
	x := estate.Length
	if estate.Width%2 == 0 {
		x = 1
	}
	return routePoint{X: x, Y: estate.Width}
}

func forEachRoutePoint(estate repository.Estate, visit func(routePoint) bool) {
	for y := 1; y <= estate.Width; y++ {
		start, end, step := 1, estate.Length, 1
		if y%2 == 0 {
			start, end, step = estate.Length, 1, -1
		}
		for x := start; ; x += step {
			if !visit(routePoint{X: x, Y: y}) {
				return
			}
			if x == end {
				break
			}
		}
	}
}

func horizontalDistance(a routePoint, b routePoint) int64 {
	return int64((abs(a.X-b.X) + abs(a.Y-b.Y)) * 10)
}

func treeHeightMap(trees []repository.Tree) map[routePoint]int {
	treeHeights := make(map[routePoint]int, len(trees))
	for _, tree := range trees {
		treeHeights[routePoint{X: tree.X, Y: tree.Y}] = tree.Height
	}
	return treeHeights
}

func routeIndex(estate repository.Estate, point routePoint) int64 {
	rowOffset := int64(point.Y-1) * int64(estate.Length)
	if point.Y%2 == 1 {
		return rowOffset + int64(point.X-1)
	}
	return rowOffset + int64(estate.Length-point.X)
}

func altitudeAt(altitudes map[int64]int, index int64) int {
	if altitude, ok := altitudes[index]; ok {
		return altitude
	}
	return 1
}

func requiredAltitude(treeHeight int) int {
	return treeHeight + 1
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
