package game

import (
	"encoding/json"
	"fmt"
)

// ParseCounts decodifica un mapa {elementID: cantidad} guardado en JSONB
// (naves, defensas...).
func ParseCounts(raw string) (map[int]int64, error) {
	if raw == "" {
		return map[int]int64{}, nil
	}
	var counts map[int]int64
	if err := json.Unmarshal([]byte(raw), &counts); err != nil {
		return nil, fmt.Errorf("cantidades inválidas: %w", err)
	}
	if counts == nil {
		counts = map[int]int64{}
	}
	return counts, nil
}

// EncodeCounts serializa un mapa {elementID: cantidad} para la base de datos.
// Elimina del mapa las cantidades a cero o negativas.
func EncodeCounts(counts map[int]int64) (string, error) {
	for id, count := range counts {
		if count <= 0 {
			delete(counts, id)
		}
	}
	data, err := json.Marshal(counts)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// RemoveCounts resta cantidades comprobando primero que existan suficientes.
func RemoveCounts(base map[int]int64, toRemove map[int]int64) error {
	for id, count := range toRemove {
		if count <= 0 {
			return fmt.Errorf("cantidad inválida para el elemento %d", id)
		}
		if base[id] < count {
			return fmt.Errorf("no hay suficientes unidades del elemento %d", id)
		}
	}
	for id, count := range toRemove {
		base[id] -= count
		if base[id] <= 0 {
			delete(base, id)
		}
	}
	return nil
}

// AddCounts suma cantidades a un mapa.
func AddCounts(base map[int]int64, extra map[int]int64) {
	for id, count := range extra {
		if count > 0 {
			base[id] += count
		}
	}
}

// MergeCounts devuelve la unión de dos mapas de cantidades.
func MergeCounts(a, b map[int]int64) map[int]int64 {
	merged := make(map[int]int64, len(a)+len(b))
	for id, count := range a {
		merged[id] += count
	}
	for id, count := range b {
		merged[id] += count
	}
	return merged
}
