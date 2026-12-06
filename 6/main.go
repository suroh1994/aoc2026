package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/suroh1994/aoclib"
)

func main() {
	connections := aoclib.ReadInputAsLines(6)
	id := findMostCentralID(connections)
	fmt.Println(id)
}

func findMostCentralID(connections []string) int {
	mesh := buildMesh(connections)
	for mesh.Size() > 1 {
		mesh.TrimBoundary()
	}
	return mesh.Elements[0]
}

type Mesh struct {
	Cons     map[int][]int
	Elements []int
}

func buildMesh(connections []string) *Mesh {
	mesh := &Mesh{
		Cons:     make(map[int][]int),
		Elements: make([]int, 0),
	}
	for _, conn := range connections {
		parts := strings.Split(conn, "-")
		from := aoclib.MustParseToInt(parts[0])
		tos := strings.Split(parts[1], ",")
		mesh.Elements = append(mesh.Elements, from)
		for _, toString := range tos {
			to := aoclib.MustParseToInt(toString)
			mesh.Cons[from] = append(mesh.Cons[from], to)
			mesh.Cons[to] = append(mesh.Cons[to], from)
			mesh.Elements = append(mesh.Elements, to)
		}
	}
	slices.Sort(mesh.Elements)
	mesh.Elements = slices.Compact(mesh.Elements)
	for k, v := range mesh.Cons {
		slices.Sort(v)
		mesh.Cons[k] = slices.Compact(v)
	}
	return mesh
}

func (m *Mesh) Size() int {
	return len(m.Elements)
}

func (m *Mesh) TrimBoundary() {
	var boundaryElements []int
	for _, element := range m.Elements {
		if len(m.Cons[element]) < 4 {
			boundaryElements = append(boundaryElements, element)
		}
	}

	for _, element := range boundaryElements {
		for _, con := range m.Cons[element] {
			m.Cons[con] = removeElement(m.Cons[con], element)
		}
		m.Elements = removeElement(m.Elements, element)
	}
}

func removeElement(elements []int, toDelete int) []int {
	return slices.DeleteFunc(elements, func(conn int) bool {
		return conn == toDelete
	})
}
