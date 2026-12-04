package store

import "strings"

// EntranceXY is a dungeon row's entrance position in map percent (entrance_x, entrance_y); ok is false without both.
func EntranceXY(r Row) (x, y float64, ok bool) {
	x, okx := floatOf(r["entrance_x"])
	y, oky := floatOf(r["entrance_y"])
	return x, y, okx && oky && x > 0 && y > 0
}

// EntranceUnverified is true when an instances row names an entrance zone that is only a guess: the zone source is
// "observed" or "observed-unverified" and the row has no coordinates. A row with coordinates, or with a client source
// (or no source column), is verified.
func EntranceUnverified(r Row) bool {
	if zone, _ := r["entrance_zone_name"].(string); zone == "" {
		return false
	}
	if _, _, ok := EntranceXY(r); ok {
		return false
	}
	src, _ := r["entrance_zone_source"].(string)
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(src)), "observed")
}

func floatOf(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	}
	return 0, false
}
