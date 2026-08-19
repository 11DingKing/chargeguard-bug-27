package charging

type HazardFilter struct {
	Tenant string
	Kind   string
	Status string
}
type HazardRow struct {
	ID     string `json:"id"`
	Tenant string `json:"tenant"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}
type HazardQuery struct{ rows []HazardRow }

func NewHazardQuery() *HazardQuery {
	return &HazardQuery{rows: []HazardRow{{"h1", "runan", "extinguisher_expired", "open"}, {"h2", "runan", "barrier_missing", "open"}, {"h3", "neighbor", "extinguisher_expired", "open"}}}
}
func matchesHazard(row HazardRow, f HazardFilter) bool {
	return row.Tenant == f.Tenant && row.Kind == f.Kind && row.Status == f.Status
}
func (q *HazardQuery) List(f HazardFilter) []HazardRow {
	out := []HazardRow{}
	for _, row := range q.rows {
		if matchesHazard(row, f) {
			out = append(out, row)
		}
	}
	return out
}
func (q *HazardQuery) Count(f HazardFilter) int {
	count := 0
	for _, row := range q.rows {
		if matchesHazard(row, f) {
			count++
		}
	}
	return count
}
